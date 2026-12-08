package readservice

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/goobers/goobers/internal/journal"
	"github.com/goobers/goobers/internal/readprobe"
)

func TestTimeToFirstPRMissingInitSkipsRunHistory(t *testing.T) {
	service, layout, _ := fixtureService(t)
	if err := os.WriteFile(layout.RunsDir(), []byte("not a run directory"), 0o600); err != nil {
		t.Fatal(err)
	}
	metric, err := service.TimeToFirstPR(context.Background())
	if err != nil {
		t.Fatalf("missing init should not inspect run history: %v", err)
	}
	if metric.InitCompletedAt != nil || metric.FirstPROpenAt != nil || metric.Milliseconds != nil {
		t.Fatalf("missing init produced a measured interval: %+v", metric)
	}
}

func TestTimeToFirstPRBoundsHistoricalFallback(t *testing.T) {
	for _, count := range []int{50, 51} {
		t.Run(fmt.Sprint(count), func(t *testing.T) {
			service, layout, machine := fixtureService(t)
			initCompletedAt := time.Date(2026, 12, 7, 8, 0, 0, 0, time.UTC)
			writeInitCompleted(t, layout, initCompletedAt)
			for i := 0; i < count; i++ {
				run, clock := createFixtureRun(t, layout, machine, fmt.Sprintf("history-%03d", i),
					"implementation", "goobers", initCompletedAt.Add(time.Duration(i+1)*time.Minute),
					journal.Trigger{Kind: journal.TriggerManual}, false)
				if i == count-1 {
					if err := run.Append(journal.Event{
						Type:        journal.EventRefTouched,
						ExternalRef: &journal.ExternalRef{Provider: "github", Kind: "pr", ID: "42"},
						Runner:      map[string]any{"operation": "open"},
					}); err != nil {
						t.Fatal(err)
					}
				}
				finishFixtureRun(t, run, clock, journal.PhaseCompleted)
			}
			readprobe.Enable()
			t.Cleanup(readprobe.Disable)
			metric, err := service.TimeToFirstPR(context.Background())
			work := readprobe.Take()
			readprobe.Disable()
			if count == 50 {
				if err != nil || metric.Milliseconds == nil || *metric.Milliseconds != (50*time.Minute).Milliseconds() {
					t.Fatalf("complete bounded history: metric=%+v err=%v", metric, err)
				}
				return
			}
			if !errors.Is(err, ErrUnavailable) || !strings.Contains(err.Error(), "50") {
				t.Fatalf("oversized history should report an unavailable metric: metric=%+v err=%v", metric, err)
			}
			if work.JournalOpens != 0 || metric.FirstPROpenAt != nil || metric.Milliseconds != nil {
				t.Fatalf("oversized history was scanned or reported as exact: work=%+v metric=%+v", work, metric)
			}
		})
	}
}
