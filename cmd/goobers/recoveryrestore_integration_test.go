//go:build integration

package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/goobers/goobers/internal/runtimewiring"

	apiv1 "github.com/goobers/goobers/api/v1alpha1"
	"github.com/goobers/goobers/internal/claimsclient"
	"github.com/goobers/goobers/internal/instance"
	"github.com/goobers/goobers/internal/journal"
	"github.com/goobers/goobers/internal/localscheduler"
	"github.com/goobers/goobers/internal/recovery"
	"github.com/goobers/goobers/internal/runner"
	"github.com/goobers/goobers/internal/testgit"
	"github.com/goobers/goobers/internal/worktree"
	"github.com/goobers/goobers/providers"
	"github.com/goobers/goobers/test/testsupport/testdep"
)

func recoveryCLIGit(t *testing.T, repository string, args ...string) string {
	t.Helper()
	cmd := testgit.Command(append([]string{"-c", "safe.bareRepository=all", "-C", repository}, args...)...)
	cmd.Env = append(cmd.Env, "GIT_AUTHOR_NAME=Recovery Test", "GIT_AUTHOR_EMAIL=recovery@example.invalid", "GIT_COMMITTER_NAME=Recovery Test", "GIT_COMMITTER_EMAIL=recovery@example.invalid")
	data, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("fixture Git failed: %v: %s", err, data)
	}
	return strings.TrimSpace(string(data))
}

func TestIntegrationRecoveryRestoreCommandUsesFreshMainAndPreservesCheckout(t *testing.T) {
	testdep.Require(t, "git")
	for _, mode := range []string{"record", "issue", "http-issue", "resume-issue", "resume-unrelated-stale-temp", "resume-prepared", "resume-adopted"} {
		t.Run(mode, func(t *testing.T) { testRecoveryRestoreCommand(t, mode, false, "main") })
	}
	t.Run("record-master", func(t *testing.T) { testRecoveryRestoreCommand(t, "record", false, "master") })
	t.Run("record-slash-base", func(t *testing.T) { testRecoveryRestoreCommand(t, "record", false, "release/2026.09") })
}

func TestIntegrationRecoveryCommandsUseConfiguredGiteaRepository(t *testing.T) {
	testdep.Require(t, "git")
	for _, mode := range []string{"record", "resume-issue", "http-issue"} {
		t.Run(mode, func(t *testing.T) { testRecoveryRestoreCommand(t, mode, true, "main") })
	}
}

