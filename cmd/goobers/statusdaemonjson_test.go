package main

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/goobers/goobers/internal/daemonstate"
	"github.com/goobers/goobers/internal/instance"
	"github.com/goobers/goobers/internal/readprobe"
	"github.com/goobers/goobers/internal/runtimewiring"
)

func TestStatusDaemonJSONSkipsHistoricalReporting(t *testing.T) {
	root := initScheduledDemo(t)
	layout := instance.NewLayout(root)
	for _, path := range []string{layout.ReadDB(), layout.TelemetryDB(),
		filepath.Join(layout.SchedulerDir(), "events.jsonl"), filepath.Join(layout.ConfigDir(), "manifest.yaml")} {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("unreadable reporting state: {]"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("GOOBERS_DAEMON_API", "http://127.0.0.1:1")
	readprobe.Enable()
	t.Cleanup(readprobe.Disable)
	code, stdout, stderr := runArgs(t, "status", "--daemon", "--json", root)
	work := readprobe.Take()
	readprobe.Disable()
	if code != 0 || stderr != "" {
		t.Fatalf("daemon JSON queried unrelated reporting state: code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}
	var output map[string]json.RawMessage
	if err := json.Unmarshal([]byte(stdout), &output); err != nil {
		t.Fatal(err)
	}
	if len(output) != 1 || output["root"] == nil {
		t.Fatalf("daemon JSON includes unrelated report fields: %s", stdout)
	}
	if work.JournalOpens != 0 || work.ActiveScanDirs != 0 || work.ActiveScanOpens != 0 || work.InstanceTailReads != 0 {
		t.Fatalf("daemon JSON read run history: %+v", work)
	}
}

func TestStatusDaemonJSONPreservesOwnershipAndLiveness(t *testing.T) {
	for _, state := range []string{"healthy", "unhealthy", "not-running", "ownership-unverified"} {
		t.Run(state, func(t *testing.T) {
			root := initScheduledDemo(t)
			layout := instance.NewLayout(root)
			now := time.Now().UTC()
			identity := daemonIdentity{PID: os.Getpid(), StartedAt: now.Add(-time.Hour), InstanceRoot: root, Version: "test"}
			if state == "ownership-unverified" {
				identity.InstanceRoot = t.TempDir()
			}
			lockPath := filepath.Join(layout.SchedulerDir(), "up.lock")
			release, err := acquireInstanceLockWithIdentity(lockPath, &identity)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(release)
			if state == "unhealthy" {
				if err := daemonstate.Refresh(lockPath, now.Add(-3*time.Minute)); err != nil {
					t.Fatal(err)
				}
			}
			if state == "not-running" {
				release()
			}
			code, stdout, stderr := runArgs(t, "status", "--daemon", "--json", root)
			wantCode := 0
			if state == "ownership-unverified" {
				wantCode = 1
			}
			if code != wantCode {
				t.Fatalf("code=%d want=%d stdout=%q stderr=%q", code, wantCode, stdout, stderr)
			}
			var output struct {
				Root statusRootIdentity `json:"root"`
			}
			if err := json.Unmarshal([]byte(stdout), &output); err != nil {
				t.Fatal(err)
			}
			if output.Root.DaemonState != state || output.Root.ID == "" || output.Root.Path != runtimewiring.CanonicalStatusRoot(root) {
				t.Fatalf("incorrect daemon identity/state: %+v", output.Root)
			}
			if state == "not-running" && (output.Root.OwningPID != 0 || output.Root.RecordedPID != os.Getpid()) {
				t.Fatalf("stale PID became a live owner: %+v", output.Root)
			}
		})
	}
}

func TestStatusDaemonJSONDoesNotAdoptLegacyRoot(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "instance.yaml"), []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	code, stdout, stderr := runArgs(t, "status", "--daemon", "--json", root)
	var output struct {
		Root statusRootIdentity `json:"root"`
	}
	if err := json.Unmarshal([]byte(stdout), &output); err != nil {
		t.Fatalf("missing structured inspection: code=%d stderr=%q: %v", code, stderr, err)
	}
	if code != 1 || output.Root.IdentityProblem == "" {
		t.Fatalf("legacy root accepted without identity: code=%d output=%+v", code, output)
	}
	entries, err := os.ReadDir(root)
	if err != nil || len(entries) != 1 {
		t.Fatalf("inspection mutated the legacy root: entries=%v err=%v", entries, err)
	}
}

func TestStatusDaemonJSONDoesNotTreatFailedInspectionAsStopped(t *testing.T) {
	root := initScheduledDemo(t)
	layout := instance.NewLayout(root)
	if err := os.MkdirAll(filepath.Join(layout.SchedulerDir(), "up.lock"), 0o755); err != nil {
		t.Fatal(err)
	}
	code, stdout, stderr := runArgs(t, "status", "--daemon", "--json", root)
	var output struct {
		Root statusRootIdentity `json:"root"`
	}
	if err := json.Unmarshal([]byte(stdout), &output); err != nil {
		t.Fatal(err)
	}
	if code != 1 || stderr == "" || output.Root.DaemonState != "unknown" || output.Root.DaemonProblem == "" {
		t.Fatalf("failed inspection became a safe stopped state: code=%d output=%+v stderr=%q", code, output, stderr)
	}
}

func TestStatusDaemonJSONRejectsRunListingFlags(t *testing.T) {
	root := initScheduledDemo(t)
	for _, flag := range []string{"--all", "--phase=running", "--workflow=implementation", "--gaggle=example",
		"--limit=1", "--watch", "--agents", "--runs-only", "--api=http://127.0.0.1:1"} {
		t.Run(flag, func(t *testing.T) {
			code, _, stderr := runArgs(t, "status", "--daemon", "--json", flag, root)
			if code != 2 || stderr == "" {
				t.Fatalf("incompatible flag accepted: code=%d stderr=%q", code, stderr)
			}
		})
	}
}

func TestStatusDaemonJSONRejectsHistoricalOrUnverifiableLifecycle(t *testing.T) {
	for _, historical := range []bool{false, true} {
		name := "invalid-marker"
		if historical {
			name = "decommissioned"
		}
		t.Run(name, func(t *testing.T) {
			root := initScheduledDemo(t)
			if historical {
				if _, err := instance.DecommissionRoot(context.Background(), root, "migrated", time.Now()); err != nil {
					t.Fatal(err)
				}
			} else if err := os.WriteFile(filepath.Join(root, instance.RootDecommissionFileName), []byte("invalid"), 0o600); err != nil {
				t.Fatal(err)
			}
			code, stdout, stderr := runArgs(t, "status", "--daemon", "--json", root)
			var output struct {
				Root statusRootIdentity `json:"root"`
			}
			if err := json.Unmarshal([]byte(stdout), &output); err != nil {
				t.Fatal(err)
			}
			if code != 1 || stderr == "" {
				t.Fatalf("unsafe lifecycle accepted: code=%d output=%+v stderr=%q", code, output, stderr)
			}
			if historical && output.Root.DecommissionedAt == nil {
				t.Fatalf("missing historical-root evidence: %+v", output.Root)
			}
			if !historical && output.Root.LifecycleProblem == "" {
				t.Fatalf("missing lifecycle failure evidence: %+v", output.Root)
			}
		})
	}
}

func TestStatusDaemonJSONReportsOutputFailure(t *testing.T) {
	root := initScheduledDemo(t)
	var stderr bytes.Buffer
	code := runStatus([]string{"--daemon", "--json", root}, brokenRootBannerWriter{}, &stderr)
	if code != 2 || !strings.Contains(stderr.String(), "encode daemon status") {
		t.Fatalf("output failure not reported: code=%d stderr=%q", code, stderr.String())
	}
}
