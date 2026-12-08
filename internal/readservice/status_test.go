package readservice

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	apiv1 "github.com/goobers/goobers/api/v1alpha1"
	"github.com/goobers/goobers/internal/claimrelease"
	"github.com/goobers/goobers/internal/instance"
	"github.com/goobers/goobers/internal/journal"
	"github.com/goobers/goobers/internal/localscheduler"
	"github.com/goobers/goobers/internal/readmodel"
	"github.com/goobers/goobers/internal/readprobe"
	"github.com/goobers/goobers/internal/telemetry"
	"github.com/goobers/goobers/internal/telemetry/rollup"
	"github.com/goobers/goobers/internal/workflow"
	"github.com/goobers/goobers/providers"
)

func TestListStatusRunsProjectsOperatorSummary(t *testing.T) {
	service, layout, machine := fixtureService(t)
	startedAt := time.Date(2026, 8, 17, 8, 0, 0, 0, time.UTC)
	run, clock := createFixtureRun(
		t, layout, machine, "operator-run", "implementation", "goobers",
		startedAt, journal.Trigger{Kind: journal.TriggerItem, Ref: "3088"}, true,
	)
	clock.now = startedAt.Add(time.Minute)
	if err := run.Append(journal.Event{
		Type: journal.EventStageFinished, Stage: "query-backlog", Status: "success",
		Outputs: map[string]any{
			"id": "3088", "title": "Operator status cannot answer run progress",
		},
	}); err != nil {
		t.Fatal(err)
	}
	if err := run.Append(journal.Event{
		Type: journal.EventStageFinished, Stage: "open-pr", Status: "success",
		Outputs: map[string]any{"id": "4001", "title": "PR title must not replace issue title"},
	}); err != nil {
		t.Fatal(err)
	}
	clock.now = startedAt.Add(2 * time.Minute)
	if err := run.Append(journal.Event{
		Type:        journal.EventRefTouched,
		ExternalRef: &journal.ExternalRef{Provider: "github", Kind: "issue", ID: "3088"},
		Runner:      map[string]any{"operation": "claim"},
	}); err != nil {
		t.Fatal(err)
	}
	clock.now = startedAt.Add(3 * time.Minute)
	if err := run.Append(journal.Event{Type: journal.EventStageStarted, Stage: "implementation"}); err != nil {
		t.Fatal(err)
	}
	clock.now = startedAt.Add(4 * time.Minute)
	if err := run.Append(journal.Event{Type: journal.EventStageHeartbeat, Stage: "implementation"}); err != nil {
		t.Fatal(err)
	}
	verdictData, err := json.Marshal(map[string]any{
		"decision":  "needs-changes",
		"rationale": "Add operator-facing claim drift.",
		"findings":  []map[string]any{{"severity": "error", "class": "substantive", "message": "Claim drift is invisible."}},
	})
	if err != nil {
		t.Fatal(err)
	}
	verdictRef, err := run.RecordArtifact("review-verdict.json", verdictData)
	if err != nil {
		t.Fatal(err)
	}
	clock.now = startedAt.Add(5 * time.Minute)
	if err := run.Append(journal.Event{
		Type: journal.EventGateEvaluated, Gate: "review", Verdict: "needs-changes", Ref: &verdictRef,
	}); err != nil {
		t.Fatal(err)
	}
	if err := run.Append(journal.Event{
		Type: journal.EventGateEvaluated, Gate: "local-ci", Verdict: "pass",
	}); err != nil {
		t.Fatal(err)
	}
	if err := run.Append(journal.Event{
		Type:  journal.EventError,
		Error: &journal.ErrorDetail{Code: "provider.rate_limit", Message: "quota exhausted"},
	}); err != nil {
		t.Fatal(err)
	}
	if err := run.Append(journal.Event{Type: journal.EventStageStarted, Stage: "implementation"}); err != nil {
		t.Fatal(err)
	}
	if err := run.Close(); err != nil {
		t.Fatal(err)
	}

	if err := os.MkdirAll(layout.SchedulerDir(), 0o755); err != nil {
		t.Fatal(err)
	}
	ledger, err := localscheduler.OpenClaimLedger(
		filepath.Join(layout.SchedulerDir(), "claims.json"),
		localscheduler.WithLedgerClock(func() time.Time { return startedAt.Add(5 * time.Minute) }),
	)
	if err != nil {
		t.Fatal(err)
	}
	ok, _, err := ledger.ClaimScoped(
		localscheduler.ClaimKey{Gaggle: "goobers", Provider: "github", ExternalID: "3088"},
		"operator-run", "implementation", time.Hour,
	)
	if err != nil || !ok {
		t.Fatalf("claim = %v, %v", ok, err)
	}
	service.now = func() time.Time { return startedAt.Add(6 * time.Minute) }
	service.sources.WorkItemLookup = func(context.Context, string, string) (providers.WorkItem, error) {
		return providers.WorkItem{
			Title:  "Operator status cannot answer run progress",
			Labels: []string{providers.LabelClaimed},
		}, nil
	}

	runs, err := service.ListStatusRuns(context.Background(), StatusRunOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if len(runs) != 1 {
		t.Fatalf("runs = %+v", runs)
	}
	got := runs[0].Operator
	if got.Issue == nil || got.Issue.Number != "3088" ||
		got.Issue.Title != "Operator status cannot answer run progress" {
		t.Fatalf("issue = %+v", got.Issue)
	}
	if got.CurrentStage != "implementation" || got.Trajectory != "implementing" ||
		got.LastHeartbeatAt == nil || !got.LastHeartbeatAt.Equal(startedAt.Add(4*time.Minute)) ||
		got.HeartbeatAgeMillis == nil || *got.HeartbeatAgeMillis != (2*time.Minute).Milliseconds() {
		t.Fatalf("liveness = %+v", got)
	}
	if got.Claim.LeaseStatus != "active" || got.Claim.ProviderMarker != "verified" {
		t.Fatalf("claim = %+v", got.Claim)
	}
	if got.LatestError == nil || got.LatestError.Code != "provider.rate_limit" ||
		got.Review == nil || got.Review.Verdict != "needs-changes" ||
		got.Review.Rationale != "Add operator-facing claim drift." {
		t.Fatalf("error/review = %+v", got)
	}
	if len(got.Review.Findings) != 1 || got.Review.Findings[0].Message != "Claim drift is invisible." || got.Review.LegacyFailAmbiguous {
		t.Fatalf("journal-backed review lost findings: %+v", got.Review)
	}
	if got.NextTransition != "finish implementation" || len(got.PotentialBlockers) != 2 {
		t.Fatalf("next/blockers = %+v", got)
	}

	service.sources.WorkItemLookup = func(context.Context, string, string) (providers.WorkItem, error) {
		return providers.WorkItem{}, nil
	}
	runs, err = service.ListStatusRuns(context.Background(), StatusRunOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if got := runs[0].Operator.Claim.ProviderMarker; got != "drift" {
		t.Fatalf("provider marker after label removal = %q, want drift", got)
	}

	service.sources.WorkItemLookup = func(context.Context, string, string) (providers.WorkItem, error) {
		return providers.WorkItem{}, errors.New("provider unavailable")
	}
	runs, err = service.ListStatusRuns(context.Background(), StatusRunOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if got := runs[0].Operator.Claim.ProviderMarker; got != "unavailable" {
		t.Fatalf("provider marker after lookup failure = %q, want unavailable", got)
	}
}

func TestTelemetryRetentionStatusReplaysAcrossReadersAndInstanceAPI(t *testing.T) {
	layout := instance.NewLayout(t.TempDir())
	passAt := time.Date(2026, 9, 12, 8, 0, 0, 0, time.UTC)
	journaledAt := passAt.Add(10 * time.Minute)
	enforceAt := passAt.Add(7 * 24 * time.Hour)
	log, _, err := journal.OpenInstanceLog(layout.SchedulerDir(), journal.WithClock(func() time.Time { return journaledAt }))
	if err != nil {
		t.Fatal(err)
	}
	if err := log.Append(journal.Event{Type: journal.EventTelemetryRetentionPass, Runner: map[string]any{
		"mode": "dry-run", "candidateCount": 17, "passAt": passAt.Format(time.RFC3339Nano),
		"enforceAt": enforceAt.Format(time.RFC3339Nano),
	}}); err != nil {
		t.Fatal(err)
	}
	if err := log.Close(); err != nil {
		t.Fatal(err)
	}
	config := &instance.Config{Telemetry: instance.TelemetryConfig{Retention: &instance.TelemetryRetentionConfig{
		Window: "30d", MaxRuns: 900,
	}}}
	newService := func() *Local {
		service, err := NewLocal(LocalSources{Layout: layout, Definitions: testDefinitions(), Config: config}, func() bool { return true })
		if err != nil {
			t.Fatal(err)
		}
		return service
	}

	for i, service := range []*Local{newService(), newService()} {
		status, err := service.SchedulerStatus(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		got := status.TelemetryRetention
		if got == nil || !got.Enabled || got.Window != "30d" || got.MaxRuns != 900 ||
			got.FirstEnable != "gracePeriod" || got.LastPassMode != "dry-run" || got.CandidateCount != 17 ||
			got.LastPassAt == nil || !got.LastPassAt.Equal(passAt) || got.EnforceAt == nil || !got.EnforceAt.Equal(enforceAt) {
			t.Fatalf("reader %d retention status = %+v", i, got)
		}
		api, err := service.Instance(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(api.TelemetryRetention, got) {
			t.Fatalf("reader %d instance retention = %+v, scheduler = %+v", i, api.TelemetryRetention, got)
		}
	}
	disabled := false
	config.Telemetry.Retention.Enabled = &disabled
	disabledStatus, err := newService().SchedulerStatus(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	got := disabledStatus.TelemetryRetention
	if got == nil || got.Enabled || got.EnforceAt != nil || got.LastPassMode != "dry-run" || got.CandidateCount != 17 {
		t.Fatalf("disabled policy retained misleading enforcement state or lost history: %+v", got)
	}
}

func TestListStatusRunsProjectsTerminalOperatorSummary(t *testing.T) {
	for _, phase := range []journal.RunPhase{journal.PhaseCompleted, journal.PhaseFailed} {
		t.Run(string(phase), func(t *testing.T) {
			service, layout, machine := fixtureService(t)
			startedAt := time.Date(2026, 8, 17, 8, 0, 0, 0, time.UTC)
			run, clock := createFixtureRun(
				t, layout, machine, "terminal-"+string(phase), "implementation", "goobers",
				startedAt, journal.Trigger{Kind: journal.TriggerItem, Ref: "3088"}, true,
			)
			clock.now = startedAt.Add(time.Minute)
			if err := run.Append(journal.Event{Type: journal.EventStageStarted, Stage: "implementation"}); err != nil {
				t.Fatal(err)
			}
			clock.now = startedAt.Add(2 * time.Minute)
			if err := run.Append(journal.Event{Type: journal.EventStageHeartbeat, Stage: "implementation"}); err != nil {
				t.Fatal(err)
			}
			if err := run.Append(journal.Event{
				Type:        journal.EventRefTouched,
				ExternalRef: &journal.ExternalRef{Provider: "github", Kind: "issue", ID: "3088"},
				Runner:      map[string]any{"operation": "claim"},
			}); err != nil {
				t.Fatal(err)
			}
			verdictData, err := json.Marshal(map[string]string{
				"decision": "needs-changes", "rationale": "Terminal review blocker.",
			})
			if err != nil {
				t.Fatal(err)
			}
			verdictRef, err := run.RecordArtifact("review-verdict.json", verdictData)
			if err != nil {
				t.Fatal(err)
			}
			if err := run.Append(journal.Event{
				Type: journal.EventGateEvaluated, Gate: "review", Verdict: "needs-changes", Ref: &verdictRef,
			}); err != nil {
				t.Fatal(err)
			}
			if err := run.Append(journal.Event{
				Type:  journal.EventError,
				Error: &journal.ErrorDetail{Code: "review.failed", Message: "changes required"},
			}); err != nil {
				t.Fatal(err)
			}
			finishFixtureRun(t, run, clock, phase)
			service.now = func() time.Time { return startedAt.Add(10 * time.Minute) }

			runs, err := service.ListStatusRuns(context.Background(), StatusRunOptions{})
			if err != nil {
				t.Fatal(err)
			}
			if len(runs) != 1 {
				t.Fatalf("runs = %+v", runs)
			}
			got := runs[0].Operator
			if got.LastHeartbeatAt == nil || !got.LastHeartbeatAt.Equal(startedAt.Add(2*time.Minute)) ||
				got.HeartbeatAgeMillis == nil || *got.HeartbeatAgeMillis != (8*time.Minute).Milliseconds() ||
				got.Liveness != "terminal" {
				t.Fatalf("liveness = %+v", got)
			}
			if got.Trajectory != "terminal" || got.NextTransition != "" ||
				got.Claim.ProviderMarker != "recorded" {
				t.Fatalf("terminal projection = %+v", got)
			}
			if len(got.PotentialBlockers) != 2 ||
				got.PotentialBlockers[0] != "review.failed: changes required" ||
				got.PotentialBlockers[1] != "review needs-changes: Terminal review blocker." {
				t.Fatalf("blockers = %+v", got.PotentialBlockers)
			}
		})
	}
}

func TestOperatorTrajectory(t *testing.T) {
	for stage, want := range map[string]string{
		"query-backlog":            "implementing",
		"gather-implement-context": "implementing",
		"implementation":           "implementing",
		"custom-active-stage":      "implementing",
		"reviewer":                 "review",
		"local-ci":                 "local CI",
		"push-branch":              "push",
		"open-pr":                  "open PR",
		"ci-poll":                  "CI poll",
		"issue-close-out":          "close-out",
	} {
		if got := operatorTrajectory(stage, journal.PhaseRunning); got != want {
			t.Errorf("operatorTrajectory(%q) = %q, want %q", stage, got, want)
		}
	}
	if got := operatorTrajectory("implementation", journal.PhaseCompleted); got != "terminal" {
		t.Fatalf("terminal trajectory = %q, want terminal", got)
	}
}

func TestDecorateOperatorClaimsVerifiesEveryRunningClaim(t *testing.T) {
	layout := instance.NewLayout(t.TempDir())
	if err := os.MkdirAll(layout.SchedulerDir(), 0o755); err != nil {
		t.Fatal(err)
	}
	// Anchored to the clock, not to a fixed date. decorateOperatorClaims
	// reopens the ledger WITHOUT a test clock, so the ledger's 30-day claim
	// history retention runs against the real now: a fixture pinned to a
	// calendar date silently ages past it and the released claim's history —
	// the thing this test asserts on — is pruned before the assertion runs.
	// Pinned to 2026-08-17T08:00Z, this test began failing on main at exactly
	// 2026-09-16T08:00Z, thirty days later, with no code change.
	now := time.Now().UTC()
	ledgerNow := now.Add(-2 * time.Hour)
	ledger, err := localscheduler.OpenClaimLedger(
		filepath.Join(layout.SchedulerDir(), "claims.json"),
		localscheduler.WithLedgerClock(func() time.Time { return ledgerNow }),
	)
	if err != nil {
		t.Fatal(err)
	}
	ok, _, err := ledger.ClaimScoped(
		localscheduler.ClaimKey{Gaggle: "goobers", Provider: "github", ExternalID: "2"},
		"expired", "implementation", time.Hour,
	)
	if err != nil || !ok {
		t.Fatalf("claim = %v, %v", ok, err)
	}
	ledgerNow = now
	activeKey := localscheduler.ClaimKey{Gaggle: "goobers", Provider: "github", ExternalID: "1"}
	ok, _, err = ledger.ClaimScoped(activeKey, "active", "implementation", time.Hour)
	if err != nil || !ok {
		t.Fatalf("active claim = %v, %v", ok, err)
	}
	releasedKey := localscheduler.ClaimKey{Gaggle: "goobers", Provider: "github", ExternalID: "3"}
	ok, _, err = ledger.ClaimScoped(releasedKey, "released", "implementation", time.Hour)
	if err != nil || !ok {
		t.Fatalf("released claim = %v, %v", ok, err)
	}
	if err := ledger.ReleaseScoped(releasedKey, "released", claimrelease.Completed.Reason()); err != nil {
		t.Fatal(err)
	}
	lookups := 0
	service := &Local{sources: LocalSources{
		Layout: layout,
		WorkItemLookup: func(_ context.Context, _, itemID string) (providers.WorkItem, error) {
			lookups++
			if itemID == "1" {
				return providers.WorkItem{Labels: []string{providers.LabelClaimed}}, nil
			}
			if itemID == "4" {
				return providers.WorkItem{Labels: []string{providers.LabelNeedsHuman}}, nil
			}
			return providers.WorkItem{}, nil
		},
	}}
	runs := []RunSummary{
		{
			ID: "active", Gaggle: "goobers", Phase: journal.PhaseRunning,
			Operator: OperatorRunSummary{
				Issue: &OperatorIssue{Number: "1"},
				Claim: OperatorClaim{LeaseStatus: "none", ProviderMarker: "recorded"},
			},
		},
		{
			ID: "expired", Gaggle: "goobers", Phase: journal.PhaseRunning,
			Operator: OperatorRunSummary{
				Issue: &OperatorIssue{Number: "2"},
				Claim: OperatorClaim{LeaseStatus: "none", ProviderMarker: "recorded"},
			},
		},
		{
			ID: "released", Gaggle: "goobers", Phase: journal.PhaseRunning,
			Operator: OperatorRunSummary{
				Issue: &OperatorIssue{Number: "3"},
				Claim: OperatorClaim{LeaseStatus: "none", ProviderMarker: "recorded"},
			},
		},
		{
			ID: "historical", Gaggle: "goobers", Phase: journal.PhaseFailed,
			Operator: OperatorRunSummary{
				Issue: &OperatorIssue{Number: "4"},
				Claim: OperatorClaim{LeaseStatus: "none", ProviderMarker: "recorded"},
			},
		},
	}
	if err := service.decorateOperatorClaims(context.Background(), runs, now); err != nil {
		t.Fatal(err)
	}
	if lookups != 4 {
		t.Fatalf("provider lookups = %d, want every linked work item", lookups)
	}
	if got := runs[0].Operator.Claim; got.LeaseStatus != "active" || got.ProviderMarker != "verified" {
		t.Fatalf("active claim = %+v", got)
	}
	if got := runs[1].Operator.Claim; got.LeaseStatus != "expired" || got.ProviderMarker != "not-present" {
		t.Fatalf("expired claim = %+v", got)
	}
	if got := runs[2].Operator.Claim; got.LeaseStatus != "released" || got.ProviderMarker != "not-present" {
		t.Fatalf("released claim = %+v", got)
	}
	if got := runs[3].Operator.Claim.ProviderMarker; got != "recorded" {
		t.Fatalf("historical provider marker = %q, want recorded history", got)
	}
	if got := runs[3].Operator.Issue.Labels; len(got) != 1 || got[0] != providers.LabelNeedsHuman {
		t.Fatalf("historical issue labels = %v, want current provider labels", got)
	}
}

// TestDecorateOperatorClaimsKeepsReaderCredentialGapOutOfRunBlockers pins the
// #3346 shape exactly: two healthy running runs, claims ACTIVE, markers really
// on the provider — but the status invocation itself has no credential to check
// them. That must surface as a diagnostics limitation, never as the runs' own
// blockers, and it must not disturb the rest of the operator projection.
func TestDecorateOperatorClaimsKeepsReaderCredentialGapOutOfRunBlockers(t *testing.T) {
	layout := instance.NewLayout(t.TempDir())
	if err := os.MkdirAll(layout.SchedulerDir(), 0o755); err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 8, 20, 3, 15, 0, 0, time.UTC)
	ledger, err := localscheduler.OpenClaimLedger(
		filepath.Join(layout.SchedulerDir(), "claims.json"),
		localscheduler.WithLedgerClock(func() time.Time { return now }),
	)
	if err != nil {
		t.Fatal(err)
	}
	for _, run := range []struct{ id, itemID string }{{"run-a", "3344"}, {"run-b", "3345"}} {
		ok, _, err := ledger.ClaimScoped(
			localscheduler.ClaimKey{Gaggle: "goobers", Provider: "github", ExternalID: run.itemID},
			run.id, "implementation", time.Hour,
		)
		if err != nil || !ok {
			t.Fatalf("claim %s = %v, %v", run.id, ok, err)
		}
	}
	credentialGap := errors.New(
		"no credential in GOOBERS_CRED_GITHUB_ISSUES_READ env var — this subcommand " +
			`must run as a stage declaring capabilities: ["github:issues:read"]`,
	)
	service := &Local{sources: LocalSources{
		Layout: layout,
		WorkItemLookup: func(context.Context, string, string) (providers.WorkItem, error) {
			return providers.WorkItem{}, credentialGap
		},
	}}
	runs := []RunSummary{
		{
			ID: "run-a", Gaggle: "goobers", Phase: journal.PhaseRunning,
			Operator: OperatorRunSummary{
				Issue:             &OperatorIssue{Number: "3344"},
				Claim:             OperatorClaim{LeaseStatus: "none", ProviderMarker: "recorded"},
				PotentialBlockers: []string{},
			},
		},
		{
			ID: "run-b", Gaggle: "goobers", Phase: journal.PhaseRunning,
			Operator: OperatorRunSummary{
				Issue:             &OperatorIssue{Number: "3345"},
				Claim:             OperatorClaim{LeaseStatus: "none", ProviderMarker: "recorded"},
				PotentialBlockers: []string{},
			},
		},
	}
	if err := service.decorateOperatorClaims(context.Background(), runs, now); err != nil {
		t.Fatal(err)
	}
	for i := range runs {
		got := runs[i].Operator
		if len(got.PotentialBlockers) != 0 {
			t.Fatalf("run %s blockers = %+v, want none: a reader credential gap is not a run blocker",
				runs[i].ID, got.PotentialBlockers)
		}
		if len(got.DiagnosticsLimitations) != 1 ||
			got.DiagnosticsLimitations[0] != "provider claim marker verification unavailable: "+credentialGap.Error() {
			t.Fatalf("run %s diagnostics = %+v", runs[i].ID, got.DiagnosticsLimitations)
		}
		// The lease is still reported as live and the marker as merely
		// unverified — the run's own state must read healthy.
		if got.Claim.LeaseStatus != "active" || got.Claim.ProviderMarker != "unavailable" {
			t.Fatalf("run %s claim = %+v", runs[i].ID, got.Claim)
		}
	}
}

// TestDecorateOperatorClaimsReportsRealMarkerDriftAsBlocker guards the other
// direction of the #3346 split: genuine claim drift the reader *did* observe
// stays a run blocker and produces no diagnostics limitation.
func TestDecorateOperatorClaimsReportsRealMarkerDriftAsBlocker(t *testing.T) {
	layout := instance.NewLayout(t.TempDir())
	if err := os.MkdirAll(layout.SchedulerDir(), 0o755); err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 8, 20, 3, 15, 0, 0, time.UTC)
	ledger, err := localscheduler.OpenClaimLedger(
		filepath.Join(layout.SchedulerDir(), "claims.json"),
		localscheduler.WithLedgerClock(func() time.Time { return now }),
	)
	if err != nil {
		t.Fatal(err)
	}
	ok, _, err := ledger.ClaimScoped(
		localscheduler.ClaimKey{Gaggle: "goobers", Provider: "github", ExternalID: "3344"},
		"run-a", "implementation", time.Hour,
	)
	if err != nil || !ok {
		t.Fatalf("claim = %v, %v", ok, err)
	}
	service := &Local{sources: LocalSources{
		Layout: layout,
		WorkItemLookup: func(context.Context, string, string) (providers.WorkItem, error) {
			return providers.WorkItem{}, nil
		},
	}}
	runs := []RunSummary{{
		ID: "run-a", Gaggle: "goobers", Phase: journal.PhaseRunning,
		Operator: OperatorRunSummary{
			Issue:             &OperatorIssue{Number: "3344"},
			Claim:             OperatorClaim{LeaseStatus: "none", ProviderMarker: "recorded"},
			PotentialBlockers: []string{},
		},
	}}
	if err := service.decorateOperatorClaims(context.Background(), runs, now); err != nil {
		t.Fatal(err)
	}
	got := runs[0].Operator
	if len(got.PotentialBlockers) != 1 ||
		got.PotentialBlockers[0] != "active claim lease has no provider marker" {
		t.Fatalf("blockers = %+v, want the observed drift", got.PotentialBlockers)
	}
	if len(got.DiagnosticsLimitations) != 0 {
		t.Fatalf("diagnostics = %+v, want none when the reader could see the item", got.DiagnosticsLimitations)
	}
}

// TestDecorateOperatorClaimsSkipsPullRequestClaims pins #6798: a merge-review
// or pr-remediation run's claim ("pr/<n>") is a ledger-only lease with no
// provider claim marker, and its key is not a work-item id. It must be
// reported as not-applicable without a work-item lookup — handing "pr/<n>" to
// the work-item API failed (ADO: "work item id must be a positive integer")
// and surfaced as a spurious diagnostics limitation — while work-item claims
// in the same pass are still verified.
func TestDecorateOperatorClaimsSkipsPullRequestClaims(t *testing.T) {
	layout := instance.NewLayout(t.TempDir())
	if err := os.MkdirAll(layout.SchedulerDir(), 0o755); err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 8, 20, 3, 15, 0, 0, time.UTC)
	ledger, err := localscheduler.OpenClaimLedger(
		filepath.Join(layout.SchedulerDir(), "claims.json"),
		localscheduler.WithLedgerClock(func() time.Time { return now }),
	)
	if err != nil {
		t.Fatal(err)
	}
	for _, claim := range []struct{ runID, itemID, workflow string }{
		{"run-pr", "pr/536", "merge-review"},
		{"run-issue", "3344", "implementation"},
	} {
		ok, _, err := ledger.ClaimScoped(
			localscheduler.ClaimKey{Gaggle: "goobers", Provider: "ado", ExternalID: claim.itemID},
			claim.runID, claim.workflow, time.Hour,
		)
		if err != nil || !ok {
			t.Fatalf("claim %s = %v, %v", claim.itemID, ok, err)
		}
	}
	var looked []string
	service := &Local{sources: LocalSources{
		Layout: layout,
		WorkItemLookup: func(_ context.Context, _, itemID string) (providers.WorkItem, error) {
			looked = append(looked, itemID)
			if itemID != "3344" {
				return providers.WorkItem{}, errors.New("ADO work item id must be a positive integer")
			}
			return providers.WorkItem{Labels: []string{providers.LabelClaimed}}, nil
		},
	}}
	runs := []RunSummary{
		{
			// No issue of its own: the projection fills it from the active
			// ledger entry, as for a live merge-review run.
			ID: "run-pr", Gaggle: "goobers", Phase: journal.PhaseRunning,
			Operator: OperatorRunSummary{
				Claim:             OperatorClaim{LeaseStatus: "none", ProviderMarker: "not-recorded"},
				PotentialBlockers: []string{},
			},
		},
		{
			ID: "run-pr-failed", Gaggle: "goobers", Phase: journal.PhaseFailed,
			Operator: OperatorRunSummary{
				Issue: &OperatorIssue{Number: "pr/537"},
				Claim: OperatorClaim{LeaseStatus: "none", ProviderMarker: "not-recorded"},
			},
		},
		{
			ID: "run-issue", Gaggle: "goobers", Phase: journal.PhaseRunning,
			Operator: OperatorRunSummary{
				Issue: &OperatorIssue{Number: "3344"},
				Claim: OperatorClaim{LeaseStatus: "none", ProviderMarker: "recorded"},
			},
		},
	}
	if err := service.decorateOperatorClaims(context.Background(), runs, now); err != nil {
		t.Fatal(err)
	}
	if len(looked) != 1 || looked[0] != "3344" {
		t.Fatalf("work-item lookups = %v, want only the work-item claim", looked)
	}
	for _, run := range runs[:2] {
		got := run.Operator
		if got.Issue == nil || !strings.HasPrefix(got.Issue.Number, localscheduler.PullRequestItemIDPrefix) {
			t.Fatalf("run %s issue = %+v, want the PR claim key", run.ID, got.Issue)
		}
		if got.Claim.ProviderMarker != "not-applicable" {
			t.Fatalf("run %s provider marker = %q, want not-applicable", run.ID, got.Claim.ProviderMarker)
		}
		if len(got.DiagnosticsLimitations) != 0 || len(got.PotentialBlockers) != 0 {
			t.Fatalf("run %s diagnostics = %+v, blockers = %+v, want none for a PR claim",
				run.ID, got.DiagnosticsLimitations, got.PotentialBlockers)
		}
	}
	if got := runs[0].Operator.Claim.LeaseStatus; got != "active" {
		t.Fatalf("PR lease status = %q, want the lease still reported active", got)
	}
	if got := runs[2].Operator.Claim; got.LeaseStatus != "active" || got.ProviderMarker != "verified" {
		t.Fatalf("work-item claim = %+v, want verified", got)
	}
}

// TestDecorateOperatorClaimsVerifiesTheLeasedItem pins that the lease, not the
// displayed issue, decides what is verified. A merge-review run's post-merge
// stages record the linked issue as a ref.touched "issue", so its display
// number becomes a real work item while its lease is still "pr/<n>";
// verifying that issue's claimed label against the PR lease manufactured an
// "active claim lease has no provider marker" blocker. Conversely a work-item
// lease is verified against the leased item even when the display number is
// something else (a backlog worker's trigger ref is its workflow name until
// the claim stage records the item).
func TestDecorateOperatorClaimsVerifiesTheLeasedItem(t *testing.T) {
	layout := instance.NewLayout(t.TempDir())
	if err := os.MkdirAll(layout.SchedulerDir(), 0o755); err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	ledger, err := localscheduler.OpenClaimLedger(
		filepath.Join(layout.SchedulerDir(), "claims.json"),
		localscheduler.WithLedgerClock(func() time.Time { return now }),
	)
	if err != nil {
		t.Fatal(err)
	}
	claim := func(runID, itemID string) localscheduler.ClaimKey {
		t.Helper()
		key := localscheduler.ClaimKey{Gaggle: "goobers", Provider: "ado", ExternalID: itemID}
		ok, _, err := ledger.ClaimScoped(key, runID, "workflow", time.Hour)
		if err != nil || !ok {
			t.Fatalf("claim %s = %v, %v", itemID, ok, err)
		}
		return key
	}
	claim("merge-active", "pr/536")
	if err := ledger.ReleaseScoped(claim("merge-released", "pr/538"), "merge-released", claimrelease.Completed.Reason()); err != nil {
		t.Fatal(err)
	}
	claim("worker", "3345")
	var looked []string
	service := &Local{sources: LocalSources{
		Layout: layout,
		WorkItemLookup: func(_ context.Context, _, itemID string) (providers.WorkItem, error) {
			looked = append(looked, itemID)
			switch itemID {
			case "3345":
				return providers.WorkItem{Title: "leased item", Labels: []string{providers.LabelClaimed}}, nil
			case "6798", "6799":
				// The linked issues carry no claimed label.
				return providers.WorkItem{}, nil
			default:
				return providers.WorkItem{}, errors.New("ADO work item id must be a positive integer")
			}
		},
	}}
	runs := []RunSummary{
		{
			ID: "merge-active", Gaggle: "goobers", Phase: journal.PhaseRunning,
			Operator: OperatorRunSummary{
				Issue:             &OperatorIssue{Number: "6798"},
				Claim:             OperatorClaim{LeaseStatus: "none", ProviderMarker: "recorded"},
				PotentialBlockers: []string{},
			},
		},
		{
			ID: "merge-released", Gaggle: "goobers", Phase: journal.PhaseRunning,
			Operator: OperatorRunSummary{
				Issue:             &OperatorIssue{Number: "6799"},
				Claim:             OperatorClaim{LeaseStatus: "none", ProviderMarker: "recorded"},
				PotentialBlockers: []string{},
			},
		},
		{
			ID: "worker", Gaggle: "goobers", Phase: journal.PhaseRunning,
			Operator: OperatorRunSummary{
				Issue:             &OperatorIssue{Number: "implementation"},
				Claim:             OperatorClaim{LeaseStatus: "none", ProviderMarker: "not-recorded"},
				PotentialBlockers: []string{},
			},
		},
	}
	if err := service.decorateOperatorClaims(context.Background(), runs, now); err != nil {
		t.Fatal(err)
	}
	if len(looked) != 1 || looked[0] != "3345" {
		t.Fatalf("work-item lookups = %v, want only the leased work item", looked)
	}
	for _, run := range runs[:2] {
		got := run.Operator
		if got.Claim.ProviderMarker != "not-applicable" ||
			len(got.PotentialBlockers) != 0 || len(got.DiagnosticsLimitations) != 0 {
			t.Fatalf("run %s operator = %+v, want a not-applicable PR claim with no blockers or diagnostics",
				run.ID, got)
		}
		if got.Issue.Labels != nil {
			t.Fatalf("run %s issue labels = %v, want the linked issue left undecorated", run.ID, got.Issue.Labels)
		}
	}
	if got := runs[0].Operator.Claim.LeaseStatus; got != "active" {
		t.Fatalf("active PR lease status = %q", got)
	}
	if got := runs[1].Operator.Claim.LeaseStatus; got != "released" {
		t.Fatalf("released PR lease status = %q", got)
	}
	worker := runs[2].Operator
	if worker.Claim.LeaseStatus != "active" || worker.Claim.ProviderMarker != "verified" ||
		len(worker.PotentialBlockers) != 0 || len(worker.DiagnosticsLimitations) != 0 {
		t.Fatalf("worker operator = %+v, want the leased item verified", worker)
	}
	// The displayed issue is not the item that was read, so it is not
	// decorated with that item's title or labels.
	if worker.Issue.Number != "implementation" || worker.Issue.Title != "" || worker.Issue.Labels != nil {
		t.Fatalf("worker issue = %+v, want the display issue left as projected", worker.Issue)
	}
}

// TestDecorateOperatorClaimsSkipsEveryLedgerOnlyLease extends #6798 past PR
// claims: advisory-review and decomposition-target leases are ledger-only
// too, a run holding several leases is verified on its work-item lease
// rather than whichever key sorts first, and a backlog worker that has not
// claimed anything yet is not looked up by its workflow name.
func TestDecorateOperatorClaimsSkipsEveryLedgerOnlyLease(t *testing.T) {
	layout := instance.NewLayout(t.TempDir())
	if err := os.MkdirAll(layout.SchedulerDir(), 0o755); err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	clock := now.Add(-time.Hour)
	ledger, err := localscheduler.OpenClaimLedger(
		filepath.Join(layout.SchedulerDir(), "claims.json"),
		localscheduler.WithLedgerClock(func() time.Time { return clock }),
	)
	if err != nil {
		t.Fatal(err)
	}
	claim := func(runID, itemID string) localscheduler.ClaimKey {
		t.Helper()
		key := localscheduler.ClaimKey{Gaggle: "goobers", Provider: "github", ExternalID: itemID}
		ok, _, err := ledger.ClaimScoped(key, runID, "workflow", 2*time.Hour)
		if err != nil || !ok {
			t.Fatalf("claim %s = %v, %v", itemID, ok, err)
		}
		return key
	}
	release := func(key localscheduler.ClaimKey, runID string) {
		t.Helper()
		if err := ledger.ReleaseScoped(key, runID, claimrelease.Completed.Reason()); err != nil {
			t.Fatal(err)
		}
	}
	claim("advisory", "advisory-pr/acme/app/security/12")
	claim("target", "decomposition-target:3344")
	// "advisory-pr/…" sorts before "wi-7", so the first lease by key is the
	// ledger-only one; the work-item lease must still be the one verified.
	claim("mixed", "advisory-pr/acme/app/security/13")
	claim("mixed", "wi-7")
	// The work-item lease ended before the decomposition-target lease: the
	// most recent release is ledger-only, the work item is still preferred.
	release(claim("publisher", "3347"), "publisher")
	clock = clock.Add(time.Minute)
	release(claim("publisher", "decomposition-target:3347"), "publisher")
	clock = now

	var looked []string
	service := &Local{sources: LocalSources{
		Layout: layout,
		WorkItemLookup: func(_ context.Context, _, itemID string) (providers.WorkItem, error) {
			looked = append(looked, itemID)
			switch itemID {
			case "wi-7":
				return providers.WorkItem{Labels: []string{providers.LabelClaimed}}, nil
			case "3347":
				return providers.WorkItem{}, nil
			default:
				return providers.WorkItem{}, errors.New("work item id must be a positive integer")
			}
		},
	}}
	running := func(id, workflow string, issue *OperatorIssue) RunSummary {
		return RunSummary{
			ID: id, Gaggle: "goobers", Workflow: workflow, Phase: journal.PhaseRunning,
			Operator: OperatorRunSummary{
				Issue:             issue,
				Claim:             OperatorClaim{LeaseStatus: "none", ProviderMarker: "not-recorded"},
				PotentialBlockers: []string{},
			},
		}
	}
	runs := []RunSummary{
		running("advisory", "advisory-review", nil),
		running("target", "decomposition", nil),
		running("mixed", "implementation", nil),
		running("publisher", "decomposition", &OperatorIssue{Number: "3347"}),
		running("worker", "implementation", &OperatorIssue{Number: "implementation"}),
	}
	if err := service.decorateOperatorClaims(context.Background(), runs, now); err != nil {
		t.Fatal(err)
	}
	if strings.Join(looked, ",") != "wi-7,3347" {
		t.Fatalf("work-item lookups = %v, want only the work-item leases", looked)
	}
	for _, run := range runs {
		if len(run.Operator.DiagnosticsLimitations) != 0 {
			t.Fatalf("run %s diagnostics = %+v, want none", run.ID, run.Operator.DiagnosticsLimitations)
		}
	}
	for _, run := range runs[:2] {
		if got := run.Operator.Claim; got.LeaseStatus != "active" || got.ProviderMarker != "not-applicable" {
			t.Fatalf("run %s claim = %+v, want an active not-applicable ledger-only lease", run.ID, got)
		}
	}
	if got := runs[2].Operator; got.Claim.LeaseStatus != "active" || got.Claim.ProviderMarker != "verified" ||
		got.Issue == nil || got.Issue.Number != "wi-7" {
		t.Fatalf("mixed-lease run = %+v, want its work-item lease verified", got)
	}
	if got := runs[3].Operator.Claim; got.LeaseStatus != "released" || got.ProviderMarker != "not-present" {
		t.Fatalf("publisher claim = %+v, want the released work item checked", got)
	}
	if got := runs[4].Operator; got.Claim.ProviderMarker != "not-recorded" || len(got.PotentialBlockers) != 0 {
		t.Fatalf("pending worker = %+v, want no lookup and no verdict before it claims", got)
	}
}

func TestParseProviderQuotaResumeTime(t *testing.T) {
	resetAt := time.Date(2026, 7, 17, 4, 0, 0, 0, time.UTC)
	reason := localscheduler.ReasonProviderQuota + ": resumes at " + resetAt.Format(time.RFC3339)
	got, ok := parseProviderQuotaResumeTime(reason)
	if !ok || !got.Equal(resetAt) {
		t.Fatalf("parseProviderQuotaResumeTime(%q) = %v, %v; want %v, true", reason, got, ok, resetAt)
	}

	for _, invalid := range []string{
		localscheduler.ReasonMaxParallel,
		localscheduler.ReasonBudget,
		"provider-quota",
		localscheduler.ReasonProviderQuota + ": resumes at not-a-time",
	} {
		if _, ok := parseProviderQuotaResumeTime(invalid); ok {
			t.Errorf("parseProviderQuotaResumeTime(%q) = ok, want rejected", invalid)
		}
	}
}

func TestSchedulerStatusProjectsLatestProviderQuotaPause(t *testing.T) {
	layout := instance.NewLayout(t.TempDir())
	log, _, err := journal.OpenInstanceLog(layout.SchedulerDir())
	if err != nil {
		t.Fatal(err)
	}
	staleReset := time.Date(2026, 7, 17, 2, 0, 0, 0, time.UTC)
	activeReset := staleReset.Add(time.Hour)
	for _, event := range []journal.Event{
		{Type: journal.EventTickSkipped, Reason: localscheduler.ReasonProviderQuota + ": resumes at " + staleReset.Format(time.RFC3339)},
		{Type: journal.EventTickSkipped, Reason: localscheduler.ReasonMaxParallel},
		{Type: journal.EventTickSkipped, Reason: localscheduler.ReasonProviderQuota + ": resumes at " + activeReset.Format(time.RFC3339)},
	} {
		if err := log.Append(event); err != nil {
			t.Fatal(err)
		}
	}
	if err := log.Close(); err != nil {
		t.Fatal(err)
	}
	service, err := NewLocal(LocalSources{
		Layout:      layout,
		Definitions: testDefinitions(),
	}, func() bool { return true })
	if err != nil {
		t.Fatal(err)
	}

	status, err := service.SchedulerStatus(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if status.ProviderQuotaResumeAt == nil || !status.ProviderQuotaResumeAt.Equal(activeReset) {
		t.Fatalf("ProviderQuotaResumeAt = %v, want %v", status.ProviderQuotaResumeAt, activeReset)
	}
}

// #5596: a rejected config reload leaves the previous config in force, and
// status must say so until a reload is accepted or the daemon restarts.
func TestSchedulerStatusProjectsLatestConfigReloadRejection(t *testing.T) {
	layout := instance.NewLayout(t.TempDir())
	log, _, err := journal.OpenInstanceLog(layout.SchedulerDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = log.Close() })
	service, err := NewLocal(LocalSources{Layout: layout, Definitions: testDefinitions()}, func() bool { return true })
	if err != nil {
		t.Fatal(err)
	}
	rejected := func(digest, message string) journal.Event {
		return journal.Event{
			Type:   journal.EventConfigReloadRejected,
			Error:  &journal.ErrorDetail{Code: "config_reload_rejected", Message: message},
			Runner: map[string]any{"oldDigest": "applied", "newDigest": digest},
		}
	}
	for _, step := range []struct {
		event       journal.Event
		wantDigest  string
		wantMessage string
	}{
		{event: rejected("first", "status 403 Forbidden"), wantDigest: "first", wantMessage: "status 403 Forbidden"},
		{event: rejected("second", "config directory invalid"), wantDigest: "second", wantMessage: "config directory invalid"},
		{event: journal.Event{Type: journal.EventConfigReloaded}},
		{event: rejected("third", "status 429 Too Many Requests"), wantDigest: "third", wantMessage: "status 429 Too Many Requests"},
		{event: journal.Event{Type: journal.EventDaemonStarted}},
	} {
		if err := log.Append(step.event); err != nil {
			t.Fatal(err)
		}
		status, err := service.SchedulerStatus(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		got := status.ConfigReloadRejection
		if step.wantDigest == "" {
			if got != nil {
				t.Fatalf("after %s ConfigReloadRejection = %+v, want nil", step.event.Type, got)
			}
			continue
		}
		if got == nil || got.Digest != step.wantDigest || got.Message != step.wantMessage || got.At.IsZero() {
			t.Fatalf("after %s ConfigReloadRejection = %+v, want digest %q message %q", step.event.Type, got, step.wantDigest, step.wantMessage)
		}
	}
}

func TestSchedulerStatusProjectsRefillOccupancyAndBlockingCondition(t *testing.T) {
	layout := instance.NewLayout(t.TempDir())
	log, _, err := journal.OpenInstanceLog(layout.SchedulerDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := log.Append(journal.Event{
		Type:     journal.EventTickSkipped,
		Gaggle:   "goobers",
		Workflow: "implementation",
		Reason:   "refill blocked: " + localscheduler.ReasonBudget,
	}); err != nil {
		t.Fatal(err)
	}
	if err := log.Close(); err != nil {
		t.Fatal(err)
	}
	definitions := testDefinitions()
	definitions.Workflows = []apiv1.Workflow{{
		ObjectMeta: metav1.ObjectMeta{Name: "implementation"},
		Spec: apiv1.WorkflowSpec{
			Gaggle:    "goobers",
			Triggers:  []apiv1.Trigger{{Type: apiv1.TriggerManual}},
			Start:     "stage",
			Tasks:     []apiv1.Task{{Name: "stage", Type: apiv1.TaskDeterministic, Goal: "noop", Run: &apiv1.DeterministicRun{Command: []string{"true"}}}},
			Readiness: apiv1.ReadinessConditions{DesiredConcurrentRuns: 2, MaxConcurrentRuns: 4},
		},
	}}
	service, err := NewLocal(LocalSources{
		Layout:      layout,
		Definitions: definitions,
	}, func() bool { return true })
	if err != nil {
		t.Fatal(err)
	}
	status, err := service.SchedulerStatus(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(status.RefillOccupancy) != 1 {
		t.Fatalf("RefillOccupancy = %+v", status.RefillOccupancy)
	}
	occupancy := status.RefillOccupancy[0]
	if occupancy.Gaggle != "goobers" || occupancy.Workflow != "implementation" ||
		occupancy.DesiredRuns != 2 || occupancy.ActiveRuns != 0 ||
		!occupancy.AdmissionBlocked || occupancy.BlockingCondition != localscheduler.ReasonBudget {
		t.Fatalf("occupancy = %+v", occupancy)
	}

	log, _, err = journal.OpenInstanceLog(layout.SchedulerDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := log.Append(journal.Event{
		Type:     journal.EventTriggerFired,
		Gaggle:   "goobers",
		Workflow: "implementation",
		Reason:   "refill occupancy",
	}); err != nil {
		t.Fatal(err)
	}
	if err := log.Close(); err != nil {
		t.Fatal(err)
	}
	status, err = service.SchedulerStatus(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if status.RefillOccupancy[0].AdmissionBlocked {
		t.Fatalf("successful refill attempt retained stale blocker: %+v", status.RefillOccupancy[0])
	}
}

func TestSchedulerStatusPersistsLatestWorkerConfigDivergencePerWorker(t *testing.T) {
	layout := instance.NewLayout(t.TempDir())
	now := time.Date(2026, 9, 12, 12, 0, 0, 0, time.UTC)
	clock := now
	log, _, err := journal.OpenInstanceLog(layout.SchedulerDir(), journal.WithClock(func() time.Time { return clock }))
	if err != nil {
		t.Fatal(err)
	}
	appendReport := func(worker, state, message string) {
		t.Helper()
		if err := log.Append(journal.Event{Type: journal.EventWorkerConfigDivergence, Runner: map[string]any{
			"worker": worker, "state": state, "workerDigest": "sha256:worker", "daemonDigest": "sha256:daemon",
			"reason": "network down", "message": message,
		}}); err != nil {
			t.Fatal(err)
		}
	}
	appendReport("worker-a", "not-checked", "not checked")
	clock = clock.Add(time.Minute)
	appendReport("worker-b", "not-active", "not active")
	clock = clock.Add(time.Minute)
	appendReport("worker-a", "in-sync", "recovered")
	if err := log.Close(); err != nil {
		t.Fatal(err)
	}
	service, err := NewLocal(LocalSources{Layout: layout, Definitions: testDefinitions()}, func() bool { return true })
	if err != nil {
		t.Fatal(err)
	}
	status, err := service.SchedulerStatus(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(status.WorkerConfigDivergence) != 2 {
		t.Fatalf("WorkerConfigDivergence = %+v", status.WorkerConfigDivergence)
	}
	if got := status.WorkerConfigDivergence[0]; got.Worker != "worker-a" || got.State != "in-sync" || got.Message != "recovered" || !got.At.Equal(now.Add(2*time.Minute)) {
		t.Fatalf("worker-a latest = %+v", got)
	}
	if got := status.WorkerConfigDivergence[1]; got.Worker != "worker-b" || got.State != "not-active" || got.Message != "not active" {
		t.Fatalf("worker-b latest = %+v", got)
	}
}

func TestSchedulerStatusClearsReportingSentinelAfterWorkerReportAcrossCompaction(t *testing.T) {
	layout := instance.NewLayout(t.TempDir())
	clock := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	log, _, err := journal.OpenInstanceLog(layout.SchedulerDir(), journal.WithClock(func() time.Time { return clock }))
	if err != nil {
		t.Fatal(err)
	}
	appendReport := func(worker, state, message string) {
		t.Helper()
		if err := log.Append(journal.Event{Type: journal.EventWorkerConfigDivergence, Runner: map[string]any{
			"worker": worker, "state": state, "workerDigest": "sha256:same", "daemonDigest": "sha256:same",
			"reason": "awaiting authenticated per-worker report", "message": message,
		}}); err != nil {
			t.Fatal(err)
		}
	}
	appendReport(journal.WorkerConfigDivergenceReportingCapability, "not-checked", "awaiting")
	service, err := NewLocal(LocalSources{Layout: layout, Definitions: testDefinitions()}, func() bool { return true })
	if err != nil {
		t.Fatal(err)
	}
	status, err := service.SchedulerStatus(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(status.WorkerConfigDivergence) != 1 || status.WorkerConfigDivergence[0].Worker != journal.WorkerConfigDivergenceReportingCapability {
		t.Fatalf("initial status = %+v, want reporting sentinel", status.WorkerConfigDivergence)
	}

	clock = clock.Add(time.Minute)
	appendReport("worker:node-a", "in-sync", "reported")
	assertResolved := func(label string, service *Local) {
		t.Helper()
		status, err := service.SchedulerStatus(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		if len(status.WorkerConfigDivergence) != 1 || status.WorkerConfigDivergence[0].Worker != "worker:node-a" ||
			status.WorkerConfigDivergence[0].Message != "reported" {
			t.Fatalf("%s status retained reporting sentinel: %+v", label, status.WorkerConfigDivergence)
		}
	}
	assertResolved("incremental fold", service)
	if err := log.Close(); err != nil {
		t.Fatal(err)
	}

	keepAfter := clock.Add(time.Hour)
	if _, err := journal.CompactInstanceEvents(layout.SchedulerDir(), keepAfter, keepAfter, false); err != nil {
		t.Fatal(err)
	}
	service, err = NewLocal(LocalSources{Layout: layout, Definitions: testDefinitions()}, func() bool { return true })
	if err != nil {
		t.Fatal(err)
	}
	assertResolved("compacted replay", service)
}

func TestSchedulerStatusProjectsLatestDaemonRestartAndRecoveredRuns(t *testing.T) {
	layout := instance.NewLayout(t.TempDir())
	machine := fixtureMachine(t)
	startedAt := time.Date(2026, 8, 17, 20, 0, 0, 0, time.UTC)
	eventTime := startedAt.Add(-time.Hour)
	log, _, err := journal.OpenInstanceLog(layout.SchedulerDir(), journal.WithClock(func() time.Time {
		return eventTime
	}))
	if err != nil {
		t.Fatal(err)
	}
	if err := log.Append(journal.Event{Type: journal.EventDaemonStarted}); err != nil {
		t.Fatal(err)
	}
	eventTime = startedAt.Add(-time.Second)
	if err := log.Append(journal.Event{
		Type:   journal.EventDaemonDirtyRestart,
		Reason: "process exited unexpectedly",
	}); err != nil {
		t.Fatal(err)
	}
	eventTime = startedAt
	if err := log.Append(journal.Event{
		Type: journal.EventDaemonStarted,
		Runner: map[string]any{
			"pid":          42,
			"version":      "v1.2.3",
			"instanceRoot": "/srv/goobers",
		},
	}); err != nil {
		t.Fatal(err)
	}
	eventTime = startedAt.Add(time.Second)
	if err := log.Append(journal.Event{
		Type:  journal.EventRunnerAnnotation,
		RunID: "run-resumed",
		Runner: map[string]any{
			"kind":   journal.RunnerAnnotationRunRecovery,
			"action": journal.RecoveryActionResumed,
		},
	}); err != nil {
		t.Fatal(err)
	}
	if err := log.Append(journal.Event{
		Type:  journal.EventRunnerAnnotation,
		RunID: "run-new",
		Runner: map[string]any{
			"kind":   journal.RunnerAnnotationTriggerRecovery,
			"action": journal.RecoveryActionNewClaim,
		},
	}); err != nil {
		t.Fatal(err)
	}
	if err := log.Close(); err != nil {
		t.Fatal(err)
	}
	old, oldClock := createFixtureRun(
		t, layout, machine, "run-failed", "implementation", "goobers",
		startedAt.Add(-time.Minute), journal.Trigger{Kind: journal.TriggerItem, Ref: "3090"}, false,
	)
	oldClock.now = startedAt.Add(2 * time.Second)
	if err := old.Append(journal.Event{
		Type: journal.EventRunnerAnnotation,
		Runner: map[string]any{
			"kind":   journal.RunnerAnnotationRunRecovery,
			"reason": "daemon_restart",
			"action": journal.RecoveryActionRetried,
		},
	}); err != nil {
		t.Fatal(err)
	}
	if err := old.Append(journal.Event{
		Type:    journal.EventStageFinished,
		Stage:   "implement",
		Attempt: 1,
		Status:  string(apiv1.ResultFailure),
		Error:   &journal.ErrorDetail{Code: "interrupted"},
		Runner:  map[string]any{"interruptedAttempt": true},
	}); err != nil {
		t.Fatal(err)
	}
	if err := old.Append(journal.Event{Type: journal.EventRunFinished, Status: string(journal.PhaseFailed)}); err != nil {
		t.Fatal(err)
	}
	if err := old.Close(); err != nil {
		t.Fatal(err)
	}
	replacement, _ := createFixtureRun(
		t, layout, machine, "run-replacement", "implementation", "goobers",
		startedAt.Add(3*time.Second), journal.Trigger{Kind: journal.TriggerItem, Ref: "3090"}, false,
	)
	if err := replacement.Close(); err != nil {
		t.Fatal(err)
	}
	genuine, genuineClock := createFixtureRun(
		t, layout, machine, "run-genuine-failure", "implementation", "goobers",
		startedAt.Add(-time.Minute), journal.Trigger{Kind: journal.TriggerItem, Ref: "3091"}, false,
	)
	genuineClock.now = startedAt.Add(2 * time.Second)
	for _, event := range []journal.Event{
		{
			Type: journal.EventRunnerAnnotation,
			Runner: map[string]any{
				"kind": journal.RunnerAnnotationRunRecovery, "reason": "daemon_restart",
				"action": journal.RecoveryActionRetried,
			},
		},
		{
			Type: journal.EventStageFinished, Stage: "implement", Attempt: 1,
			Status: string(apiv1.ResultFailure), Error: &journal.ErrorDetail{Code: "interrupted"},
			Runner: map[string]any{"interruptedAttempt": true},
		},
		{Type: journal.EventStageStarted, Stage: "implement", Attempt: 2, AttemptClass: journal.AttemptInfra},
		{
			Type: journal.EventStageFinished, Stage: "implement", Attempt: 2, AttemptClass: journal.AttemptInfra,
			Status: string(apiv1.ResultFailure),
			Error:  &journal.ErrorDetail{Code: "external_telemetry_schema_mismatch"},
		},
		{Type: journal.EventRunFinished, Status: string(journal.PhaseFailed)},
	} {
		if err := genuine.Append(event); err != nil {
			t.Fatal(err)
		}
	}

	if err := genuine.Close(); err != nil {
		t.Fatal(err)
	}
	genuineReplacement, _ := createFixtureRun(
		t, layout, machine, "run-genuine-replacement", "implementation", "goobers",
		startedAt.Add(3*time.Second), journal.Trigger{Kind: journal.TriggerItem, Ref: "3091"}, false,
	)
	if err := genuineReplacement.Close(); err != nil {
		t.Fatal(err)
	}
	service, err := NewLocal(LocalSources{
		Layout:      layout,
		Definitions: testDefinitions(),
	}, func() bool { return true })
	if err != nil {
		t.Fatal(err)
	}

	status, err := service.SchedulerStatus(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	got := status.DaemonRestart
	if got == nil ||
		!got.At.Equal(startedAt) ||
		got.Reason != "process exited unexpectedly" ||
		got.PID != 42 ||
		got.Version != "v1.2.3" ||
		got.Root != "/srv/goobers" {
		t.Fatalf("DaemonRestart = %+v", got)
	}
	if len(got.RunIDs) != 1 || got.RunIDs[0] != "run-resumed" {
		t.Fatalf("recovered run IDs = %v, want [run-resumed]", got.RunIDs)
	}
	if len(got.Replacements) != 1 ||
		got.Replacements[0].ItemID != "3090" ||
		got.Replacements[0].FailedRunID != "run-failed" ||
		got.Replacements[0].ReplacementRunID != "run-replacement" {
		t.Fatalf("replacements = %+v", got.Replacements)
	}
}

func TestListStatusRunsSkipsMalformedHistoricalRuns(t *testing.T) {
	service, layout, machine := fixtureService(t)
	startedAt := time.Date(2026, 7, 17, 8, 0, 0, 0, time.UTC)
	healthy, _ := createFixtureRun(
		t,
		layout,
		machine,
		"healthy-run",
		"implementation",
		"goobers",
		startedAt,
		journal.Trigger{Kind: journal.TriggerManual},
		false,
	)
	if err := healthy.Close(); err != nil {
		t.Fatal(err)
	}
	malformed, _ := createFixtureRun(
		t,
		layout,
		machine,
		"malformed-run",
		"implementation",
		"goobers",
		startedAt.Add(-time.Minute),
		journal.Trigger{Kind: journal.TriggerManual},
		false,
	)
	if err := malformed.Append(journal.Event{Type: journal.EventRunFinished, Status: "unknown"}); err != nil {
		t.Fatal(err)
	}
	if err := malformed.Close(); err != nil {
		t.Fatal(err)
	}

	runs, err := service.ListStatusRuns(context.Background(), StatusRunOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if len(runs) != 1 || runs[0].ID != "healthy-run" {
		t.Fatalf("ListStatusRuns = %+v, want only healthy-run", runs)
	}
}

// seedStatusReadModelRun writes one run row directly into the read model,
// bypassing the journal entirely — ListStatusRuns' read-model path (#4249)
// must never need to open one to answer it.
func seedStatusReadModelRun(t *testing.T, store *readmodel.Store, runID string, startedAt time.Time) {
	t.Helper()
	finishedAt := startedAt.Add(time.Minute)
	if err := store.UpsertRun(context.Background(), readmodel.Projection{
		Run: readmodel.RunRow{
			RunID: runID, Gaggle: "goobers", Workflow: "implementation",
			WorkflowVersion: 1, WorkflowDigest: "sha256:wf",
			Phase: journal.PhaseCompleted, Terminal: true,
			StartedAt: startedAt, FinishedAt: &finishedAt,
			LastActivity: finishedAt, LastSeq: 1,
			OutcomeVerdict: "pass",
		},
	}); err != nil {
		t.Fatalf("seed read-model run %s: %v", runID, err)
	}
}

// TestListStatusRunsUsesReadModelWithZeroJournalOpens is #4249's fix: the
// status run table used to os.ReadDir every runs root and journal.OpenRead
// every entry it found (runSummariesForStage) — a cost proportional to total
// run history, not to what a caller actually asked for, since --limit was
// applied only after that full walk completed. With the projection enabled,
// ListStatusRuns must answer from it instead, opening zero journals
// regardless of how many runs exist — not "O(limit)", literally zero, since
// the projection's own contract (§14.2) is that a list page needs none.
func TestListStatusRunsUsesReadModelWithZeroJournalOpens(t *testing.T) {
	layout := instance.NewLayout(t.TempDir())
	store, err := readmodel.Open(filepath.Join(t.TempDir(), readmodel.FileName))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })

	const runCount = 25 // stands in for the reported 11,040; the walk's cost scales with this either way
	base := time.Date(2026, 8, 17, 8, 0, 0, 0, time.UTC)
	for i := range runCount {
		seedStatusReadModelRun(t, store, fmt.Sprintf("read-model-run-%03d", i), base.Add(time.Duration(i)*time.Minute))
	}

	service, err := NewLocal(LocalSources{
		Layout:      layout,
		Definitions: testDefinitions(),
		ReadModel:   store,
	}, func() bool { return true })
	if err != nil {
		t.Fatal(err)
	}

	readprobe.Enable()
	t.Cleanup(readprobe.Disable)
	before := readprobe.Take()
	runs, err := service.ListStatusRuns(context.Background(), StatusRunOptions{})
	if err != nil {
		t.Fatal(err)
	}
	work := readprobe.Take().Sub(before)
	readprobe.Disable()

	if len(runs) != runCount {
		t.Fatalf("ListStatusRuns returned %d runs, want %d", len(runs), runCount)
	}
	if work.JournalOpens != 0 {
		t.Fatalf("ListStatusRuns opened %d journals against the read-model path, want 0", work.JournalOpens)
	}
}

type recordingStatusListReader struct {
	readmodel.Reader
	requests []readmodel.ListOptions
}

func (r *recordingStatusListReader) ListRuns(ctx context.Context, options readmodel.ListOptions) (readmodel.ListPage, error) {
	r.requests = append(r.requests, options)
	return r.Reader.ListRuns(ctx, options)
}

func TestListStatusRunsPushesLimitAndScopeIntoReadModelQuery(t *testing.T) {
	layout := instance.NewLayout(t.TempDir())
	store, err := readmodel.Open(filepath.Join(t.TempDir(), readmodel.FileName))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	base := time.Date(2026, 9, 12, 8, 0, 0, 0, time.UTC)
	for i := range 1000 {
		seedStatusReadModelRun(t, store, fmt.Sprintf("bounded-%04d", i), base.Add(time.Duration(i)*time.Minute))
	}
	recorder := &recordingStatusListReader{Reader: store}
	service, err := NewLocal(LocalSources{Layout: layout, Definitions: testDefinitions(), ReadModel: recorder}, func() bool { return true })
	if err != nil {
		t.Fatal(err)
	}
	runs, err := service.ListStatusRuns(context.Background(), StatusRunOptions{
		Gaggle: "goobers", Phases: []journal.RunPhase{journal.PhaseCompleted}, Limit: 20,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(runs) != 20 {
		t.Fatalf("ListStatusRuns returned %d runs, want 20", len(runs))
	}
	if len(recorder.requests) != 1 {
		t.Fatalf("read-model requests = %d, want one bounded query", len(recorder.requests))
	}
	request := recorder.requests[0]
	if request.Limit != 20 || request.Gaggle != "goobers" || request.Phase != journal.PhaseCompleted {
		t.Fatalf("read-model request = %+v, want limit/scope pushed into query", request)
	}
}

func TestStatusFleetFactsAreIndependentOfDisplayLimit(t *testing.T) {
	layout := instance.NewLayout(t.TempDir())
	store, err := readmodel.Open(filepath.Join(t.TempDir(), readmodel.FileName))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	base := time.Date(2026, 9, 12, 8, 0, 0, 0, time.UTC)
	for i := range 70 {
		startedAt := base.Add(time.Duration(i) * time.Minute)
		row := readmodel.RunRow{
			RunID: fmt.Sprintf("fleet-%03d", i), Gaggle: "goobers", Workflow: "implementation",
			Phase: journal.PhaseRunning, StartedAt: startedAt, LastActivity: startedAt, LastSeq: 1,
		}
		if i < 57 {
			finishedAt := startedAt.Add(time.Minute)
			row.Phase, row.Terminal, row.FinishedAt, row.LastActivity = journal.PhaseCompleted, true, &finishedAt, finishedAt
		}
		if i >= 57 {
			finishedAt := startedAt.Add(time.Minute)
			row.Phase, row.Terminal, row.FinishedAt, row.LastActivity = journal.PhaseFailed, true, &finishedAt, finishedAt
			row.Operator.LatestError = &journal.ErrorDetail{Code: telemetry.ErrCodeInfraWorkspace, Message: "workspace unavailable"}
		}
		if err := store.UpsertRun(context.Background(), readmodel.Projection{Run: row}); err != nil {
			t.Fatal(err)
		}
	}
	// Active rows are newer than the terminal history and must be counted
	// without consuming the terminal sample.
	for i := range 3 {
		startedAt := base.Add(time.Duration(100+i) * time.Minute)
		if err := store.UpsertRun(context.Background(), readmodel.Projection{Run: readmodel.RunRow{
			RunID: fmt.Sprintf("active-%d", i), Gaggle: "goobers", Workflow: "implementation",
			Phase: journal.PhaseRunning, StartedAt: startedAt, LastActivity: startedAt, LastSeq: 1,
		}}); err != nil {
			t.Fatal(err)
		}
	}
	definitions := testDefinitions()
	definitions.Workflows = []apiv1.Workflow{{
		ObjectMeta: metav1.ObjectMeta{Name: "implementation"},
		Spec: apiv1.WorkflowSpec{
			Gaggle: "goobers", Start: "review",
			Gates: []apiv1.Gate{{
				Name: "review", Evaluator: apiv1.EvaluatorAutomated,
				Automated: &apiv1.AutomatedGate{Check: "status-equals"},
				Branches:  map[string]string{"pass": workflow.TerminalComplete, "fail": workflow.TargetEscalate},
			}},
		},
	}}
	service, err := NewLocal(LocalSources{Layout: layout, Definitions: definitions, ReadModel: store}, func() bool { return true })
	if err != nil {
		t.Fatal(err)
	}
	facts, err := service.StatusFleetFacts(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(facts) != 1 {
		t.Fatalf("fleet facts = %+v, want one workflow", facts)
	}
	if facts[0].ActiveRuns != 3 {
		t.Fatalf("active runs = %d, want 3", facts[0].ActiveRuns)
	}
	// Thirteen leading infra failures plus the completed breaker are retained:
	// more than the display limit or success-rate window, but exactly what the
	// fleet alarm needs to report the full current streak.
	if len(facts[0].TerminalRuns) != 14 || facts[0].TerminalRuns[0].Phase != journal.PhaseFailed ||
		facts[0].TerminalRuns[12].Phase != journal.PhaseFailed || facts[0].TerminalRuns[13].Phase != journal.PhaseCompleted {
		t.Fatalf("terminal fleet sample = %+v, want 13 failures and their breaker", facts[0].TerminalRuns)
	}
}

func BenchmarkListStatusRunsLimitOn10KProjection(b *testing.B) {
	layout := instance.NewLayout(b.TempDir())
	store, err := readmodel.Open(filepath.Join(b.TempDir(), readmodel.FileName))
	if err != nil {
		b.Fatal(err)
	}
	b.Cleanup(func() { _ = store.Close() })
	base := time.Date(2026, 9, 12, 8, 0, 0, 0, time.UTC)
	for i := range 10_000 {
		startedAt := base.Add(time.Duration(i) * time.Minute)
		finishedAt := startedAt.Add(time.Minute)
		if err := store.UpsertRun(context.Background(), readmodel.Projection{Run: readmodel.RunRow{
			RunID: fmt.Sprintf("benchmark-%05d", i), Gaggle: "goobers", Workflow: "implementation",
			Phase: journal.PhaseCompleted, Terminal: true, StartedAt: startedAt,
			FinishedAt: &finishedAt, LastActivity: finishedAt, LastSeq: 1,
		}}); err != nil {
			b.Fatal(err)
		}
	}
	service, err := NewLocal(LocalSources{Layout: layout, Definitions: testDefinitions(), ReadModel: store}, func() bool { return true })
	if err != nil {
		b.Fatal(err)
	}
	for _, limit := range []int{1, 200} {
		b.Run(fmt.Sprintf("limit-%d", limit), func(b *testing.B) {
			for range b.N {
				runs, err := service.ListStatusRuns(context.Background(), StatusRunOptions{Limit: limit})
				if err != nil {
					b.Fatal(err)
				}
				if len(runs) != limit {
					b.Fatalf("returned %d runs, want %d", len(runs), limit)
				}
			}
		})
	}
}

// TestListStatusRunsFallsBackToJournalWalkWithoutReadModel pins the OTHER
// half of #4249's fix: an instance with no projection attached must keep
// today's directory-walk behavior byte-for-byte, not silently return
// nothing. (TestListStatusRunsSkipsMalformedHistoricalRuns already exercises
// this same fallback path's content; this test exists to make the
// zero-journal-opens claim above meaningful by proving the counter actually
// moves on the path being replaced.)
func TestListStatusRunsFallsBackToJournalWalkWithoutReadModel(t *testing.T) {
	service, layout, machine := fixtureService(t)
	startedAt := time.Date(2026, 7, 17, 8, 0, 0, 0, time.UTC)
	for i := range 3 {
		run, _ := createFixtureRun(
			t, layout, machine, fmt.Sprintf("walk-run-%d", i), "implementation", "goobers",
			startedAt.Add(time.Duration(i)*time.Minute), journal.Trigger{Kind: journal.TriggerManual}, false,
		)
		if err := run.Close(); err != nil {
			t.Fatal(err)
		}
	}

	readprobe.Enable()
	t.Cleanup(readprobe.Disable)
	before := readprobe.Take()
	runs, err := service.ListStatusRuns(context.Background(), StatusRunOptions{})
	if err != nil {
		t.Fatal(err)
	}
	work := readprobe.Take().Sub(before)
	readprobe.Disable()

	if len(runs) != 3 {
		t.Fatalf("ListStatusRuns returned %d runs, want 3", len(runs))
	}
	if work.JournalOpens != 3 {
		t.Fatalf("ListStatusRuns opened %d journals against the fallback walk, want 3 (one per run)", work.JournalOpens)
	}
}

func TestListStatusRunsTreatsExecutedTerminalGateAsTerminal(t *testing.T) {
	service, layout, machine := fixtureService(t)
	startedAt := time.Date(2026, 7, 17, 8, 0, 0, 0, time.UTC)
	run, clock := createFixtureRun(
		t,
		layout,
		machine,
		"terminal-gate-run",
		"implementation",
		"goobers",
		startedAt,
		journal.Trigger{Kind: journal.TriggerManual},
		false,
	)
	clock.now = startedAt.Add(time.Minute)
	if err := run.Append(journal.Event{Type: journal.EventGateStarted, Gate: "merge-gate"}); err != nil {
		t.Fatal(err)
	}
	clock.now = startedAt.Add(2 * time.Minute)
	if err := run.Append(journal.Event{
		Type: journal.EventGateEvaluated, Gate: "merge-gate", Verdict: "fail", Target: journal.TargetAbort,
	}); err != nil {
		t.Fatal(err)
	}
	clock.now = startedAt.Add(3 * time.Minute)
	if err := run.Append(journal.Event{Type: journal.EventRefTouched}); err != nil {
		t.Fatal(err)
	}
	if err := run.Close(); err != nil {
		t.Fatal(err)
	}

	runs, err := service.ListStatusRuns(context.Background(), StatusRunOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if len(runs) != 1 {
		t.Fatalf("ListStatusRuns returned %d runs, want 1", len(runs))
	}
	got := runs[0]
	if got.Phase != journal.PhaseAborted || !got.Terminal || got.FinishedAt == nil {
		t.Fatalf("summary = phase %q terminal %v finished %v, want aborted terminal",
			got.Phase, got.Terminal, got.FinishedAt)
	}
	wantFinished := startedAt.Add(2 * time.Minute)
	if !got.FinishedAt.Equal(wantFinished) {
		t.Fatalf("finished_at = %v, want gate time %v", got.FinishedAt, wantFinished)
	}
}

func TestSchedulerStatusRetentionDefaultsAndOptOut(t *testing.T) {
	layout := instance.NewLayout(t.TempDir())
	cfgDefault := &instance.Config{}
	service, err := NewLocal(LocalSources{
		Layout:      layout,
		Config:      cfgDefault,
		Definitions: testDefinitions(),
	}, func() bool { return true })
	if err != nil {
		t.Fatal(err)
	}
	status, err := service.SchedulerStatus(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if status.Retention == nil || status.Retention.Window != instance.DefaultProjectionFullFidelityDays {
		t.Fatalf("default retention status = %+v, want window %d", status.Retention, instance.DefaultProjectionFullFidelityDays)
	}

	root := t.TempDir()
	path := filepath.Join(root, instance.ConfigFileName)
	if err := os.WriteFile(path, []byte(`
apiVersion: goobers.dev/v1alpha1
kind: Instance
repos:
  - provider: github
    owner: acme
    name: web
    token:
      env: GITHUB_TOKEN
retention:
  projectionFullFidelityDays: 0
`), 0o644); err != nil {
		t.Fatal(err)
	}
	cfgOptOut, err := instance.LoadConfig(path)
	if err != nil {
		t.Fatal(err)
	}
	optOutService, err := NewLocal(LocalSources{
		Layout:      layout,
		Config:      cfgOptOut,
		Definitions: testDefinitions(),
	}, func() bool { return true })
	if err != nil {
		t.Fatal(err)
	}
	status, err = optOutService.SchedulerStatus(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if status.Retention == nil || status.Retention.Window != 0 {
		t.Fatalf("opt-out retention status = %+v, want window 0", status.Retention)
	}
}

func TestSchedulerStatusProjectsRetentionLoopDiagnostics(t *testing.T) {
	layout := instance.NewLayout(t.TempDir())
	lastPassAt := time.Date(2026, 8, 24, 12, 0, 0, 0, time.UTC)
	service, err := NewLocal(LocalSources{
		Layout:      layout,
		Config:      &instance.Config{},
		Definitions: testDefinitions(),
		RetentionStats: func() readmodel.RetentionStats {
			return readmodel.RetentionStats{
				Passes:     7,
				AgedOut:    3,
				LastPassAt: lastPassAt,
			}
		},
		InstanceLogStats: func() journal.InstanceLogStats {
			return journal.InstanceLogStats{AppendsDropped: 5}
		},
	}, func() bool { return true })
	if err != nil {
		t.Fatal(err)
	}
	status, err := service.SchedulerStatus(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if status.Retention == nil ||
		status.Retention.Passes != 7 ||
		status.Retention.AgedOut != 3 ||
		status.Retention.LastPassAt == nil ||
		!status.Retention.LastPassAt.Equal(lastPassAt) {
		t.Fatalf("retention diagnostics = %+v, want passes/agedOut/lastPassAt projected", status.Retention)
	}
	if status.JournalHealth == nil || status.JournalHealth.AppendsDropped != 5 {
		t.Fatalf("journal health = %+v, want 5 process-lifetime drops", status.JournalHealth)
	}
}

func writeInitCompleted(t *testing.T, layout instance.Layout, at time.Time) {
	t.Helper()
	instanceLog, _, err := journal.OpenInstanceLog(
		layout.SchedulerDir(),
		journal.WithClock(func() time.Time { return at }),
	)
	if err != nil {
		t.Fatal(err)
	}
	if err := instanceLog.Append(journal.Event{Type: journal.EventInitCompleted}); err != nil {
		t.Fatal(err)
	}
	if err := instanceLog.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestTimeToFirstPRUsesInitCompletionAndOpenedRef(t *testing.T) {
	service, layout, machine := fixtureService(t)
	initCompletedAt := time.Date(2026, 7, 17, 8, 0, 0, 0, time.UTC)
	writeInitCompleted(t, layout, initCompletedAt)
	first, firstClock := createFixtureRun(
		t, layout, machine, "first-run", "implementation", "goobers",
		initCompletedAt.Add(3*time.Minute), journal.Trigger{Kind: journal.TriggerManual}, false,
	)
	firstClock.now = initCompletedAt.Add(4 * time.Minute)
	if err := first.Append(journal.Event{
		Type:        journal.EventRefTouched,
		ExternalRef: &journal.ExternalRef{Provider: "github", Kind: "issue", ID: "42"},
		Runner:      map[string]any{"operation": "claim"},
	}); err != nil {
		t.Fatal(err)
	}
	if err := first.Close(); err != nil {
		t.Fatal(err)
	}

	second, secondClock := createFixtureRun(
		t, layout, machine, "second-run", "implementation", "goobers",
		initCompletedAt.Add(5*time.Minute), journal.Trigger{Kind: journal.TriggerManual}, false,
	)
	secondClock.now = initCompletedAt.Add(8 * time.Minute)
	if err := second.Append(journal.Event{
		Type:        journal.EventRefTouched,
		ExternalRef: &journal.ExternalRef{Provider: "github", Kind: "pr", ID: "7"},
		Runner:      map[string]any{"operation": "update"},
	}); err != nil {
		t.Fatal(err)
	}
	secondClock.now = initCompletedAt.Add(12 * time.Minute)
	if err := second.Append(journal.Event{
		Type:        journal.EventRefTouched,
		ExternalRef: &journal.ExternalRef{Provider: "github", Kind: "pr", ID: "8"},
		Runner:      map[string]any{"operation": "open"},
	}); err != nil {
		t.Fatal(err)
	}
	if err := second.Close(); err != nil {
		t.Fatal(err)
	}

	metric, err := service.TimeToFirstPR(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if metric.InitCompletedAt == nil || !metric.InitCompletedAt.Equal(initCompletedAt) {
		t.Fatalf("InitCompletedAt = %v, want %v", metric.InitCompletedAt, initCompletedAt)
	}
	wantOpenAt := initCompletedAt.Add(12 * time.Minute)
	if metric.FirstPROpenAt == nil || !metric.FirstPROpenAt.Equal(wantOpenAt) {
		t.Fatalf("FirstPROpenAt = %v, want %v", metric.FirstPROpenAt, wantOpenAt)
	}
	if metric.Milliseconds == nil || *metric.Milliseconds != (12*time.Minute).Milliseconds() {
		t.Fatalf("Milliseconds = %v, want %d", metric.Milliseconds, (12 * time.Minute).Milliseconds())
	}
}

func TestTimeToFirstPRIgnoresPersistedPROpenBeforeLegacyInitCompletion(t *testing.T) {
	_, layout, machine := fixtureService(t)
	initCompletedAt := time.Date(2026, 7, 17, 8, 0, 0, 0, time.UTC)
	legacy, legacyClock := createFixtureRun(
		t, layout, machine, "legacy-run", "implementation", "goobers",
		initCompletedAt.Add(-time.Hour), journal.Trigger{Kind: journal.TriggerManual}, false,
	)
	legacyClock.now = initCompletedAt.Add(-30 * time.Minute)
	if err := legacy.Append(journal.Event{
		Type:        journal.EventRefTouched,
		ExternalRef: &journal.ExternalRef{Provider: "github", Kind: "pr", ID: "7"},
		Runner:      map[string]any{"operation": "open"},
	}); err != nil {
		t.Fatal(err)
	}
	legacyDir := legacy.Dir()
	if err := legacy.Close(); err != nil {
		t.Fatal(err)
	}

	db, err := rollup.Open(layout.TelemetryDB())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	if err := db.IngestRun(context.Background(), legacyDir); err != nil {
		t.Fatalf("IngestRun: %v", err)
	}
	writeInitCompleted(t, layout, initCompletedAt)
	service, err := NewLocal(LocalSources{
		Layout:      layout,
		Definitions: testDefinitions(),
		Telemetry:   db,
	}, func() bool { return true })
	if err != nil {
		t.Fatal(err)
	}

	metric, err := service.TimeToFirstPR(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if metric.InitCompletedAt == nil || !metric.InitCompletedAt.Equal(initCompletedAt) ||
		metric.FirstPROpenAt != nil || metric.Milliseconds != nil {
		t.Fatalf("TimeToFirstPR after legacy no-op init = %#v", metric)
	}

	current, currentClock := createFixtureRun(
		t, layout, machine, "current-run", "implementation", "goobers",
		initCompletedAt.Add(time.Minute), journal.Trigger{Kind: journal.TriggerManual}, false,
	)
	currentClock.now = initCompletedAt.Add(5 * time.Minute)
	if err := current.Append(journal.Event{
		Type:        journal.EventRefTouched,
		ExternalRef: &journal.ExternalRef{Provider: "github", Kind: "pr", ID: "8"},
		Runner:      map[string]any{"operation": "open"},
	}); err != nil {
		t.Fatal(err)
	}
	if err := current.Close(); err != nil {
		t.Fatal(err)
	}

	metric, err = service.TimeToFirstPR(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if metric.FirstPROpenAt == nil || !metric.FirstPROpenAt.Equal(currentClock.now) ||
		metric.Milliseconds == nil || *metric.Milliseconds != (5*time.Minute).Milliseconds() {
		t.Fatalf("TimeToFirstPR after post-init PR = %#v", metric)
	}
}

// TestTimeToFirstPRTrustsPersistedMilestoneWithoutScanningJournals is #4249's
// second fix: once the persisted rollup already names a firstPROpenAt after
// init completed, TimeToFirstPR must answer from it directly rather than
// re-deriving the same milestone from a full run-journal walk on every call.
// Proven here the same way the fail-closed tests prove the OLD behavior: an
// unreadable run journal is present, and if the scan ran it would surface
// that error — it must not, once the milestone is already settled.
func TestTimeToFirstPRTrustsPersistedMilestoneWithoutScanningJournals(t *testing.T) {
	_, layout, machine := fixtureService(t)
	initCompletedAt := time.Date(2026, 7, 17, 8, 0, 0, 0, time.UTC)
	settled, settledClock := createFixtureRun(
		t, layout, machine, "settled-run", "implementation", "goobers",
		initCompletedAt.Add(time.Minute), journal.Trigger{Kind: journal.TriggerManual}, false,
	)
	settledClock.now = initCompletedAt.Add(12 * time.Minute)
	if err := settled.Append(journal.Event{
		Type:        journal.EventRefTouched,
		ExternalRef: &journal.ExternalRef{Provider: "github", Kind: "pr", ID: "9"},
		Runner:      map[string]any{"operation": "open"},
	}); err != nil {
		t.Fatal(err)
	}
	settledDir := settled.Dir()
	if err := settled.Close(); err != nil {
		t.Fatal(err)
	}

	db, err := rollup.Open(layout.TelemetryDB())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	writeInitCompleted(t, layout, initCompletedAt)
	// IngestSchedulerLog replays EventInitCompleted from the instance journal
	// into the milestone row FIRST: IngestRun's own PR-open candidate is only
	// retained against an ALREADY-recorded init time (ingest.go's merge
	// gates every candidate on initCompletedAt being non-zero), so ingesting
	// the run before the scheduler log would silently drop it.
	if err := db.IngestSchedulerLog(context.Background(), layout.SchedulerDir()); err != nil {
		t.Fatalf("IngestSchedulerLog: %v", err)
	}
	if err := db.IngestRun(context.Background(), settledDir); err != nil {
		t.Fatalf("IngestRun: %v", err)
	}

	// An unrelated run whose journal cannot be parsed. If TimeToFirstPR still
	// scanned every run after trusting the persisted milestone, this would
	// surface as an error — the same shape TestTimeToFirstPRFailsClosedOnUnreadableJournal
	// asserts for the scanning path.
	unreadable, _ := createFixtureRun(
		t, layout, machine, "unreadable-run", "implementation", "goobers",
		initCompletedAt.Add(-time.Hour), journal.Trigger{Kind: journal.TriggerManual}, false,
	)
	if err := unreadable.Close(); err != nil {
		t.Fatal(err)
	}
	eventsPath := filepath.Join(layout.RunsDir(), "unreadable-run", "events.jsonl")
	if err := os.WriteFile(eventsPath, []byte("{]\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	service, err := NewLocal(LocalSources{
		Layout:      layout,
		Definitions: testDefinitions(),
		Telemetry:   db,
	}, func() bool { return true })
	if err != nil {
		t.Fatal(err)
	}

	metric, err := service.TimeToFirstPR(context.Background())
	if err != nil {
		t.Fatalf("TimeToFirstPR = %v, want the persisted milestone without touching unreadable-run's journal", err)
	}
	wantOpenAt := initCompletedAt.Add(12 * time.Minute)
	if metric.FirstPROpenAt == nil || !metric.FirstPROpenAt.Equal(wantOpenAt) {
		t.Fatalf("FirstPROpenAt = %v, want %v", metric.FirstPROpenAt, wantOpenAt)
	}
}

func TestTimeToFirstPRFailsClosedOnUnreadableJournal(t *testing.T) {
	service, layout, machine := fixtureService(t)
	startedAt := time.Date(2026, 7, 17, 8, 0, 0, 0, time.UTC)
	writeInitCompleted(t, layout, startedAt)
	healthy, clock := createFixtureRun(
		t, layout, machine, "healthy-run", "implementation", "goobers",
		startedAt, journal.Trigger{Kind: journal.TriggerManual}, false,
	)
	clock.now = startedAt.Add(12 * time.Minute)
	if err := healthy.Append(journal.Event{
		Type:        journal.EventRefTouched,
		ExternalRef: &journal.ExternalRef{Provider: "github", Kind: "pr", ID: "8"},
		Runner:      map[string]any{"operation": "open"},
	}); err != nil {
		t.Fatal(err)
	}
	if err := healthy.Close(); err != nil {
		t.Fatal(err)
	}

	unreadable, _ := createFixtureRun(
		t, layout, machine, "unreadable-run", "implementation", "goobers",
		startedAt.Add(-time.Hour), journal.Trigger{Kind: journal.TriggerManual}, false,
	)
	if err := unreadable.Close(); err != nil {
		t.Fatal(err)
	}
	eventsPath := filepath.Join(layout.RunsDir(), "unreadable-run", "events.jsonl")
	if err := os.WriteFile(eventsPath, []byte("{]\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	if metric, err := service.TimeToFirstPR(context.Background()); err == nil {
		t.Fatalf("TimeToFirstPR = %#v, nil; want unreadable journal error", metric)
	}
}

func TestTimeToFirstPRFailsClosedOnUnreadableInstanceJournal(t *testing.T) {
	service, layout, _ := fixtureService(t)
	if err := os.MkdirAll(layout.SchedulerDir(), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(layout.SchedulerDir(), "events.jsonl"), []byte("{]\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if metric, err := service.TimeToFirstPR(context.Background()); err == nil {
		t.Fatalf("TimeToFirstPR = %#v, nil; want unreadable instance journal error", metric)
	}
}

func TestTimeToFirstPRUsesMilestoneAfterJournalRetention(t *testing.T) {
	_, layout, machine := fixtureService(t)
	initCompletedAt := time.Date(2026, 7, 17, 8, 0, 0, 0, time.UTC)
	writeInitCompleted(t, layout, initCompletedAt)
	first, _ := createFixtureRun(
		t, layout, machine, "first-run", "implementation", "goobers",
		initCompletedAt.Add(2*time.Minute), journal.Trigger{Kind: journal.TriggerManual}, false,
	)
	firstDir := first.Dir()
	if err := first.Close(); err != nil {
		t.Fatal(err)
	}
	second, clock := createFixtureRun(
		t, layout, machine, "first-pr-run", "implementation", "goobers",
		initCompletedAt.Add(5*time.Minute), journal.Trigger{Kind: journal.TriggerManual}, false,
	)
	clock.now = initCompletedAt.Add(12 * time.Minute)
	if err := second.Append(journal.Event{
		Type:        journal.EventRefTouched,
		ExternalRef: &journal.ExternalRef{Provider: "github", Kind: "pr", ID: "8"},
		Runner:      map[string]any{"operation": "open"},
	}); err != nil {
		t.Fatal(err)
	}
	secondDir := second.Dir()
	if err := second.Close(); err != nil {
		t.Fatal(err)
	}

	db, err := rollup.Open(layout.TelemetryDB())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	if err := db.IngestSchedulerLog(context.Background(), layout.SchedulerDir()); err != nil {
		t.Fatalf("IngestSchedulerLog: %v", err)
	}
	for _, dir := range []string{firstDir, secondDir} {
		if err := db.IngestRun(context.Background(), dir); err != nil {
			t.Fatalf("IngestRun(%s): %v", dir, err)
		}
		if err := os.RemoveAll(dir); err != nil {
			t.Fatal(err)
		}
	}
	service, err := NewLocal(LocalSources{
		Layout:      layout,
		Definitions: testDefinitions(),
		Telemetry:   db,
	}, func() bool { return true })
	if err != nil {
		t.Fatal(err)
	}

	metric, err := service.TimeToFirstPR(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if metric.InitCompletedAt == nil || !metric.InitCompletedAt.Equal(initCompletedAt) ||
		metric.FirstPROpenAt == nil || !metric.FirstPROpenAt.Equal(clock.now) ||
		metric.Milliseconds == nil || *metric.Milliseconds != (12*time.Minute).Milliseconds() {
		t.Fatalf("TimeToFirstPR after retention = %#v", metric)
	}
}

func TestSchedulerStatusPropagatesReadAndContextFailures(t *testing.T) {
	layout := instance.NewLayout(t.TempDir())
	if err := os.MkdirAll(layout.SchedulerDir(), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(layout.SchedulerDir(), "events.jsonl"), []byte("{]\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	service, err := NewLocal(LocalSources{
		Layout:      layout,
		Definitions: testDefinitions(),
	}, func() bool { return true })
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.SchedulerStatus(context.Background()); err == nil {
		t.Fatal("SchedulerStatus succeeded with a malformed instance journal")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := service.SchedulerStatus(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("SchedulerStatus canceled error = %v, want context.Canceled", err)
	}
}

// TestSchedulerStatusFoldsIncrementallyWithoutDrift pins the incremental fold
// against the answer a service that read the whole journal would give: the
// bounded read is only safe if a long-lived service and a fresh one project the
// same scheduler state (#3050).
func TestSchedulerStatusFoldsIncrementallyWithoutDrift(t *testing.T) {
	layout := instance.NewLayout(t.TempDir())
	definitions := testDefinitions()
	definitions.Workflows = []apiv1.Workflow{{
		ObjectMeta: metav1.ObjectMeta{Name: "implementation"},
		Spec: apiv1.WorkflowSpec{
			Gaggle:    "goobers",
			Triggers:  []apiv1.Trigger{{Type: apiv1.TriggerManual}},
			Start:     "stage",
			Tasks:     []apiv1.Task{{Name: "stage", Type: apiv1.TaskDeterministic, Goal: "noop", Run: &apiv1.DeterministicRun{Command: []string{"true"}}}},
			Readiness: apiv1.ReadinessConditions{DesiredConcurrentRuns: 2, MaxConcurrentRuns: 4},
		},
	}}
	appendSchedulerEvents(t, layout,
		journal.Event{Type: journal.EventDaemonStarted},
		journal.Event{Type: journal.EventWorkflowRefused, Gaggle: "goobers", Workflow: "retired", Reason: "no runner"},
		journal.Event{
			Type:   journal.EventTickSkipped,
			Reason: localscheduler.ReasonProviderQuota + ": resumes at " + time.Date(2026, 8, 20, 4, 0, 0, 0, time.UTC).Format(time.RFC3339),
		},
	)
	service, err := NewLocal(LocalSources{Layout: layout, Definitions: definitions}, func() bool { return true })
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.SchedulerStatus(context.Background()); err != nil {
		t.Fatal(err)
	}

	appendSchedulerEvents(t, layout,
		journal.Event{Type: journal.EventConfigReloaded},
		journal.Event{Type: journal.EventWorkflowRefused, Gaggle: "goobers", Workflow: "implementation", Reason: "no runner matches"},
		journal.Event{Type: journal.EventDaemonDirtyRestart, Reason: "process exited unexpectedly"},
		journal.Event{Type: journal.EventDaemonStarted},
		journal.Event{Type: journal.EventPollShed, Gaggle: "goobers", Workflow: "implementation"},
	)
	incremental, err := service.SchedulerStatus(context.Background())
	if err != nil {
		t.Fatal(err)
	}

	replayed, err := NewLocal(LocalSources{Layout: layout, Definitions: definitions}, func() bool { return true })
	if err != nil {
		t.Fatal(err)
	}
	full, err := replayed.SchedulerStatus(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(incremental, full) {
		t.Fatalf("incremental fold = %+v, full replay = %+v", incremental, full)
	}
	if len(incremental.RefusedWorkflows) != 0 {
		t.Fatalf("RefusedWorkflows = %+v, want the restart to have cleared them", incremental.RefusedWorkflows)
	}
	if incremental.DaemonRestart == nil || incremental.DaemonRestart.Reason != "process exited unexpectedly" {
		t.Fatalf("DaemonRestart = %+v", incremental.DaemonRestart)
	}
	if len(incremental.RefillOccupancy) != 1 || !incremental.RefillOccupancy[0].AdmissionBlocked ||
		incremental.RefillOccupancy[0].BlockingCondition != localscheduler.ReasonProviderQuota {
		t.Fatalf("RefillOccupancy = %+v", incremental.RefillOccupancy)
	}
}

// TestStatusPathsCostDoesNotGrowWithInstanceJournalHistory is the work fence:
// a repeat scheduler-status or time-to-first-PR request must read a bounded
// journal tail, so ten times the recorded history costs the same request bytes
// rather than ten times as many (#3050).
func TestStatusPathsCostDoesNotGrowWithInstanceJournalHistory(t *testing.T) {
	padding := strings.Repeat("y", 4<<10)
	measure := func(t *testing.T, count int) uint64 {
		t.Helper()
		layout := instance.NewLayout(t.TempDir())
		history := make([]journal.Event, 0, count+1)
		history = append(history, journal.Event{Type: journal.EventInitCompleted})
		for range count {
			history = append(history, journal.Event{Type: journal.EventTickSkipped, Reason: padding})
		}
		appendSchedulerEvents(t, layout, history...)
		service, err := NewLocal(LocalSources{
			Layout:      layout,
			Definitions: testDefinitions(),
		}, func() bool { return true })
		if err != nil {
			t.Fatal(err)
		}
		if _, err := service.SchedulerStatus(context.Background()); err != nil {
			t.Fatal(err)
		}
		if _, err := service.TimeToFirstPR(context.Background()); err != nil {
			t.Fatal(err)
		}

		readprobe.Enable()
		t.Cleanup(readprobe.Disable)
		before := readprobe.Take()
		if _, err := service.SchedulerStatus(context.Background()); err != nil {
			t.Fatal(err)
		}
		if _, err := service.TimeToFirstPR(context.Background()); err != nil {
			t.Fatal(err)
		}
		work := readprobe.Take().Sub(before)
		readprobe.Disable()
		if work.InstanceTailReads != 2 {
			t.Fatalf("InstanceTailReads = %d, want one bounded read per request", work.InstanceTailReads)
		}
		return work.InstanceTailBytes
	}

	short := measure(t, 64)
	long := measure(t, 640)
	if short != long {
		t.Fatalf(
			"repeat request read %d journal bytes against a short history and %d against a ten-times-longer one",
			short, long,
		)
	}
}

func TestStatusColdPathReadsInstanceJournalOnce(t *testing.T) {
	layout := instance.NewLayout(t.TempDir())
	history := make([]journal.Event, 640)
	for i := range history {
		history[i] = journal.Event{Type: journal.EventTickSkipped, Reason: strings.Repeat("y", 4<<10)}
	}
	appendSchedulerEvents(t, layout, history...)
	service, err := NewLocal(LocalSources{
		Layout:      layout,
		Definitions: testDefinitions(),
	}, func() bool { return true })
	if err != nil {
		t.Fatal(err)
	}

	readprobe.Enable()
	t.Cleanup(readprobe.Disable)
	if _, err := service.SchedulerStatus(context.Background()); err != nil {
		t.Fatal(err)
	}
	work := readprobe.Take()
	if work.InstanceTailReads != 1 || work.InstanceTailRecords != 640 {
		t.Fatalf("cold status work = %+v, want one read and 640 parsed records", work)
	}
}

func appendSchedulerEvents(t *testing.T, layout instance.Layout, events ...journal.Event) {
	t.Helper()
	log, _, err := journal.OpenInstanceLog(layout.SchedulerDir())
	if err != nil {
		t.Fatal(err)
	}
	for _, event := range events {
		if err := log.Append(event); err != nil {
			t.Fatal(err)
		}
	}
	if err := log.Close(); err != nil {
		t.Fatal(err)
	}
}