func testRecoveryRestoreCommand(t *testing.T, mode string, gitea bool, baseBranch string) {
	resume := strings.HasPrefix(mode, "resume-")
	const stageToken = "stage-scoped-recovery-token"
	t.Setenv("GOOBERS_GITHUB_TOKEN", "local-only-recovery-fixture-token")
	if resume {
		// recovery-resume is a deterministic stage: its only repository
		// credential is the capability-scoped value materialized by the
		// executor, not the host token named by instance.yaml.
		t.Setenv("GOOBERS_CRED_REPO_PUSH", stageToken)
		previousHostToken := os.Getenv("GOOBERS_GITHUB_TOKEN")
		if err := os.Unsetenv("GOOBERS_GITHUB_TOKEN"); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			if err := os.Setenv("GOOBERS_GITHUB_TOKEN", previousHostToken); err != nil {
				t.Errorf("restore GOOBERS_GITHUB_TOKEN: %v", err)
			}
		})
		t.Setenv("GOOBERS_REPO_PROVIDER", "")
		t.Setenv("GOOBERS_REPO_OWNER", "")
		t.Setenv("GOOBERS_REPO_PROJECT", "")
		t.Setenv("GOOBERS_REPO_NAME", "")
		authCredential := "x-access-token:" + stageToken
		if gitea {
			authCredential = stageToken + ":"
		}
		expectedAuth := base64.StdEncoding.EncodeToString([]byte(authCredential))
		var fetchEnvironments [][]string
		previousFetch := recoveryFetchCurrentBase
		recoveryFetchCurrentBase = func(ctx context.Context, repository, remoteURL, baseRef string, environment []string) (string, error) {
			fetchEnvironments = append(fetchEnvironments, append([]string(nil), environment...))
			joined := strings.Join(environment, "\n")
			if !strings.Contains(joined, "GIT_CONFIG_VALUE_1=AUTHORIZATION: basic "+expectedAuth) {
				t.Fatalf("recovery fetch did not receive the stage credential: %q", joined)
			}
			if strings.Contains(joined, "local-only-recovery-fixture-token") {
				t.Fatalf("recovery fetch received the host credential: %q", joined)
			}
			return recovery.FetchCurrentBase(ctx, repository, remoteURL, baseRef, environment)
		}
		t.Cleanup(func() {
			recoveryFetchCurrentBase = previousFetch
			if len(fetchEnvironments) == 0 {
				t.Error("recovery resume did not fetch the current base")
			}
			for i := 1; i < len(fetchEnvironments); i++ {
				if strings.Join(fetchEnvironments[i], "\n") != strings.Join(fetchEnvironments[0], "\n") {
					t.Errorf("recovery retry changed the authorized transport environment")
				}
			}
		})
	}
	root := initDemo(t)
	cfg, err := instance.LoadConfig(instance.NewLayout(root).ConfigFile())
	if err != nil {
		t.Fatal(err)
	}
	if gitea {
		t.Setenv("GOOBERS_GITHUB_TOKEN", "")
		cfg.Repos[0].Provider = "gitea"
		cfg.Repos[0].BaseURL = "https://gitea.example.invalid"
		cfg.Repos[0].Token = instance.TokenRef{Env: "GOOBERS_GITEA_TOKEN"}
		t.Setenv("GOOBERS_GITEA_TOKEN", "local-only-gitea-recovery-token")
		if err := instance.WriteConfig(instance.NewLayout(root).ConfigFile(), cfg); err != nil {
			t.Fatal(err)
		}
	}
	configured := cfg.Repos[0]
	identity := providers.RepositoryRef{Provider: providers.ProviderKind(configured.Provider), URL: configured.BaseURL, Owner: configured.Owner, Project: configured.Project, Name: configured.Name}
	remote, err := runner.DefaultRepoCloneURL(apiv1.RepoRef{Provider: apiv1.Provider(configured.Provider), BaseURL: configured.BaseURL, Owner: configured.Owner, Project: configured.Project, Name: configured.Name})
	if err != nil {
		t.Fatal(err)
	}
	source, destination, retained := t.TempDir(), t.TempDir(), t.TempDir()
	recoveryCLIGit(t, source, "init", "--initial-branch="+baseBranch)
	recoveryCLIGit(t, source, "commit", "--allow-empty", "-m", "base")
	base := recoveryCLIGit(t, source, "rev-parse", "HEAD")
	recoveryCLIGit(t, destination, "clone", source, ".")
	// Redirect only this destination's exact configured URL to the local
	// fixture. The production command still derives its URL from config.
	recoveryCLIGit(t, destination, "config", "url."+source+".insteadOf", remote)
	if err := os.WriteFile(filepath.Join(source, "implementation.txt"), []byte("retained implementation"), 0o600); err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC().Add(-45 * 24 * time.Hour)
	record := recovery.Record{Version: 1, RunID: "cli-recovery", RepositoryKey: identity.CanonicalKey(), BaseSHA: base, CreatedAt: now, RetainUntil: now.Add(time.Hour)}
	if baseBranch != "main" {
		record.BaseRef = "refs/heads/" + baseBranch
	}
	record.SnapshotSHA, err = recovery.CaptureSnapshot(context.Background(), source, record.RunID, now)
	if err != nil {
		t.Fatal(err)
	}
	record.Ref, err = recovery.RefForSnapshot(record.RunID, record.SnapshotSHA)
	if err != nil {
		t.Fatal(err)
	}
	record.PatchDigest, err = recovery.WriteSnapshotPatch(context.Background(), source, base, record.SnapshotSHA, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := recovery.PublishRetainedState(context.Background(), source, retained, []string{source}, record, 1<<20); err != nil {
		t.Fatal(err)
	}
	// Advance the base without committing the retained implementation file.
	recoveryCLIGit(t, source, "commit", "--allow-empty", "-m", "advance base")
	liveBase := recoveryCLIGit(t, source, "rev-parse", "HEAD")
	args := []string{"--record", filepath.Join(retained, recovery.RecordFileName), "--repository", destination, "--branch", "operator-recovery", root}
	var staleTemp string
	var stdout, stderr bytes.Buffer
	if code := runRecoveryRestore(args, &stdout, &stderr); code != 1 || !strings.Contains(stderr.String(), "retention deadline has expired") {
		t.Fatalf("unrenewed expired archive was not refused: %d %s", code, stderr.String())
	}
	if _, err := recovery.RenewRetention(context.Background(), filepath.Join(retained, recovery.RecordFileName), time.Now().UTC().Add(30*24*time.Hour), 1<<20); err != nil {
		t.Fatal(err)
	}
	if mode != "record" {
		layout := instance.NewLayout(root)
		inventory, err := runtimewiring.PrepareRecoveryInventory(root)
		if err != nil {
			t.Fatal(err)
		}
		_, path, err := recovery.PublishToInventoryWithEviction(context.Background(), source, inventory, []string{source}, record, 128, 1<<20, nil)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := recovery.RenewRetention(context.Background(), path, time.Now().UTC().Add(30*24*time.Hour), 1<<20); err != nil {
			t.Fatal(err)
		}
		run, err := journal.Create(layout.RunsDir(), journal.RunIdentity{Schema: journal.RunSchema, RunID: record.RunID, Workflow: "implementation", WorkflowVersion: 1, StartedAt: now}, nil)
		if err != nil {
			t.Fatal(err)
		}
		if err := run.Append(journal.Event{Type: journal.EventRunFinished, Status: string(journal.PhaseEscalated)}); err != nil {
			t.Fatal(err)
		}
		if err := run.Close(); err != nil {
			t.Fatal(err)
		}
		seedItemRepositoryForTest(t, layout, record.RunID, "7", identity)
		if mode == "resume-unrelated-stale-temp" {
			staleTemp = seedUnrelatedRecoveryWithStaleRetentionTemp(t, layout, source, inventory, identity, record)
		}
		args = []string{"--issue", "7", "--repository-key", identity.CanonicalKey(), "--repository", destination, "--branch", "operator-recovery", root}
		if mode == "http-issue" {
			serveRecoveryRestoreFixture(t, layout, identity)
		}
	}
	stdout.Reset()
	stderr.Reset()
	target := "operator-recovery"
	invoke := func() int { return runRecoveryRestore(args, &stdout, &stderr) }
	if resume {
		layout := instance.NewLayout(root)
		ledger, err := localscheduler.OpenClaimLedger(filepath.Join(layout.SchedulerDir(), claimLedgerFileName))
		if err != nil {
			t.Fatal(err)
		}
		if ok, _, err := ledger.Claim("7", "receiving-run", "implementation-recovery", time.Hour); err != nil || !ok {
			t.Fatalf("receiving claim: %t %v", ok, err)
		}
		seedItemRepositoryForTest(t, layout, "receiving-run", "7", identity)
		t.Setenv("GOOBERS_RUN_ID", "receiving-run")
		t.Setenv("GOOBERS_WORKFLOW", "implementation-recovery")
		target = providers.BranchName("implementation-recovery", "receiving-run")
		recoveryCLIGit(t, destination, "checkout", "-b", target)
		if mode == "resume-prepared" || mode == "resume-adopted" {
			registry, _ := journal.DefaultScrubber()
			prepared, err := restoreIssueRecovery(context.Background(), layout, identity.CanonicalKey(), "7", destination, "goobers/recovery-resume/receiving-run", registry)
			if err != nil {
				t.Fatal(err)
			}
			if mode == "resume-adopted" {
				if err := recovery.AdoptRestoredCommit(context.Background(), destination, target, base, prepared); err != nil {
					t.Fatal(err)
				}
			}
		}
		t.Chdir(destination)
		invoke = func() int { return runRecoveryResume([]string{root}, &stdout, &stderr) }
	}
	if code := invoke(); code != 0 {
		t.Fatalf("restore command returned %d: %s", code, stderr.String())
	}
	if staleTemp != "" {
		if _, err := os.Lstat(staleTemp); !os.IsNotExist(err) {
			t.Fatalf("unrelated stale retention temp survived successful restore: %v", err)
		}
	}
	if resume {
		assertRecoverySecretAbsent(t, stageToken, stdout.String(), stderr.String(), root, retained)
		data, err := os.ReadFile(filepath.Join(destination, recoveryResumeResultFile))
		if err != nil {
			t.Fatal(err)
		}
		var result recoveryResumeResult
		if err := json.Unmarshal(data, &result); err != nil || !result.Resumed || result.ResumedFromRun != record.RunID || result.RestoredCommit == "" {
			t.Fatalf("resume result = %+v, %v", result, err)
		}
		if result.Provenance == nil || *result.Provenance != *record.Provenance() {
			t.Fatalf("resume provenance = %+v, want %+v", result.Provenance, record.Provenance())
		}
		wantSource := recovery.SourceRun{Workflow: "implementation", Phase: string(journal.PhaseEscalated), TerminalSeq: lastRecoverySourceSeq(t, instance.NewLayout(root), record.RunID)}
		if result.SourceRun == nil || *result.SourceRun != wantSource {
			t.Fatalf("resume source run = %+v, want %+v", result.SourceRun, wantSource)
		}
		if err := os.Remove(filepath.Join(destination, recoveryResumeResultFile)); err != nil {
			t.Fatal(err)
		}
	}
	if parent := recoveryCLIGit(t, destination, "rev-parse", target+"^"); parent != liveBase {
		t.Fatalf("restore used stale base: %s != %s", parent, liveBase)
	}
	if data := recoveryCLIGit(t, destination, "show", target+":implementation.txt"); data != "retained implementation" {
		t.Fatalf("wrong restored content: %q", data)
	}
	wantHead := base
	if resume {
		wantHead = recoveryCLIGit(t, destination, "rev-parse", target)
		data, err := os.ReadFile(filepath.Join(destination, "implementation.txt"))
		if err != nil || string(data) != "retained implementation" {
			t.Fatalf("receiving run did not consume restored work: %q %v", data, err)
		}
	}
	if head := recoveryCLIGit(t, destination, "rev-parse", "HEAD"); head != wantHead {
		t.Fatal("restore moved the current checkout")
	}
	if status := recoveryCLIGit(t, destination, "status", "--porcelain"); status != "" {
		t.Fatalf("restore changed checkout/index: %s", status)
	}
	before := recoveryCLIGit(t, destination, "rev-parse", target)
	wantRetryCode := 1
	if resume {
		wantRetryCode = 0
		if refs := recoveryCLIGit(t, destination, "for-each-ref", "--format=%(refname)", "refs/heads/goobers/recovery-resume/"); refs != "" {
			t.Fatalf("completed adoption retained preparation branches: %s", refs)
		}
		// A replay acknowledges the verified effect, without reapplying it
		// onto a newer main or manufacturing a second implementation commit.
		recoveryCLIGit(t, source, "commit", "--allow-empty", "-m", "main after adoption")
	}
	if code := invoke(); code != wantRetryCode {
		t.Fatalf("existing branch was not refused: %d", code)
	}
	if resume {
		assertRecoverySecretAbsent(t, stageToken, stdout.String(), stderr.String(), root, retained)
		if err := os.Remove(filepath.Join(destination, recoveryResumeResultFile)); err != nil {
			t.Fatal(err)
		}
	}
	if after := recoveryCLIGit(t, destination, "rev-parse", target); after != before {
		t.Fatal("retry overwrote operator branch")
	}
}

