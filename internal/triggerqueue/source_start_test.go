package triggerqueue

import (
	"database/sql"
	"errors"
	"fmt"
	"path/filepath"
	"reflect"
	"sync"
	"testing"
	"time"

	"github.com/goobers/goobers/internal/sqliteschema"
)

func TestSourceReceiptRetainsUnfinishedStartsBeyondReplayWindow(t *testing.T) {
	store := openTestStore(t, filepath.Join(t.TempDir(), "queue.db"))
	now := time.Now().UTC()
	first, _, err := store.AcceptSource(t.Context(), SourceBatch{Key: "first", Actor: "signal", Fingerprint: "input", Starts: []SourceStart{{[]byte("start")}}}, now)
	if err != nil {
		t.Fatal(err)
	}
	later := now.Add(ReplayRetention + time.Hour)
	if _, _, err = store.AcceptSource(t.Context(), SourceBatch{Key: "later", Actor: "signal", Fingerprint: "empty"}, later); err != nil {
		t.Fatal(err)
	}
	if _, err = store.SourceReceipt(t.Context(), first.Key); err != nil {
		t.Fatal(err)
	}
	if err = store.BeginDispatch(t.Context(), first.AcceptanceIDs[0]); err != nil {
		t.Fatal(err)
	}
	if err = store.Finish(t.Context(), first.AcceptanceIDs[0], Rejected, "", "removed", later); err != nil {
		t.Fatal(err)
	}
	if _, _, err = store.AcceptSource(t.Context(), SourceBatch{Key: "maintenance", Actor: "signal", Fingerprint: "empty"}, later.Add(time.Second)); err != nil {
		t.Fatal(err)
	}
	if _, err = store.SourceReceipt(t.Context(), first.Key); !errors.Is(err, sql.ErrNoRows) {
		t.Fatal(err)
	}
}

