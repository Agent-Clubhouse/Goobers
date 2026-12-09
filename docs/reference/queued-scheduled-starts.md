# Durable scheduled starts

Plain schedule triggers enter the host's existing start queue before execution.
Each accepted firing retains its workflow definition and configuration generation.
The scheduler checks current eligibility and available capacity when dispatching
that definition. A queued receipt is not a running workflow.

## Timing and capacity

The scheduler stores an evaluation cursor for each gaggle and workflow, bound
to a revision of its normalized schedules, configured timezone and catch-up
policy. A schedule edit starts future evaluation at the first observation of
that revision. Other workflow edits preserve the cursor. Removing every enabled
schedule records that absence for an existing cursor. Re-enabling scheduling
starts future discovery at its next observation; it does not manufacture fires
for the absent period. Workflows that have never been scheduled do not allocate
a cursor for this check.

Previously accepted starts and partially transferred demand keep their original
definitions. They can still dispatch after future schedules are removed, subject
to current workflow eligibility and authorization. A stale revision cannot advance
the new cursor. A due observation commits its start and advances that cursor in
one transaction. By default, missed occurrences in the preceding hour coalesce
into one catch-up start.
The captured source records the original evaluation span, eligible window and
occurrence count. Older, newly discovered occurrences expire: an empty receipt
and cursor advance prevent their resurrection after restart. Accepted starts
and outstanding demand retain custody regardless of age. If storage or configuration capture fails, the cursor does
not advance and the due interval remains eligible for retry.

A later due observation can enqueue another start while an earlier start is
waiting for capacity. This replaces the old single pending-fire marker for plain
schedules: accepted observations remain distinct durable receipts. Queue limits
bound storage; capacity limits still govern execution. The current shared limit
is 10,000 records, including retained source receipts and completed starts.
External-actor records retain seven days of replay history, while settled
internal `scheduler` receipts and terminal `scheduler` starts retain two hours
of replay history (`SchedulerReplayRetention`) and are reclaimed oldest-first
under slot capacity pressure so frequent schedules do not deadlock an active
queue. Live accepted or dispatching starts, child-pinned starts, cursors,
outstanding demand, and unexpired external-actor history are never evicted; if
those fill the 10,000-record bound, admission pauses with the cursor unchanged
until capacity clears, and the next accepted observation coalesces only
occurrences still within the one-hour window. This adapter does not provide
configurable debounce or drop previously accepted starts.

Adaptive idle backoff still applies. With the default coalesced policy, a suppressed observation commits an empty
source receipt and advances the cursor, so it is not replayed as work after a
restart. Successful dispatches keep the original schedule provenance and update
idle backoff from their actual no-work result.

## Retaining every occurrence

Set `spec.scheduleCatchUp: all` to capture every due nominal occurrence, including
those older than one hour. Discovery captures at most 100 occurrences per sweep
and stores a separate position for each enabled schedule declaration. Equal times
use declaration order for discovery, and mixed interval schedules retain their
own phase. Execution order is not guaranteed. `coalesce` or omission preserves
the default behavior above.

Both ordinary and demand-sized schedules support this policy. Current admission,
idle backoff and pause hold accepted occurrences without changing their pins or
reserved run identity. Queue pressure leaves uncaptured occurrences pending.
A policy edit resets future discovery at observation time and preserves accepted
work. See [independent occurrence custody](queued-schedule-demand.md#independent-discovery).

## Restart and upgrade

The durable cursor is authoritative after initial adoption. Older evaluation
files, including a file left ahead of the cursor, cannot skip or repeat a
committed firing. An outstanding legacy pending fire transfers once into the
new queue, even before the next cron interval is due. Replaying the old auxiliary
file cannot resurrect it.

This slice adds the `source_start_cursors` table; schedule revision tracking
adds its `revision` column. Existing unversioned cursors and their pending
legacy fire are adopted once without resetting them. Cursors, source receipts and
starts share the existing queue count and byte bounds. Cursors are retained for
workflow identity continuity; removing a workflow does not erase its cursor.
Configuration archives stay retained while accepted starts remain unfinished.
The database refuses older schema writers. Preserve the queue and upgrade to a
compatible dispatcher that understands captured catch-up metadata when
outstanding starts exist; deleting custody is not a
rollback procedure.

## Scope

This LAND-E01 adapter covers plain cron/interval schedules, including schedules
used for polling fallback when they have no demand counter.
[Demand-sized schedules](queued-schedule-demand.md) and
[counted workers](queued-counted-workers.md) have separate adapters. It does not complete the requirement
that every workflow start use a durable queue. Both the default one-hour coalesced catch-up window and the explicit `all`
policy are implemented here. All-occurrence discovery is bounded to 100 captures
per sweep; broader queue controls remain separate work.

The implementation adapts the schedule cursor and pinned schedule-start pieces
of reference snapshot `fa34a754148ea3076bfd04fe4976a5a461b063f2` to the current
scheduler. It extends [durable signal starts](queued-signal-starts.md) and uses
the same captured-definition dispatch as [ordinary HTTP starts](pinned-http-starts.md).

Accepted starts also retain custody through resettable operating constraints.
See [waiting for start admission](queued-start-waits.md) for budget, quota,
open-PR-cap and paused-workflow behavior and the remaining waiting-policy work.