func seedUnrelatedRecoveryWithStaleRetentionTemp(t *testing.T, layout instance.Layout, source, inventory string, identity providers.RepositoryRef, template recovery.Record) string {
	t.Helper()
	record := template
	record.RunID = "unrelated-recovery"
	record.CreatedAt = template.CreatedAt.Add(-time.Hour)
	var err error
	record.SnapshotSHA, err = recovery.CaptureSnapshot(t.Context(), source, record.RunID, record.CreatedAt)
	if err != nil {
		t.Fatal(err)
	}
	record.Ref, err = recovery.RefForSnapshot(record.RunID, record.SnapshotSHA)
	if err != nil {
		t.Fatal(err)
	}
	record.PatchDigest, err = recovery.WriteSnapshotPatch(t.Context(), source, record.BaseSHA, record.SnapshotSHA, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	_, path, err := recovery.PublishToInventoryWithEviction(t.Context(), source, inventory, []string{source}, record, 128, 1<<20, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := recovery.RenewRetention(t.Context(), path, time.Now().UTC().Add(30*24*time.Hour), 1<<20); err != nil {
		t.Fatal(err)
	}
	run, err := journal.Create(layout.RunsDir(), journal.RunIdentity{Schema: journal.RunSchema, RunID: record.RunID, Workflow: "implementation", WorkflowVersion: 1, StartedAt: record.CreatedAt}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := run.Append(journal.Event{Type: journal.EventRunFinished, Status: string(journal.PhaseEscalated)}); err != nil {
		t.Fatal(err)
	}
	if err := run.Close(); err != nil {
		t.Fatal(err)
	}
	seedItemRepositoryForTest(t, layout, record.RunID, "8", identity)
	temp := filepath.Join(filepath.Dir(path), ".retention.json.tmp-123")
	if err := os.WriteFile(temp, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	return temp
}

func assertRecoverySecretAbsent(t *testing.T, secret string, output ...string) {
	t.Helper()
	for _, value := range output {
		if strings.Contains(value, secret) {
			t.Fatalf("recovery secret leaked into command output: %q", secret)
		}
	}
	for _, root := range output[2:] {
		err := filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if entry.IsDir() {
				return nil
			}
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			if strings.Contains(string(data), secret) {
				t.Fatalf("recovery secret leaked into retained state %q", path)
			}
			return nil
		})
		if err != nil {
			t.Fatalf("scan retained recovery state %q: %v", root, err)
		}
	}
}

// Exercise the production delivery service and download/restore command with
// actual Git objects. The HTTP API's scoped-auth middleware is tested separately
// in httpapi; this fixture checks the claims bearer before invoking the service.
func serveRecoveryRestoreFixture(t *testing.T, layout instance.Layout, repo providers.RepositoryRef) {
	t.Helper()
	const runID = "receiving-run"
	ledger, err := localscheduler.OpenClaimLedger(filepath.Join(layout.SchedulerDir(), claimLedgerFileName))
	if err != nil {
		t.Fatal(err)
	}
	if ok, _, err := ledger.Claim("7", runID, "implementation-recovery", time.Hour); err != nil || !ok {
		t.Fatalf("receiving claim: %t %v", ok, err)
	}
	seedItemRepositoryForTest(t, layout, runID, "7", repo)
	service := recoveryDeliveryService{layout: layout}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/api/v1/runs/"+runID+"/recovery" || r.Header.Get("Authorization") != "Bearer recovery-test-claims" {
			t.Error("unexpected recovery request")
			w.WriteHeader(http.StatusForbidden)
			return
		}
		if err := service.StreamRecovery(r.Context(), runID, r.URL.Query().Get("repositoryKey"), r.URL.Query().Get("issue"), w); err != nil {
			t.Errorf("delivery service failed: %v", err)
		}
	}))
	t.Cleanup(server.Close)
	t.Setenv(claimsclient.EnvEndpoint, server.URL)
	t.Setenv(claimsclient.EnvToken, "recovery-test-claims")
	t.Setenv(claimsclient.EnvRunID, runID)
	t.Setenv("GOOBERS_CRED_REPO_PUSH", "resolved-stage-recovery-token")
}

