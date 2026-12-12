package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"time"

	"github.com/goobers/goobers/internal/instance"
	"github.com/goobers/goobers/internal/journal"
	"github.com/goobers/goobers/internal/readprobe"
	"github.com/goobers/goobers/internal/recovery"
	"github.com/goobers/goobers/internal/runtimewiring"
	"github.com/goobers/goobers/internal/worktree"
)

// readConfiguredRecoveryOverflow reads the overflow tier for this instance.
// It is tolerant by construction (recovery.ReadOverflow), for the same reason
// eviction's inventory read is: one unreadable entry must not hide the rest,
// and an entry nothing can interpret is never a promotion candidate anyway.
func readConfiguredRecoveryOverflow(ctx context.Context, layout instance.Layout) ([]recovery.InventoryEntry, []recovery.UnreadableEntry, error) {
	return recovery.ReadOverflow(ctx, runtimewiring.RecoveryOverflowRoot(layout))
}

// recoveryOverflowCount reports how many entries sit at the ref tier, and
// whether that reading could be taken at all. Callers report occupancy, so an
// unreadable overflow root must not be indistinguishable from an empty one.
func recoveryOverflowCount(ctx context.Context, layout instance.Layout) (int, error) {
	entries, unreadable, err := readConfiguredRecoveryOverflow(ctx, layout)
	if err != nil {
		return 0, err
	}
	return len(entries) + len(unreadable), nil
}

// promoteRecoveryOverflow turns overflow entries back into bundles, oldest
// capture first, for as many free inventory slots as there are.
//
// operatorDryRun is the operator's explicit retention.dryRun preview request,
// NOT the pass's combined decision — promotion is never held by the
// first-enable grace window, on the same reasoning #5354 used to carve out
// contentless retirement and incomplete-reservation reclamation. That window
// exists so an operator can see state before it is deleted; promotion deletes
// nothing recoverable (it writes a bundle for objects that already exist, then
// removes a metadata record whose identity the bundle now carries), so the
// window has nothing to protect here, and withholding it would leave an
// instance's most recent work at the weaker tier for exactly the week after it
// was captured. An operator asking for a preview still gets one.
//
// An entry whose mirror no longer holds the ref is left alone and reported:
// the record is the only remaining evidence that work existed, and deleting
// it because its objects are gone would discard that evidence as well.
func promoteRecoveryOverflow(ctx context.Context, layout instance.Layout, setup *schedulerSetup, managers []*worktree.Manager, operatorDryRun bool, stdout, stderr io.Writer) error {
	entries, unreadable, err := readConfiguredRecoveryOverflow(ctx, layout)
	if err != nil {
		return err
	}
	var failures error
	for _, broken := range unreadable {
		pf(stderr, "warning: recovery overflow entry %q is unreadable: %v\n", broken.Name, broken.Err)
		failures = errors.Join(failures, fmt.Errorf("unreadable recovery overflow entry %s: %w", broken.Name, broken.Err))
	}
	if len(entries) == 0 {
		return failures
	}
	policy, _ := runtimewiring.ResolveRecoveryPolicy(layout, setup.Config)
	free, err := recoveryInventoryFreeSlots(ctx, layout, policy)
	if err != nil {
		return errors.Join(failures, err)
	}
	for _, entry := range entries {
		if free <= 0 {
			return failures
		}
		if err := ctx.Err(); err != nil {
			return errors.Join(failures, err)
		}
		if operatorDryRun {
			pf(stdout, "retention candidate kind=recovery-overflow-promotion run=%q ref=%q\n", entry.Record.RunID, entry.Record.Ref)
			free--
			continue
		}
		promoted, err := promoteRecoveryOverflowEntry(ctx, layout, setup, managers, policy, entry)
		if err != nil {
			pf(stderr, "warning: recovery overflow promotion failed run=%q ref=%q: %v\n", entry.Record.RunID, entry.Record.Ref, err)
			failures = errors.Join(failures, err)
			continue
		}
		if !promoted {
			pf(stderr, "warning: recovery overflow entry run=%q ref=%q cannot be promoted: its objects are no longer in the managed repository\n", entry.Record.RunID, entry.Record.Ref)
			continue
		}
		pf(stdout, "retention promoted kind=recovery-overflow run=%q ref=%q\n", entry.Record.RunID, entry.Record.Ref)
		free--
	}
	return failures
}

// recoveryInventoryFreeSlots counts what the inventory can still take. It
// counts unreadable reservations against the cap for the same reason the read
// model does: they occupy slots until reconciled, so a count that excluded
// them would promise capacity the next reservation does not find.
func recoveryInventoryFreeSlots(ctx context.Context, layout instance.Layout, policy instance.RecoverySnapshotConfig) (int, error) {
	limit := policy.MaxSnapshotsEffective()
	entries, unreadable, err := recovery.ReadInventoryTolerant(ctx, filepath.Join(layout.Root, "recovery"), recovery.MaxInventoryEntries)
	if err != nil {
		return 0, runtimewiring.RecoveryInventoryReadError(err, limit)
	}
	return limit - len(entries) - len(unreadable), nil
}