func TestSourceMigrationPreservesAcceptedOrdinaryRequests(t *testing.T) {
	path := filepath.Join(t.TempDir(), "queue.db")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	var prior []string
	for _, migration := range migrations {
		if migration == sourceStartSchema {
			break
		}
		prior = append(prior, migration)
	}
	if len(prior) == len(migrations) {
		t.Fatal("source migration absent")
	}
	if err = sqliteschema.Migrate(t.Context(), db, "triggerqueue", prior); err != nil {
		t.Fatal(err)
	}
	_, err = db.Exec(`INSERT INTO triggers(id,key,actor,payload,state,accepted_ns) VALUES('trigger-old','old','operator','payload','accepted',1)`)
	if err != nil {
		t.Fatal(err)
	}
	if err = db.Close(); err != nil {
		t.Fatal(err)
	}
	store := openTestStore(t, path)
	old, err := store.ByKey(t.Context(), "old")
	if err != nil || old.State != Accepted {
		t.Fatal(old, err)
	}
	_, _, err = store.AcceptSource(t.Context(), SourceBatch{Key: "new", Actor: "signal", Fingerprint: "input"}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
}

func TestSourceBatchRollbackLeavesNoPartialRecipients(t *testing.T) {
	s := openTestStore(t, filepath.Join(t.TempDir(), "queue.db"))
	// Fail the second insert after the first recipient has actually been written.
	if _, err := s.db.Exec(`CREATE TRIGGER reject_second BEFORE INSERT ON triggers WHEN CAST(NEW.payload AS TEXT)='second' BEGIN SELECT RAISE(ABORT, 'injected recipient failure'); END`); err != nil {
		t.Fatal(err)
	}
	batch := SourceBatch{Key: "delivery", Actor: "webhook", Fingerprint: "input", Starts: []SourceStart{{[]byte("first")}, {[]byte("second")}}}
	if _, _, err := s.AcceptSource(t.Context(), batch, time.Now()); err == nil {
		t.Fatal("accepted partial batch")
	}
	var count int
	if err := s.db.QueryRow(`SELECT (SELECT COUNT(*) FROM triggers)+(SELECT COUNT(*) FROM source_start_receipts)`).Scan(&count); err != nil || count != 0 {
		t.Fatal(count, err)
	}
	if _, err := s.db.Exec(`DROP TRIGGER reject_second`); err != nil {
		t.Fatal(err)
	}
	receipt, duplicate, err := s.AcceptSource(t.Context(), batch, time.Now())
	if err != nil || duplicate || len(receipt.AcceptanceIDs) != 2 {
		t.Fatal(receipt, duplicate, err)
	}
}

func TestSourceEmptyReceiptsShareCapacityWithOrdinaryStarts(t *testing.T) {
	s := openTestStore(t, filepath.Join(t.TempDir(), "queue.db"))
	now := time.Now()
	if _, err := s.db.Exec(`WITH RECURSIVE n(x) AS (SELECT 1 UNION ALL SELECT x+1 FROM n WHERE x<?) INSERT INTO source_start_receipts SELECT 'empty-'||x,'webhook','input','[]',? FROM n`, MaxRecords-1, now.UnixNano()); err != nil {
		t.Fatal(err)
	}
	batch := SourceBatch{Key: "last-empty", Actor: "webhook", Fingerprint: "input"}
	accepted, _, err := s.AcceptSource(t.Context(), batch, now)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.Accept(t.Context(), "ordinary", "operator", []byte("input"), now); !errors.Is(err, ErrFull) {
		t.Fatalf("ordinary bypassed receipt capacity: %v", err)
	}
	if _, _, err := s.AcceptSource(t.Context(), SourceBatch{Key: "overflow", Actor: "webhook", Fingerprint: "input"}, now); !errors.Is(err, ErrFull) {
		t.Fatalf("empty delivery bypassed capacity: %v", err)
	}
	replay, duplicate, err := s.AcceptSource(t.Context(), batch, now)
	if err != nil || !duplicate || !reflect.DeepEqual(replay, accepted) {
		t.Fatal(replay, duplicate, err)
	}
}

func TestSourceConcurrentWritersRetainOneRecipientSet(t *testing.T) {
	path := filepath.Join(t.TempDir(), "queue.db")
	stores := []*Store{openTestStore(t, path), openTestStore(t, path)}
	batch := SourceBatch{Key: "delivery", Actor: "webhook", Fingerprint: "input", Starts: []SourceStart{{[]byte("one")}, {[]byte("two")}}}
	const writers = 8
	receipts := make([]SourceReceipt, writers)
	errs := make([]error, writers)
	var wg sync.WaitGroup
	for i := range writers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			receipts[i], _, errs[i] = stores[i%2].AcceptSource(t.Context(), batch, time.Now())
		}()
	}
	wg.Wait()
	for i := range writers {
		if errs[i] != nil || !reflect.DeepEqual(receipts[i].AcceptanceIDs, receipts[0].AcceptanceIDs) {
			t.Fatal(i, receipts[i], errs[i])
		}
	}
	var count int
	if err := stores[0].db.QueryRow(`SELECT COUNT(*) FROM triggers`).Scan(&count); err != nil || count != 2 {
		t.Fatal(count, err)
	}
}