// TestIntegrationRecoveryResumeAdoptsOverflowSnapshot verifies that
// `goobers recovery-resume` adopts a bundle-less overflow snapshot from a
// gaggle-scoped managed mirror (both when the receiving checkout is a linked
// worktree of that mirror and when it is a standalone clone), and replays
// idempotently after adoption.
func TestIntegrationRecoveryResumeAdoptsOverflowSnapshot(t *testing.T) {
	testdep.Require(t, "git")
	for _, linkedWorktree := range []bool{true, false} {
		name := "standalone-checkout"
		if linkedWorktree {
			name = "linked-worktree-gaggle"
		}
		t.Run(name, func(t *testing.T) {
			const stageToken = "stage-scoped-overflow-token"
			t.Setenv("GOOBERS_CRED_REPO_PUSH", stageToken)
			t.Setenv("GOOBERS_GITHUB_TOKEN", "")
			t.Setenv("GOOBERS_REPO_PROVIDER", "")
			t.Setenv("GOOBERS_REPO_OWNER", "")
			t.Setenv("GOOBERS_REPO_PROJECT", "")
			t.Setenv("GOOBERS_REPO_NAME", "")

			root := initDemo(t)
			layout := instance.NewLayout(root)
			cfg, err := instance.LoadConfig(layout.ConfigFile())
			if err != nil {
				t.Fatal(err)
			}
			configured := cfg.Repos[0]
			identity := providers.RepositoryRef{
				Provider: providers.ProviderKind(configured.Provider),
				URL:      configured.BaseURL,
				Owner:    configured.Owner,
				Project:  configured.Project,
				Name:     configured.Name,
			}
			remote, err := runner.DefaultRepoCloneURL(apiv1.RepoRef{
				Provider: apiv1.Provider(configured.Provider),
				BaseURL:  configured.BaseURL,
				Owner:    configured.Owner,
				Project:  configured.Project,
				Name:     configured.Name,
			})
			if err != nil {
				t.Fatal(err)
			}

			source := t.TempDir()
			recoveryCLIGit(t, source, "init", "--initial-branch=main")
			recoveryCLIGit(t, source, "commit", "--allow-empty", "-m", "base")
			base := recoveryCLIGit(t, source, "rev-parse", "HEAD")

			// Place the managed mirror under a gaggle-scoped workcopies root
			// with no legacy root workcopies symlink so multi-gaggle lookup is
			// exercised end-to-end.
			gaggleWorkcopies := layout.ForGaggle("alpha").WorkcopiesDir()
			if err := os.MkdirAll(gaggleWorkcopies, 0o755); err != nil {
				t.Fatal(err)
			}
			manager, err := worktree.NewManager(gaggleWorkcopies)
			if err != nil {
				t.Fatal(err)
			}
			previousCloneURL := runtimewiring.RepoCloneURL
			runtimewiring.RepoCloneURL = func(apiv1.RepoRef) (string, error) { return source, nil }
			t.Cleanup(func() { runtimewiring.RepoCloneURL = previousCloneURL })

			mirror, err := manager.WorkingCopy(t.Context(), source)
			if err != nil {
				t.Fatal(err)
			}

			// Capture snapshot in a scratch worktree of source, fetch it into
			// the managed mirror, and publish it ONLY to recovery-overflow/.
			scratch := t.TempDir()
			recoveryCLIGit(t, scratch, "clone", source, ".")
			if err := os.WriteFile(filepath.Join(scratch, "implementation.txt"), []byte("overflow retained implementation"), 0o600); err != nil {
				t.Fatal(err)
			}
			now := time.Now().UTC().Add(-time.Hour)
			record := recovery.Record{
				Version:       1,
				RunID:         "overflow-source-run",
				RepositoryKey: identity.CanonicalKey(),
				BaseSHA:       base,
				CreatedAt:     now,
				RetainUntil:   time.Now().UTC().Add(24 * time.Hour),
			}
			record.SnapshotSHA, err = recovery.CaptureSnapshot(t.Context(), scratch, record.RunID, now)
			if err != nil {
				t.Fatal(err)
			}
			record.Ref, err = recovery.RefForSnapshot(record.RunID, record.SnapshotSHA)
			if err != nil {
				t.Fatal(err)
			}
			record.PatchDigest, err = recovery.WriteSnapshotPatch(t.Context(), scratch, base, record.SnapshotSHA, io.Discard)
			if err != nil {
				t.Fatal(err)
			}
			recoveryCLIGit(t, scratch, "update-ref", record.Ref, record.SnapshotSHA)
			recoveryCLIGit(t, mirror, "fetch", "--no-tags", "--", scratch, record.Ref+":"+record.Ref)
			if _, _, err := recovery.PublishOverflow(t.Context(), mirror, runtimewiring.RecoveryOverflowRoot(layout), record); err != nil {
				t.Fatal(err)
			}

			// Advance upstream main without the retained work.
			recoveryCLIGit(t, source, "commit", "--allow-empty", "-m", "advance main")
			liveBase := recoveryCLIGit(t, source, "rev-parse", "HEAD")

			// Seed terminal source run journal + item repository mapping.
			run, err := journal.Create(layout.RunsDir(), journal.RunIdentity{
				Schema: journal.RunSchema, RunID: record.RunID,
				Workflow: "implementation", WorkflowVersion: 1, StartedAt: now,
			}, nil)
			if err != nil {
				t.Fatal(err)
			}
			if err := run.Append(journal.Event{Type: journal.EventRunFinished, Status: string(journal.PhaseEscalated)}); err != nil {
				t.Fatal(err)
			}
			if err := run.Close(); err != nil {
				t.Fatal(err)
			}
			seedItemRepositoryForTest(t, layout, record.RunID, "7", identity)

			// Set up receiving run claim and receiving checkout.
			const receivingRun = "receiving-overflow-run"
			const workflow = "implementation-recovery"
			ledger, err := localscheduler.OpenClaimLedger(filepath.Join(layout.SchedulerDir(), claimLedgerFileName))
			if err != nil {
				t.Fatal(err)
			}
			if ok, _, err := ledger.Claim("7", receivingRun, workflow, time.Hour); err != nil || !ok {
				t.Fatalf("receiving claim: %t %v", ok, err)
			}
			seedItemRepositoryForTest(t, layout, receivingRun, "7", identity)
			t.Setenv("GOOBERS_RUN_ID", receivingRun)
			t.Setenv("GOOBERS_WORKFLOW", workflow)
			target := providers.BranchName(workflow, receivingRun)

			var destination string
			if linkedWorktree {
				destination = filepath.Join(t.TempDir(), "wt-receiving")
				recoveryCLIGit(t, mirror, "worktree", "add", "-b", target, destination, base)
				t.Cleanup(func() {
					_ = testgit.Command("-c", "safe.bareRepository=all", "-C", mirror, "worktree", "remove", "--force", destination).Run()
				})
			} else {
				destination = t.TempDir()
				recoveryCLIGit(t, destination, "clone", source, ".")
				recoveryCLIGit(t, destination, "checkout", "-b", target, base)
			}
			recoveryCLIGit(t, destination, "config", "url."+source+".insteadOf", remote)
			t.Chdir(destination)

			var stdout, stderr bytes.Buffer
			if code := runRecoveryResume([]string{root}, &stdout, &stderr); code != 0 {
				t.Fatalf("recovery-resume failed on overflow record (code=%d): %s", code, stderr.String())
			}
			data, err := os.ReadFile(filepath.Join(destination, recoveryResumeResultFile))
			if err != nil {
				t.Fatal(err)
			}
			var result recoveryResumeResult
			if err := json.Unmarshal(data, &result); err != nil || !result.Resumed || result.ResumedFromRun != record.RunID || result.RestoredCommit == "" {
				t.Fatalf("resume result = %+v, %v", result, err)
			}
			if result.Provenance == nil || *result.Provenance != *record.Provenance() {
				t.Fatalf("resume provenance = %+v, want %+v", result.Provenance, record.Provenance())
			}
			if parent := recoveryCLIGit(t, destination, "rev-parse", target+"^"); parent != liveBase {
				t.Fatalf("restore used stale base: %s != %s", parent, liveBase)
			}
			restored, err := os.ReadFile(filepath.Join(destination, "implementation.txt"))
			if err != nil || string(restored) != "overflow retained implementation" {
				t.Fatalf("receiving run did not adopt overflow work: %q %v", restored, err)
			}
			if err := os.Remove(filepath.Join(destination, recoveryResumeResultFile)); err != nil {
				t.Fatal(err)
			}

			// Re-run after advancing main to verify idempotent replay on an
			// already-adopted overflow snapshot.
			before := recoveryCLIGit(t, destination, "rev-parse", target)
			recoveryCLIGit(t, source, "commit", "--allow-empty", "-m", "main after overflow adoption")
			stdout.Reset()
			stderr.Reset()
			if code := runRecoveryResume([]string{root}, &stdout, &stderr); code != 0 {
				t.Fatalf("recovery-resume replay failed on overflow record (code=%d): %s", code, stderr.String())
			}
			if after := recoveryCLIGit(t, destination, "rev-parse", target); after != before {
				t.Fatalf("replay moved receiving branch from %s to %s", before, after)
			}
		})
	}
}