// promoteRecoveryOverflowEntry republishes one overflow record as a bundle
// through the ordinary publication path, so a promoted entry is byte-for-byte
// the entry a cleanup with a free slot would have written. Only once that
// bundle is durable is the overflow record removed.
//
// The bundle carries the overflow record's deadline, including one a terminal
// renewal extended (#5403): promotion moves an entry between tiers and must
// neither shorten nor lengthen its retention.
func promoteRecoveryOverflowEntry(ctx context.Context, layout instance.Layout, setup *schedulerSetup, managers []*worktree.Manager, policy instance.RecoverySnapshotConfig, entry recovery.InventoryEntry) (bool, error) {
	record := entry.Record
	url, err := runtimewiring.RecoveryRetentionCloneURL(setup.Config, record.RepositoryKey)
	if err != nil {
		return false, err
	}
	root := filepath.Join(layout.Root, "recovery")
	overflowRoot := runtimewiring.RecoveryOverflowRoot(layout)
	promoted := false
	visit := func(repositories []string) error {
		repository, err := recovery.OverflowSource(ctx, repositories, record)
		if err != nil || repository == "" {
			return err
		}
		// cleanupRoots is the source repository itself: promotion removes
		// nothing, and PublishRetainedState requires a declared set it can
		// prove the inventory sits outside of.
		_, publishedPath, err := recovery.PublishToInventoryWithEviction(ctx, repository, root, []string{repository}, record,
			policy.MaxSnapshotsEffective(), policy.MaxArchiveBytesEffective(), nil)
		if errors.Is(err, recovery.ErrRecordConflict) {
			// An earlier promotion published this bundle and stopped before
			// removing the overflow record, and a renewal has since moved the
			// overflow deadline, so the retry no longer matches the bundle's
			// published deadline. Carry the move onto that bundle instead.
			publishedPath, err = recovery.PromotedOverflowBundle(ctx, root, record)
		}
		if err != nil {
			return err
		}
		if err := recovery.CarryOverflowDeadline(ctx, entry.RecordPath, publishedPath, record.RetainUntil, policy.MaxArchiveBytesEffective()); err != nil {
			return err
		}
		if err := recovery.DeleteOverflowEntry(overflowRoot, record); err != nil {
			return err
		}
		promoted = true
		return nil
	}
	for _, manager := range managers {
		found, err := manager.WithRecoveryRepositories(ctx, url, visit)
		if err != nil {
			return false, err
		}
		if found {
			return promoted, nil
		}
	}
	return false, fmt.Errorf("recovery overflow promotion requires an existing managed repository")
}

// readRecoveryEntryWithTier reads the current record for an entry in EITHER
// tier and reports whether it came from the bundle-less overflow tier (#5370).
// The retained read is tried first because it also overlays any renewal
// sidecar, which the overflow tier has no equivalent of.
func readRecoveryEntryWithTier(path string) (recovery.Record, bool, error) {
	record, err := recovery.ReadRetainedRecord(path)
	if err == nil {
		return record, false, nil
	}
	overflow, overflowErr := recovery.ReadOverflowRecord(path)
	if overflowErr != nil {
		return recovery.Record{}, false, err
	}
	return overflow, true, nil
}

// readRecoveryEntryRecord reads the current record for an entry in EITHER
// tier, so selection, abandonment, viewing and restore treat an overflow
// entry as first-class rather than as a record they cannot parse.
func readRecoveryEntryRecord(path string) (recovery.Record, error) {
	readprobe.RecordRecoveryRecordRead()
	record, _, err := readRecoveryEntryWithTier(path)
	return record, err
}

// recoveryEntriesWithOverflow appends the overflow tier to a retained set.
// An unreadable overflow root is reported rather than silently treated as an
// empty one: a caller deciding whether recovery state exists must not be told
// "none" because a directory could not be read.
func recoveryEntriesWithOverflow(ctx context.Context, layout instance.Layout, entries []recovery.InventoryEntry) ([]recovery.InventoryEntry, error) {
	overflow, _, err := readConfiguredRecoveryOverflow(ctx, layout)
	if err != nil {
		return nil, err
	}
	return append(entries, overflow...), nil
}