func TestSchedulerReplayRetentionExpiresAfterTwoHoursWithoutAffectingExternalActors(t *testing.T) {
	s := openTestStore(t, filepath.Join(t.TempDir(), "queue.db"))
	now := time.Now().UTC().Truncate(time.Second)

	schedStartBatch := SourceBatch{Key: "sched-start", Actor: "scheduler", Fingerprint: "sched-start", Starts: []SourceStart{{[]byte("s")}}}
	schedStart, _, err := s.AcceptSource(t.Context(), schedStartBatch, now)
	if err != nil {
		t.Fatal(err)
	}
	schedEmptyBatch := SourceBatch{Key: "sched-empty", Actor: "scheduler", Fingerprint: "sched-empty"}
	schedEmpty, _, err := s.AcceptSource(t.Context(), schedEmptyBatch, now)
	if err != nil {
		t.Fatal(err)
	}
	schedUnfinished, _, err := s.AcceptSource(t.Context(), SourceBatch{Key: "sched-live", Actor: "scheduler", Fingerprint: "sched-live", Starts: []SourceStart{{[]byte("live")}}}, now)
	if err != nil {
		t.Fatal(err)
	}
	webhookStart, _, err := s.AcceptSource(t.Context(), SourceBatch{Key: "webhook-start", Actor: "webhook", Fingerprint: "wh", Starts: []SourceStart{{[]byte("w")}}}, now)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.AcceptSource(t.Context(), SourceBatch{Key: "webhook-empty", Actor: "webhook", Fingerprint: "wh-empty"}, now); err != nil {
		t.Fatal(err)
	}
	signalStart, _, err := s.AcceptSource(t.Context(), SourceBatch{Key: "signal-start", Actor: "signal", Fingerprint: "sig", Starts: []SourceStart{{[]byte("sig")}}}, now)
	if err != nil {
		t.Fatal(err)
	}
	opStart := acceptTest(t, s, "op-start", now)

	for _, id := range []string{schedStart.AcceptanceIDs[0], webhookStart.AcceptanceIDs[0], signalStart.AcceptanceIDs[0], opStart.ID} {
		if err := s.BeginDispatch(t.Context(), id); err != nil {
			t.Fatal(err)
		}
		if err := s.Finish(t.Context(), id, Dispatched, "run-"+id, "", now); err != nil {
			t.Fatal(err)
		}
	}

	// Within SchedulerReplayRetention (+1h), settled scheduler records still replay.
	within := now.Add(time.Hour)
	if _, _, err := s.AcceptSource(t.Context(), SourceBatch{Key: "probe-1h", Actor: "scheduler", Fingerprint: "probe-1h"}, within); err != nil {
		t.Fatal(err)
	}
	replayStart, dup, err := s.AcceptSource(t.Context(), schedStartBatch, within)
	if err != nil || !dup || !reflect.DeepEqual(replayStart, schedStart) {
		t.Fatalf("scheduler start did not replay at +1h: %+v %v %v", replayStart, dup, err)
	}
	replayEmpty, dup, err := s.AcceptSource(t.Context(), schedEmptyBatch, within)
	if err != nil || !dup || !reflect.DeepEqual(replayEmpty, schedEmpty) {
		t.Fatalf("scheduler empty receipt did not replay at +1h: %+v %v %v", replayEmpty, dup, err)
	}
	if _, err := s.Get(t.Context(), schedStart.AcceptanceIDs[0], "scheduler"); err != nil {
		t.Fatalf("finished scheduler trigger expired before SchedulerReplayRetention: %v", err)
	}

	// Past SchedulerReplayRetention (+2h1s), completed scheduler records expire while
	// unfinished scheduler custody and external-actor history remain intact.
	afterSchedulerWindow := now.Add(SchedulerReplayRetention + time.Second)
	if _, _, err := s.AcceptSource(t.Context(), SourceBatch{Key: "probe-after-2h", Actor: "scheduler", Fingerprint: "probe-after-2h"}, afterSchedulerWindow); err != nil {
		t.Fatal(err)
	}
	if _, err := s.SourceReceipt(t.Context(), schedStart.Key); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("settled scheduler receipt retained past 2h: %v", err)
	}
	if _, err := s.SourceReceipt(t.Context(), schedEmpty.Key); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("empty scheduler receipt retained past 2h: %v", err)
	}
	if _, err := s.Get(t.Context(), schedStart.AcceptanceIDs[0], "scheduler"); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("finished scheduler trigger retained past 2h: %v", err)
	}
	if _, err := s.SourceReceipt(t.Context(), schedUnfinished.Key); err != nil {
		t.Fatalf("unfinished scheduler receipt pruned: %v", err)
	}
	if _, err := s.Get(t.Context(), schedUnfinished.AcceptanceIDs[0], "scheduler"); err != nil {
		t.Fatalf("unfinished scheduler trigger pruned: %v", err)
	}

	// External actors keep full ReplayRetention (7 days).
	for _, key := range []string{"webhook-start", "webhook-empty", "signal-start"} {
		if _, err := s.SourceReceipt(t.Context(), key); err != nil {
			t.Fatalf("external receipt %s pruned before ReplayRetention: %v", key, err)
		}
	}
	if _, err := s.Get(t.Context(), webhookStart.AcceptanceIDs[0], "webhook"); err != nil {
		t.Fatalf("webhook trigger pruned before ReplayRetention: %v", err)
	}
	if _, err := s.Get(t.Context(), signalStart.AcceptanceIDs[0], "signal"); err != nil {
		t.Fatalf("signal trigger pruned before ReplayRetention: %v", err)
	}
	if _, err := s.Get(t.Context(), opStart.ID, "operator"); err != nil {
		t.Fatalf("operator trigger pruned before ReplayRetention: %v", err)
	}
}

