package triggerqueue

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

const sourceStartSchema = `CREATE TABLE source_start_receipts (
 source_key TEXT PRIMARY KEY NOT NULL, actor TEXT NOT NULL, fingerprint TEXT NOT NULL,
 acceptance_ids BLOB NOT NULL, accepted_ns INTEGER NOT NULL
);
`

// MaxSourceStarts bounds the atomic fanout of one scheduler/source observation.
const MaxSourceStarts = 32

// SourceStart is one already pinned workflow start in a trusted source batch.
type SourceStart struct{ Payload []byte }

// SourceAdvance moves a durable schedule cursor in the same transaction as starts.
type SourceAdvance struct {
	// Occurrence is a one-based declaration index; zero retains coalesced semantics.
	Occurrence    int `json:",omitempty"`
	Scope         string
	Revision      string
	Before, After time.Time
}

// SourceBatch identifies the authenticated delivery independently of recipients.
// A duplicate keeps the first accepted recipient set, even after configuration changes.
type SourceBatch struct {
	Key, Actor, Fingerprint string
	Starts                  []SourceStart
	Advance                 *SourceAdvance
	PendingLimit            *WorkflowPendingLimit
	Demand                  *DemandTransfer
}

// SourceReceipt also records no-match deliveries, preventing later rematching.
type SourceReceipt struct {
	Key, Actor, Fingerprint string
	AcceptanceIDs           []string
	AcceptedAt              time.Time
}

// SourceReceipt reads host custody; this is not a public actor-authorized API.
func (s *Store) SourceReceipt(ctx context.Context, key string) (SourceReceipt, error) {
	return readSourceReceipt(ctx, s.db, key)
}

type sourceQuerier interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

func readSourceReceipt(ctx context.Context, q sourceQuerier, key string) (SourceReceipt, error) {
	var r SourceReceipt
	var raw []byte
	var ns int64
	err := q.QueryRowContext(ctx, `SELECT source_key,actor,fingerprint,acceptance_ids,accepted_ns FROM source_start_receipts WHERE source_key=?`, key).Scan(&r.Key, &r.Actor, &r.Fingerprint, &raw, &ns)
	if err != nil {
		return r, err
	}
	if err = json.Unmarshal(raw, &r.AcceptanceIDs); err != nil {
		return r, err
	}
	r.AcceptedAt = time.Unix(0, ns).UTC()
	return r, nil
}

// AcceptSource atomically records every pinned source recipient. Queue
// exhaustion or any invalid recipient rolls the entire batch back.
func (s *Store) AcceptSource(ctx context.Context, b SourceBatch, now time.Time) (SourceReceipt, bool, error) {
	if err := validateSourceBatch(b, now); err != nil {
		return SourceReceipt{}, false, err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return SourceReceipt{}, false, err
	}
	defer func() { _ = tx.Rollback() }()
	prior, err := readSourceReceipt(ctx, tx, b.Key)
	if err == nil {
		if prior.Actor != b.Actor || prior.Fingerprint != b.Fingerprint {
			return SourceReceipt{}, false, ErrConflict
		}
		return prior, true, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return SourceReceipt{}, false, err
	}
	if err = checkWorkerOccupancy(ctx, tx, b); err != nil {
		return SourceReceipt{}, false, err
	}
	if err = prepareSourceBatch(ctx, tx, b, now); err != nil {
		return SourceReceipt{}, false, err
	}
	r := SourceReceipt{Key: b.Key, Actor: b.Actor, Fingerprint: b.Fingerprint, AcceptedAt: now.UTC(), AcceptanceIDs: []string{}}
	for i, start := range b.Starts {
		id := fmt.Sprintf("trigger-%x", randomID())
		key := sourceRecipientKey(b.Key, i)
		if _, err = tx.ExecContext(ctx, `INSERT INTO triggers(id,key,actor,payload,state,accepted_ns) VALUES(?,?,?,?,?,?)`, id, key, b.Actor, start.Payload, Accepted, now.UnixNano()); err != nil {
			return SourceReceipt{}, false, err
		}
		r.AcceptanceIDs = append(r.AcceptanceIDs, id)
	}
	raw, err := json.Marshal(r.AcceptanceIDs)
	if err != nil {
		return SourceReceipt{}, false, err
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO source_start_receipts(source_key,actor,fingerprint,acceptance_ids,accepted_ns) VALUES(?,?,?,?,?)`, b.Key, b.Actor, b.Fingerprint, raw, now.UnixNano()); err != nil {
		return SourceReceipt{}, false, err
	}
	if err = transferScheduleDemand(ctx, tx, b); err != nil {
		return SourceReceipt{}, false, err
	}
	if err = advanceSourceCursor(ctx, tx, b.Advance); err != nil {
		return SourceReceipt{}, false, err
	}
	return r, false, tx.Commit()
}

func validateSourceBatch(b SourceBatch, now time.Time) error {
	if !validChildText(b.Key, 256, true) || !validChildText(b.Actor, 1024, true) || !validChildText(b.Fingerprint, 128, true) || now.IsZero() || len(b.Starts) > MaxSourceStarts {
		return errors.New("triggerqueue: invalid source batch")
	}
	for _, start := range b.Starts {
		if len(start.Payload) == 0 || len(start.Payload) > MaxPayloadBytes {
			return errors.New("triggerqueue: invalid source start")
		}
	}
	if a := b.Advance; a != nil && (!validChildText(a.Scope, 256, true) || !validChildText(a.Revision, 128, false) || a.Occurrence < 0 || a.Occurrence > maxScheduleDeclarations || a.Before.IsZero() || !a.After.After(a.Before)) {
		return errors.New("triggerqueue: invalid source advance")
	}
	return nil
}

const schedulerActor = "scheduler"

func prepareSourceBatch(ctx context.Context, tx *sql.Tx, b SourceBatch, now time.Time) error {
	if err := ensureTriggerSlotCapacity(ctx, tx, len(b.Starts)+1, now); err != nil {
		return err
	}
	size := len(b.Key) + len(b.Actor) + len(b.Fingerprint) + 4096
	for _, start := range b.Starts {
		size += len(start.Payload) + len(b.Actor) + 4096
	}
	return childByteCapacity(ctx, tx, size)
}
func sourceRecipientKey(key string, ordinal int) string {
	digest := sha256.Sum256([]byte(fmt.Sprintf("%s:%d", key, ordinal)))
	return "source-start:" + hex.EncodeToString(digest[:])
}

func pruneExpiredHistory(ctx context.Context, tx *sql.Tx, now time.Time) error {
	if now.IsZero() {
		return nil
	}
	replayCutoff := now.Add(-ReplayRetention).UnixNano()
	schedulerCutoff := now.Add(-SchedulerReplayRetention).UnixNano()
	// Source receipts keep ReplayRetention for external actors, while settled
	// internal scheduler history uses SchedulerReplayRetention.
	if _, err := tx.ExecContext(ctx, `DELETE FROM source_start_receipts WHERE (accepted_ns<? OR (actor=? AND accepted_ns<?)) AND NOT EXISTS (SELECT 1 FROM json_each(acceptance_ids) ids JOIN triggers t ON t.id=ids.value WHERE t.finished_ns IS NULL)`, replayCutoff, schedulerActor, schedulerCutoff); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM triggers WHERE finished_ns IS NOT NULL AND (finished_ns<? OR (actor=? AND finished_ns<?))`, replayCutoff, schedulerActor, schedulerCutoff); err != nil {
		return err
	}
	return nil
}