// importRecoveryObjects makes a record's objects available in destination from
// whichever tier holds them: the bundle beside the record, or — for an
// overflow entry, which has no bundle — the managed repository still holding
// the pin.
func importRecoveryObjects(ctx context.Context, layout instance.Layout, cfg *instance.Config, destination, recordPath string, record recovery.Record, overflow bool, maxBytes int64) error {
	if !overflow {
		return recovery.ImportSnapshotBundle(ctx, destination, filepath.Join(filepath.Dir(recordPath), recovery.BundleFileName), record, maxBytes)
	}
	url, err := runtimewiring.RecoveryRetentionCloneURL(cfg, record.RepositoryKey)
	if err != nil {
		return err
	}
	workcopiesRoots, err := layout.WorkcopiesDirs()
	if err != nil {
		return err
	}
	imported := false
	for _, root := range workcopiesRoots {
		manager, err := worktree.NewManager(root)
		if err != nil {
			return err
		}
		_, err = manager.WithRecoveryRepositories(ctx, url, func(repositories []string) error {
			source, err := recovery.OverflowSource(ctx, repositories, record)
			if err != nil || source == "" {
				return err
			}
			if err := recovery.ImportSnapshotFromRepository(ctx, destination, source, record); err != nil {
				return err
			}
			imported = true
			return nil
		})
		if err != nil {
			return err
		}
		if imported {
			return nil
		}
	}
	return fmt.Errorf("recovery overflow objects are no longer present in a managed repository for %s", record.Ref)
}

// retireExpiredRecoveryOverflow applies the SAME retirement rules to the
// overflow tier that retireExpiredRecovery applies to retained entries:
// explicit abandonment, a terminal owning run, and the elapsed retain floor.
// Nothing is ever discarded for sitting in this tier — an overflow entry is
// retired only for a reason that would have retired its bundle.
//
// Unlike promotion, this DOES observe the pass's dry-run decision: it deletes.
func retireExpiredRecoveryOverflow(ctx context.Context, layout instance.Layout, setup *schedulerSetup, managers []*worktree.Manager, runsByRoot map[string]string, dryRun bool, stdout, stderr io.Writer) error {
	entries, _, err := readConfiguredRecoveryOverflow(ctx, layout)
	if err != nil || len(entries) == 0 {
		return err
	}
	policy, _ := runtimewiring.ResolveRecoveryPolicy(layout, setup.Config)
	retainWindow, err := policy.RetainWindowEffective()
	if err != nil {
		return err
	}
	operatorEvents, err := journal.ReadInstanceLog(layout.SchedulerDir())
	if err != nil {
		return err
	}
	var failures error
	for _, entry := range entries {
		err := retireOverflowEntry(ctx, layout, setup, managers, runsByRoot, entry.Record, operatorEvents, retainWindow, dryRun, stdout)
		if err != nil {
			pf(stderr, "warning: recovery overflow retention failed run=%q ref=%q: %v\n", entry.Record.RunID, entry.Record.Ref, err)
			failures = errors.Join(failures, err)
		}
	}
	return failures
}

func retireOverflowEntry(ctx context.Context, layout instance.Layout, setup *schedulerSetup, managers []*worktree.Manager, runsByRoot map[string]string, record recovery.Record, operatorEvents []journal.Event, retainWindow time.Duration, dryRun bool, stdout io.Writer) error {
	_, runDir, err := recoveryRetentionOwner(record.RunID, managers, runsByRoot)
	if err != nil {
		return err
	}
	_, err = journal.WithIdleRunReader(ctx, runDir, func(reader *journal.Reader) error {
		eligible, err := recoveryRetirementEligible(reader, record, time.Now().UTC(), operatorEvents, retainWindow)
		if err != nil || !eligible {
			return err
		}
		if dryRun {
			pf(stdout, "retention candidate kind=recovery-overflow run=%q ref=%q\n", record.RunID, record.Ref)
			return nil
		}
		return retireOverflowRecord(ctx, layout, setup, managers, record)
	})
	return err
}

// retireOverflowRecord removes an overflow entry an authorized retention
// decision has retired, unpinning the ref in every managed copy first. It is
// the overflow tier's equivalent of retireSnapshotEverywhere.
func retireOverflowRecord(ctx context.Context, layout instance.Layout, setup *schedulerSetup, managers []*worktree.Manager, record recovery.Record) error {
	url, err := runtimewiring.RecoveryRetentionCloneURL(setup.Config, record.RepositoryKey)
	if err != nil {
		return err
	}
	overflowRoot := runtimewiring.RecoveryOverflowRoot(layout)
	visit := func(repositories []string) error {
		return recovery.RetireOverflow(ctx, overflowRoot, record, repositories)
	}
	for _, manager := range managers {
		found, err := manager.WithRecoveryRepositories(ctx, url, visit)
		if err != nil {
			return err
		}
		if found {
			return nil
		}
	}
	return fmt.Errorf("recovery overflow retirement requires an existing managed repository")
}