func TestCapacityPressureReclaimsCompletedSchedulerHistoryAcrossAdmissionPaths(t *testing.T) {
	s := openTestStore(t, filepath.Join(t.TempDir(), "queue.db"))
	now := time.Now().UTC().Truncate(time.Second)

	// Keep one cursor, two live scheduler triggers (accepted + dispatching),
	// one recent external receipt, and one recent finished external trigger.
	if _, err := testSourceCursor(t, s, "demand-scope", now); err != nil {
		t.Fatal(err)
	}
	if _, err := testSourceCursor(t, s, "source-scope", now); err != nil {
		t.Fatal(err)
	}
	liveAccepted, _, err := s.Accept(t.Context(), "sched-live-accepted", "scheduler", []byte("live-a"), now)
	if err != nil {
		t.Fatal(err)
	}
	liveDispatching, _, err := s.Accept(t.Context(), "sched-live-dispatching", "scheduler", []byte("live-d"), now)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.BeginDispatch(t.Context(), liveDispatching.ID); err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.AcceptSource(t.Context(), SourceBatch{Key: "ext-webhook", Actor: "webhook", Fingerprint: "wh"}, now); err != nil {
		t.Fatal(err)
	}
	extOp := acceptTest(t, s, "ext-operator", now)
	if err := s.BeginDispatch(t.Context(), extOp.ID); err != nil {
		t.Fatal(err)
	}
	if err := s.Finish(t.Context(), extOp.ID, Dispatched, "run-ext", "", now); err != nil {
		t.Fatal(err)
	}

	// Fill the remaining slots up to MaxRecords with recent (<2h) completed scheduler
	// history: 3 settled scheduler receipts (oldest first) + the rest finished scheduler triggers.
	// Current non-reclaimable rows = 2 cursors + 2 live scheduler triggers + 1 webhook receipt + 1 operator trigger = 6.
	const schedulerReceipts = 3
	schedulerTriggers := MaxRecords - 6 - schedulerReceipts
	for i := 1; i <= schedulerReceipts; i++ {
		if _, err := s.db.Exec(`INSERT INTO source_start_receipts(source_key,actor,fingerprint,acceptance_ids,accepted_ns) VALUES(?,?,?,?,?)`,
			fmt.Sprintf("sched-rcpt-%d", i), "scheduler", "fp", "[]", now.Add(time.Duration(i)*time.Second).UnixNano()); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.db.Exec(`WITH RECURSIVE n(x) AS (SELECT 1 UNION ALL SELECT x+1 FROM n WHERE x<?)
		INSERT INTO triggers(id,key,actor,payload,state,run_id,accepted_ns,finished_ns)
		SELECT 'sched-done-'||x,'sched-done-key-'||x,'scheduler',X'7B7D','dispatched','run-'||x,?,?+x*1000000 FROM n`,
		schedulerTriggers, now.UnixNano(), now.UnixNano()); err != nil {
		t.Fatal(err)
	}

	probe := now.Add(time.Minute) // Well within SchedulerReplayRetention (2h).

	// 1. AcceptSource (needs 2 slots: 1 start + 1 receipt) reclaims oldest 2 settled scheduler receipts.
	if _, _, err := s.AcceptSource(t.Context(), SourceBatch{
		Key: "fresh-source", Actor: "scheduler", Fingerprint: "fresh-source",
		Starts:  []SourceStart{{[]byte("new-start")}},
		Advance: &SourceAdvance{Scope: "source-scope", Revision: "test", Before: now, After: probe},
	}, probe); err != nil {
		t.Fatalf("AcceptSource under completed scheduler pressure: %v", err)
	}
	if _, err := s.SourceReceipt(t.Context(), "sched-rcpt-1"); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("oldest scheduler receipt was not reclaimed first: %v", err)
	}
	if _, err := s.SourceReceipt(t.Context(), "sched-rcpt-2"); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("second oldest scheduler receipt was not reclaimed: %v", err)
	}
	if _, err := s.SourceReceipt(t.Context(), "sched-rcpt-3"); err != nil {
		t.Fatalf("newer scheduler receipt reclaimed prematurely: %v", err)
	}

	// 2. Accept (needs 1 slot) reclaims the 3rd settled scheduler receipt.
	if _, _, err := s.Accept(t.Context(), "fresh-ordinary", "operator", []byte("ordinary"), probe); err != nil {
		t.Fatalf("Accept under completed scheduler pressure: %v", err)
	}
	if _, err := s.SourceReceipt(t.Context(), "sched-rcpt-3"); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("remaining settled scheduler receipt was not reclaimed: %v", err)
	}

	// 3. CaptureScheduleDemand (needs 1 slot) now reclaims oldest finished scheduler trigger.
	if err := s.CaptureScheduleDemand(t.Context(), ScheduleDemandCapture{
		ID:         "fresh-demand",
		Advance:    SourceAdvance{Scope: "demand-scope", Revision: "test", Before: now, After: probe},
		Payload:    []byte("demand"),
		AcceptedAt: probe,
	}); err != nil {
		t.Fatalf("CaptureScheduleDemand under completed scheduler pressure: %v", err)
	}
	if _, err := s.Get(t.Context(), "sched-done-1", "scheduler"); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("oldest finished scheduler trigger was not reclaimed: %v", err)
	}
	if _, err := s.Get(t.Context(), "sched-done-2", "scheduler"); err != nil {
		t.Fatalf("second finished scheduler trigger reclaimed prematurely: %v", err)
	}

	// 4. SourceCursorRevision (needs 1 slot for new scope) reclaims next oldest finished scheduler trigger.
	if _, _, err := s.SourceCursorRevision(t.Context(), "new-cursor-scope", "rev-1", probe, probe, false); err != nil {
		t.Fatalf("SourceCursorRevision under completed scheduler pressure: %v", err)
	}
	if _, err := s.Get(t.Context(), "sched-done-2", "scheduler"); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("second finished scheduler trigger was not reclaimed: %v", err)
	}

	// Live scheduler triggers and non-scheduler records must remain untouched.
	if got, err := s.Get(t.Context(), liveAccepted.ID, "scheduler"); err != nil || got.State != Accepted {
		t.Fatalf("live accepted scheduler trigger lost: %+v %v", got, err)
	}
	if got, err := s.Get(t.Context(), liveDispatching.ID, "scheduler"); err != nil || got.State != Dispatching {
		t.Fatalf("live dispatching scheduler trigger lost: %+v %v", got, err)
	}
	if _, err := s.SourceReceipt(t.Context(), "ext-webhook"); err != nil {
		t.Fatalf("external webhook receipt lost: %v", err)
	}
	if _, err := s.Get(t.Context(), extOp.ID, "operator"); err != nil {
		t.Fatalf("external operator trigger lost: %v", err)
	}
}