func ensureTriggerSlotCapacity(ctx context.Context, tx *sql.Tx, additional int, now time.Time) error {
	if !now.IsZero() {
		if err := pruneExpiredHistory(ctx, tx, now); err != nil {
			return err
		}
	}
	if additional < 0 {
		return ErrFull
	}
	count, err := triggerSlotCount(ctx, tx)
	if err != nil {
		return err
	}
	if count <= MaxRecords-additional {
		return nil
	}
	// Under capacity pressure, reclaim oldest settled internal scheduler history
	// first while never evicting live custody, child-pinned starts, or external actors.
	deficit := count - (MaxRecords - additional)
	res, err := tx.ExecContext(ctx, `DELETE FROM source_start_receipts WHERE source_key IN (
		SELECT source_key FROM source_start_receipts
		WHERE actor=? AND NOT EXISTS (SELECT 1 FROM json_each(acceptance_ids) ids JOIN triggers t ON t.id=ids.value WHERE t.finished_ns IS NULL)
		ORDER BY accepted_ns ASC, source_key ASC LIMIT ?
	)`, schedulerActor, deficit)
	if err != nil {
		return err
	}
	reclaimed, err := res.RowsAffected()
	if err != nil {
		return err
	}
	deficit -= int(reclaimed)
	if deficit > 0 {
		if _, err := tx.ExecContext(ctx, `DELETE FROM triggers WHERE id IN (
			SELECT id FROM triggers
			WHERE actor=? AND finished_ns IS NOT NULL
			AND NOT EXISTS (SELECT 1 FROM child_lineages WHERE acceptance_id=triggers.id AND tombstoned_ns IS NULL)
			ORDER BY finished_ns ASC, id ASC LIMIT ?
		)`, schedulerActor, deficit); err != nil {
			return err
		}
	}
	return triggerSlotCapacity(ctx, tx, additional)
}

func triggerSlotCount(ctx context.Context, tx *sql.Tx) (int, error) {
	var count int
	err := tx.QueryRowContext(ctx, "SELECT (SELECT COUNT(*) FROM triggers)+(SELECT COUNT(*) FROM source_start_receipts)+(SELECT COUNT(*) FROM source_start_cursors)+(SELECT COUNT(*) FROM schedule_demands)").Scan(&count)
	return count, err
}

// Shared receipt pressure includes cursors and empty deliveries as well as starts.
func triggerSlotCapacity(ctx context.Context, tx *sql.Tx, additional int) error {
	count, err := triggerSlotCount(ctx, tx)
	if err != nil {
		return err
	}
	if additional < 0 || count > MaxRecords-additional {
		return ErrFull
	}
	return nil
}