func TestCapacityPressureNeverReclaimsLiveOrChildPinnedSchedulerTriggers(t *testing.T) {
	s := openTestStore(t, filepath.Join(t.TempDir(), "queue.db"))
	now := time.Now().UTC().Truncate(time.Second)

	// Create a child-pinned trigger with actor="scheduler" and finish it so finished_ns IS NOT NULL.
	req := childRequest("parent-1", "stage-1", "call-1")
	req.Actor = "scheduler"
	child, _, err := s.AcceptChild(t.Context(), req, now)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.BeginDispatch(t.Context(), child.AcceptanceID); err != nil {
		t.Fatal(err)
	}
	if err := s.Finish(t.Context(), child.AcceptanceID, Dispatched, child.RunID, "", now); err != nil {
		t.Fatal(err)
	}

	// Create a scheduler source batch whose starts remain unfinished (accepted and dispatching).
	liveBatch, _, err := s.AcceptSource(t.Context(), SourceBatch{
		Key: "sched-unfinished-batch", Actor: "scheduler", Fingerprint: "live",
		Starts: []SourceStart{{[]byte("accepted-start")}, {[]byte("dispatching-start")}},
	}, now)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.BeginDispatch(t.Context(), liveBatch.AcceptanceIDs[1]); err != nil {
		t.Fatal(err)
	}

	// Add one cursor and fill remaining slots with non-reclaimable webhook empty receipts.
	if _, err := testSourceCursor(t, s, "pin-scope", now); err != nil {
		t.Fatal(err)
	}
	// Current rows = 1 child trigger + 2 live batch triggers + 1 live batch receipt + 1 cursor = 5.
	fill := MaxRecords - 5
	if _, err := s.db.Exec(`WITH RECURSIVE n(x) AS (SELECT 1 UNION ALL SELECT x+1 FROM n WHERE x<?)
		INSERT INTO source_start_receipts(source_key,actor,fingerprint,acceptance_ids,accepted_ns)
		SELECT 'ext-fill-'||x,'webhook','fp','[]',? FROM n`, fill, now.UnixNano()); err != nil {
		t.Fatal(err)
	}

	// Neither immediate pressure nor post-SchedulerReplayRetention pruning can evict live or child-pinned scheduler records.
	for _, at := range []time.Time{now.Add(time.Minute), now.Add(SchedulerReplayRetention + time.Hour)} {
		if _, _, err := s.Accept(t.Context(), "overflow-ordinary", "operator", []byte("x"), at); !errors.Is(err, ErrFull) {
			t.Fatalf("Accept at %v = %v, want ErrFull", at, err)
		}
		if _, _, err := s.AcceptSource(t.Context(), SourceBatch{Key: "overflow-src", Actor: "scheduler", Fingerprint: "x"}, at); !errors.Is(err, ErrFull) {
			t.Fatalf("AcceptSource at %v = %v, want ErrFull", at, err)
		}
		if err := s.CaptureScheduleDemand(t.Context(), ScheduleDemandCapture{
			ID: "overflow-demand", Advance: SourceAdvance{Scope: "pin-scope", Revision: "test", Before: now, After: at}, Payload: []byte("d"), AcceptedAt: at,
		}); !errors.Is(err, ErrFull) {
			t.Fatalf("CaptureScheduleDemand at %v = %v, want ErrFull", at, err)
		}
		if _, _, err := s.SourceCursorRevision(t.Context(), "overflow-scope", "rev", at, at, false); !errors.Is(err, ErrFull) {
			t.Fatalf("SourceCursorRevision at %v = %v, want ErrFull", at, err)
		}
	}

	if _, err := s.Get(t.Context(), child.AcceptanceID, "scheduler"); err != nil {
		t.Fatalf("child-pinned scheduler trigger was reclaimed: %v", err)
	}
	if _, err := s.SourceReceipt(t.Context(), liveBatch.Key); err != nil {
		t.Fatalf("scheduler receipt with unfinished triggers was reclaimed: %v", err)
	}
	for _, id := range liveBatch.AcceptanceIDs {
		if _, err := s.Get(t.Context(), id, "scheduler"); err != nil {
			t.Fatalf("unfinished scheduler trigger %s was reclaimed: %v", id, err)
		}
	}

	// Replacing one external filler with a newer finished unpinned scheduler trigger:
	// capacity reclamation must skip the older child-pinned trigger and reclaim the newer unpinned one.
	if _, err := s.db.Exec(`DELETE FROM source_start_receipts WHERE source_key='ext-fill-1'`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Exec(`INSERT INTO triggers(id,key,actor,payload,state,run_id,accepted_ns,finished_ns) VALUES('sched-unpinned','sched-unpinned-key','scheduler',X'7B7D','dispatched','run-u',?,?)`,
		now.Add(10*time.Second).UnixNano(), now.Add(10*time.Second).UnixNano()); err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.Accept(t.Context(), "reclaim-past-pin", "operator", []byte("ok"), now.Add(time.Minute)); err != nil {
		t.Fatalf("Accept failed to skip older child-pinned trigger: %v", err)
	}
	if _, err := s.Get(t.Context(), child.AcceptanceID, "scheduler"); err != nil {
		t.Fatalf("child-pinned scheduler trigger lost when reclaiming unpinned trigger: %v", err)
	}
	if _, err := s.Get(t.Context(), "sched-unpinned", "scheduler"); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("unpinned completed scheduler trigger was not reclaimed: %v", err)
	}
}
