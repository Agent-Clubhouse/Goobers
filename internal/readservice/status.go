package readservice

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	apiv1 "github.com/goobers/goobers/api/v1alpha1"
	"github.com/goobers/goobers/internal/clustercheck"
	"github.com/goobers/goobers/internal/instance"
	"github.com/goobers/goobers/internal/journal"
	"github.com/goobers/goobers/internal/localscheduler"
	"github.com/goobers/goobers/internal/readmodel"
	"github.com/goobers/goobers/internal/telemetry"
	"github.com/goobers/goobers/internal/telemetry/rollup"
	"github.com/goobers/goobers/providers"
)

const (
	providerQuotaResumePrefix   = localscheduler.ReasonProviderQuota + ": resumes at "
	firstPRJournalFallbackLimit = 50
)

// StatusReader is the shared read boundary used by local status adapters.
type StatusReader interface {
	ListStatusRuns(context.Context, StatusRunOptions) ([]RunSummary, error)
	TimeToFirstPR(context.Context) (telemetry.TimeToFirstPRMetric, error)
	SchedulerStatus(context.Context) (SchedulerStatus, error)
}

// StatusRunOptions bounds and scopes the run population needed by a status
// adapter. A zero value preserves the historical exhaustive read.
type StatusRunOptions struct {
	Gaggle   string
	Workflow string
	Phases   []journal.RunPhase
	Limit    int
}

// StatusFleetFact is the bounded run population needed to compute one
// workflow's status summary without reusing the display page.
type StatusFleetFact struct {
	Gaggle       string
	Workflow     string
	ActiveRuns   int
	TerminalRuns []RunSummary
}

// SchedulerStatus is scheduler state projected from the instance journal for
// local status adapters.
type SchedulerStatus struct {
	SelfExecution instance.SelfExecutionStats
	// ClusterChecks are externally recorded Kubernetes checks; freshness is
	// computed on every read, without scheduling probes in the daemon.
	ClusterChecks []clustercheck.Result

	// StageServiceAccounts reports each gaggle's effective pod account.
	StageServiceAccounts map[string]string
	// IsolationMandates is the effective, operator-owned class floor loaded
	// by this daemon. Nil means no instance mandate is configured.
	IsolationMandates     map[string][]string
	EngineFallbacks       []readmodel.EngineFallback
	ProviderQuotaResumeAt *time.Time
	DaemonRestart         *DaemonRestartStatus
	// RefusedWorkflows are the workflows the startup constraint solve marked
	// unplaceable on the declared runners: inventory (workflow.refused,
	// #2860/dsl-3.0.md §5 checkpoint 3) for the configuration currently in
	// force: the set resets at each daemon start and each accepted config
	// reload, because the scheduler re-journals current refusals at both
	// boundaries. Empty on zero-declaration instances.
	RefusedWorkflows        []WorkflowRefusalStatus
	RefillOccupancy         []RefillOccupancyStatus
	Retention               *RetentionStatus
	Maintenance             *MaintenanceStatus
	WorkerConfigDivergence  []WorkerConfigDivergenceStatus
	TelemetryRetention      *TelemetryRetentionStatus
	JournalHealth           *JournalHealthStatus
	StorageHealth           *StorageHealthStatus
	TelemetryExporterHealth *TelemetryExporterHealthStatus
	// TelemetryIngest is scheduler-log ingest health from telemetry.db
	// (#5562). Nil when no telemetry store is wired or there is nothing to
	// report (never failed, nothing skipped).
	TelemetryIngest *TelemetryIngestStatus
	// ConfigReloadRejection is the newest config.reload.rejected since the
	// last accepted reload or daemon start (#5596). Nil when none.
	ConfigReloadRejection *ConfigReloadRejectionStatus
}

// ConfigReloadRejectionStatus is the most recent rejected config reload: when,
// which candidate digest (empty when the tree could not be read), and why.
type ConfigReloadRejectionStatus struct {
	At      time.Time
	Digest  string
	Message string
}

func configReloadRejection(event journal.Event) *ConfigReloadRejectionStatus {
	status := &ConfigReloadRejectionStatus{At: event.Time, Digest: runnerString(event.Runner, "newDigest")}
	if event.Error != nil {
		status.Message = event.Error.Message
	}
	return status
}

// JournalHealthStatus exposes process-lifetime instance-journal write health.
// It is absent from offline readers, which cannot observe another process's
// volatile counter without pretending the failed journal persisted it.
type JournalHealthStatus struct {
	AppendsDropped uint64 `json:"appendsDropped"`
}

// StorageHealthStatus exposes tiered low-disk protection's current state
// (#4873): the daemon's most recent free-space sample of the filesystem
// containing the instance root, the tier it resolved to, and the effective
// thresholds it resolved against. Like JournalHealthStatus, it is absent from
// offline readers — the sampled state lives only in the live daemon's memory.
type StorageHealthStatus struct {
	// Tier is one of "healthy", "warning", "admission-stopped", or
	// "measurement-unavailable" (localscheduler.StorageTier.String()).
	Tier                 string  `json:"tier"`
	Path                 string  `json:"path,omitempty"`
	FreeBytes            uint64  `json:"freeBytes"`
	TotalBytes           uint64  `json:"totalBytes,omitempty"`
	WarningFloorBytes    int64   `json:"warningFloorBytes,omitempty"`
	WarningFloorPercent  float64 `json:"warningFloorPercent,omitempty"`
	CriticalFloorBytes   int64   `json:"criticalFloorBytes,omitempty"`
	CriticalFloorPercent float64 `json:"criticalFloorPercent,omitempty"`
	// WarningFloorSource and CriticalFloorSource identify the byte, percent,
	// or recovery-derived threshold currently binding each tier.
	WarningFloorSource  string `json:"warningFloorSource,omitempty"`
	CriticalFloorSource string `json:"criticalFloorSource,omitempty"`
	// CriticalResumeBytes is the free space at which a latched
	// admission-stopped tier resumes admission: the effective critical floor
	// plus a fixed hysteresis margin, so free space between the floor and
	// this value still refuses new runs.
	CriticalResumeBytes uint64    `json:"criticalResumeBytes,omitempty"`
	MeasuredAt          time.Time `json:"measuredAt,omitempty"`
	Error               string    `json:"error,omitempty"`
}

// TelemetryIngestStatus reports scheduler-log ingestion into telemetry.db
// (#5562): a current failure streak, and corrupt log records skipped. It is
// read from telemetry.db because the daemon's own report of an ingest failure
// lands in the scheduler log that the failing ingest is not reading.
type TelemetryIngestStatus struct {
	FailingSince   *time.Time `json:"failingSince,omitempty"`
	LastFailureAt  *time.Time `json:"lastFailureAt,omitempty"`
	LastFailure    string     `json:"lastFailure,omitempty"`
	SkippedRecords int64      `json:"skippedRecords,omitempty"`
	LastSkipAt     *time.Time `json:"lastSkipAt,omitempty"`
	LastSkip       string     `json:"lastSkip,omitempty"`
}

// telemetryIngestStatus is best-effort: status must still render when the
// telemetry store cannot answer, so a read error reports nothing.
func telemetryIngestStatus(ctx context.Context, store *rollup.DB) *TelemetryIngestStatus {
	if store == nil {
		return nil
	}
	health, err := store.SchedulerIngestHealth(ctx)
	if err != nil || (health.FailingSince == nil && health.SkippedRecords == 0) {
		return nil
	}
	return &TelemetryIngestStatus{
		FailingSince: health.FailingSince, LastFailureAt: health.LastFailureAt, LastFailure: health.LastFailure,
		SkippedRecords: health.SkippedRecords, LastSkipAt: health.LastSkipAt, LastSkip: health.LastSkip,
	}
}

// TelemetryExporterHealthStatus exposes local, scrubbed telemetry exporter
// delivery health. The endpoint fields retain only a host and bounded host
// class, never headers, credentials, paths, query strings, prompts, or source.
type TelemetryExporterHealthStatus struct {
	Destinations      map[string]*TelemetryExporterHealthStatus `json:"destinations,omitempty"`
	UnavailableReason string                                    `json:"unavailableReason,omitempty"`
	Replay            *telemetry.ExporterReplayHealthSnapshot   `json:"replay,omitempty"`
	Journal           *telemetry.ExporterDeliveryCounters       `json:"journal,omitempty"`
	Diagnostics       *telemetry.ExporterDeliveryCounters       `json:"diagnostics,omitempty"`
	Enabled           bool                                      `json:"enabled"`
	Mode              string                                    `json:"mode,omitempty"`
	EndpointHost      string                                    `json:"endpointHost,omitempty"`
	EndpointClass     string                                    `json:"endpointClass,omitempty"`
	Trace             TelemetryExporterSignalState              `json:"trace"`
	Metric            TelemetryExporterSignalState              `json:"metric"`
}

// TelemetryExporterSignalState reports one signal's current local delivery
// observation using bounded state and reason codes.
type TelemetryExporterSignalState struct {
	Configured              bool       `json:"configured"`
	State                   string     `json:"state"`
	LastSuccessAt           *time.Time `json:"lastSuccessAt,omitempty"`
	LastFailureAt           *time.Time `json:"lastFailureAt,omitempty"`
	LastFailureReason       string     `json:"lastFailureReason,omitempty"`
	ConsecutiveFailures     uint64     `json:"consecutiveFailures,omitempty"`
	LastTransitionAt        *time.Time `json:"lastTransitionAt,omitempty"`
	RecoveryTransitions     uint64     `json:"recoveryTransitions,omitempty"`
	FailureTransitions      uint64     `json:"failureTransitions,omitempty"`
	SuppressedFailureEvents uint64     `json:"suppressedFailureEvents,omitempty"`
}

// storageHealthStatus converts a localscheduler.StorageHealthStats snapshot
// into the read-service's status shape.
func storageHealthStatus(stats localscheduler.StorageHealthStats) *StorageHealthStatus {
	return &StorageHealthStatus{
		Tier:                 stats.Tier.String(),
		Path:                 stats.Path,
		FreeBytes:            stats.FreeBytes,
		TotalBytes:           stats.TotalBytes,
		WarningFloorBytes:    stats.WarningFloorBytes,
		WarningFloorPercent:  stats.WarningFloorPercent,
		CriticalFloorBytes:   stats.CriticalFloorBytes,
		CriticalFloorPercent: stats.CriticalFloorPercent,
		WarningFloorSource:   stats.WarningFloorSource,
		CriticalFloorSource:  stats.CriticalFloorSource,
		CriticalResumeBytes:  stats.CriticalResumeBytes,
		MeasuredAt:           stats.MeasuredAt,
		Error:                stats.Error,
	}
}

func telemetryExporterHealthStatus(snapshot func() telemetry.ExporterHealthSnapshot) *TelemetryExporterHealthStatus {
	if snapshot == nil {
		return nil
	}
	return telemetryExporterHealthSnapshotStatus(snapshot())
}

func telemetryExporterHealthSnapshotStatus(health telemetry.ExporterHealthSnapshot) *TelemetryExporterHealthStatus {
	status := &TelemetryExporterHealthStatus{
		UnavailableReason: health.UnavailableReason, Replay: health.Replay, Journal: health.Journal, Diagnostics: health.Diagnostics,
		Enabled:       health.Enabled,
		Mode:          health.Mode,
		EndpointHost:  health.EndpointHost,
		EndpointClass: health.EndpointClass,
		Trace:         telemetryExporterSignalState(health.Trace),
		Metric:        telemetryExporterSignalState(health.Metric),
	}
	if len(health.Destinations) > 0 {
		status.Destinations = make(map[string]*TelemetryExporterHealthStatus, len(health.Destinations))
	}
	for name, destination := range health.Destinations {
		status.Destinations[name] = telemetryExporterHealthSnapshotStatus(destination)
	}
	return status
}

func telemetryExporterSignalState(signal telemetry.ExporterSignalStatus) TelemetryExporterSignalState {
	return TelemetryExporterSignalState{
		Configured:              signal.Configured,
		State:                   signal.State,
		LastSuccessAt:           signal.LastSuccessAt,
		LastFailureAt:           signal.LastFailureAt,
		LastFailureReason:       signal.LastFailureReason,
		ConsecutiveFailures:     signal.ConsecutiveFailures,
		LastTransitionAt:        signal.LastTransitionAt,
		RecoveryTransitions:     signal.RecoveryTransitions,
		FailureTransitions:      signal.FailureTransitions,
		SuppressedFailureEvents: signal.SuppressedFailureEvents,
	}
}

// WorkerConfigDivergenceStatus is the last config-tree comparison reported by
// one worker. Older journals simply project an empty slice.
type WorkerConfigDivergenceStatus struct {
	Worker       string                              `json:"worker"`
	State        journal.WorkerConfigDivergenceState `json:"state"`
	WorkerDigest string                              `json:"workerDigest,omitempty"`
	DaemonDigest string                              `json:"daemonDigest,omitempty"`
	Reason       string                              `json:"reason,omitempty"`
	Message      string                              `json:"message"`
	At           time.Time                           `json:"at"`
}

// TelemetryRetentionStatus is the effective automatic telemetry-retention
// policy plus the latest successfully journaled evaluation of that policy.
type TelemetryRetentionStatus struct {
	Enabled        bool       `json:"enabled"`
	Window         string     `json:"window"`
	MaxRuns        int        `json:"maxRuns"`
	FirstEnable    string     `json:"firstEnable"`
	EnforceAt      *time.Time `json:"enforceAt,omitempty"`
	LastPassAt     *time.Time `json:"lastPassAt,omitempty"`
	LastPassMode   string     `json:"lastPassMode,omitempty"`
	CandidateCount int        `json:"candidateCount"`
}

// WorkflowRefusalStatus is one boot-refused workflow and its solver
// diagnostic.
type WorkflowRefusalStatus struct {
	Gaggle   string    `json:"gaggle,omitempty"`
	Workflow string    `json:"workflow"`
	Reason   string    `json:"reason"`
	At       time.Time `json:"at"`
}

// RefillOccupancyStatus summarizes desired occupancy state for one workflow.
type RefillOccupancyStatus struct {
	Gaggle            string `json:"gaggle"`
	Workflow          string `json:"workflow"`
	DesiredRuns       int32  `json:"desiredRuns"`
	ActiveRuns        int32  `json:"activeRuns"`
	AdmissionBlocked  bool   `json:"admissionBlocked"`
	BlockingCondition string `json:"blockingCondition,omitempty"`
}

// RetentionStatus exposes projection retention diagnostics for the portal.
type RetentionStatus struct {
	// Window is the configured retention window in days, or 0 for unbounded.
	Window int `json:"window"`
	// AgedOut is the cumulative number of runs aged out of the projection.
	AgedOut int `json:"agedOut"`
	// Passes is the total number of retention passes executed.
	Passes int `json:"passes"`
	// LastPassAt is the time of the most recent retention pass, if any.
	LastPassAt *time.Time `json:"lastPassAt,omitempty"`
}

// MaintenanceStatus is the bounded, canonical read model for a retention
// sweep. It contains counters, not per-candidate history or filesystem paths.
type MaintenanceStatus struct {
	Kind            string     `json:"kind"`
	State           string     `json:"state"`
	Trigger         string     `json:"trigger"`
	StartedAt       *time.Time `json:"startedAt,omitempty"`
	LastProgressAt  *time.Time `json:"lastProgressAt,omitempty"`
	CurrentPhase    string     `json:"currentPhase,omitempty"`
	Candidates      int        `json:"candidates"`
	Removed         int        `json:"removed"`
	Failures        int        `json:"failures"`
	LastCompletedAt *time.Time `json:"lastCompletedAt,omitempty"`
	LastResult      string     `json:"lastResult,omitempty"`
	ErrorSummary    string     `json:"errorSummary,omitempty"`
}

// DaemonRestartStatus correlates the latest daemon lifetime with runs selected
// for automatic recovery during that startup.
type DaemonRestartStatus struct {
	At           time.Time        `json:"at"`
	Reason       string           `json:"reason"`
	PID          int              `json:"pid,omitempty"`
	Version      string           `json:"version,omitempty"`
	Root         string           `json:"root,omitempty"`
	RunIDs       []string         `json:"runIds"`
	Replacements []RunReplacement `json:"replacements,omitempty"`
}

// RunReplacement identifies a failed pre-restart run and the post-restart run
// that claimed the same backlog item.
type RunReplacement struct {
	ItemID           string `json:"itemId"`
	FailedRunID      string `json:"failedRunId"`
	ReplacementRunID string `json:"replacementRunId"`
}

// WorkItemLookup reads the current provider state for a claimed item.
type WorkItemLookup func(context.Context, string, string) (providers.WorkItem, error)

// ListStatusRuns returns readable runs in display order. Individual malformed
// historical journals are omitted so status remains best-effort. When a read
// model is attached, scope and limit are pushed into its indexed query instead
// of being applied after an exhaustive projection read (#4863).
func (s *Local) ListStatusRuns(ctx context.Context, options StatusRunOptions) ([]RunSummary, error) {
	var (
		runs []RunSummary
		err  error
	)
	if s.readModelReads && s.sources.ReadModel != nil {
		runs, err = s.listStatusRunsFromReadModel(ctx, options)
	} else {
		runs, err = s.runSummaries(ctx, true)
	}
	if err != nil {
		return nil, err
	}
	if err := s.decorateRunLineage(ctx, runs); err != nil {
		return nil, err
	}
	s.decorateBlockerClears(ctx, runs)
	return runs, nil
}

type statusRunQuery struct {
	gaggle           string
	workflow         string
	phases           []journal.RunPhase
	residualWorkflow string
	residualPhases   map[journal.RunPhase]struct{}
}

func normalizeStatusRunQuery(options StatusRunOptions) statusRunQuery {
	query := statusRunQuery{gaggle: options.Gaggle, workflow: options.Workflow, phases: options.Phases}
	// The read model's closed indexed set does not contain workflow by itself
	// or gaggle+workflow+phase. Keep those predicates correct by paging an
	// indexed supported subset until the requested number of matches is found.
	switch {
	case query.workflow != "" && query.gaggle == "":
		query.residualWorkflow = query.workflow
		query.workflow = ""
	case query.workflow != "" && len(query.phases) > 0:
		query.residualPhases = make(map[journal.RunPhase]struct{}, len(query.phases))
		for _, phase := range query.phases {
			query.residualPhases[phase] = struct{}{}
		}
		query.phases = nil
	}
	if len(query.phases) == 0 {
		query.phases = []journal.RunPhase{""}
	}
	return query
}

func (s *Local) listStatusRunsFromReadModel(ctx context.Context, options StatusRunOptions) ([]RunSummary, error) {
	observedAt := s.now()
	query := normalizeStatusRunQuery(options)
	out := make([]RunSummary, 0, options.Limit)
	for _, phase := range query.phases {
		var (
			cursor     readmodel.ListCursor
			phaseCount int
		)
		for {
			pageLimit := options.Limit
			if pageLimit > 0 {
				pageLimit -= phaseCount
			}
			if pageLimit > 200 || pageLimit == 0 && options.Limit > 0 {
				pageLimit = 200
			}
			page, err := s.sources.ReadModel.ListRuns(ctx, readmodel.ListOptions{
				Gaggle: query.gaggle, Workflow: query.workflow, Phase: phase,
				Limit: pageLimit, Cursor: cursor, IncludeNoWork: true,
			})
			if err != nil {
				return nil, err
			}
			for _, row := range page.Runs {
				if query.residualWorkflow != "" && row.Workflow != query.residualWorkflow {
					continue
				}
				if len(query.residualPhases) > 0 {
					if _, ok := query.residualPhases[row.Phase]; !ok {
						continue
					}
				}
				out = append(out, summaryFromReadModel(row, observedAt))
				phaseCount++
			}
			if !page.HasMore || options.Limit > 0 && phaseCount >= options.Limit {
				break
			}
			cursor = page.Next
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].StartedAt.Equal(out[j].StartedAt) {
			return out[i].ID < out[j].ID
		}
		return out[i].StartedAt.After(out[j].StartedAt)
	})
	if options.Limit > 0 && len(out) > options.Limit {
		out = out[:options.Limit]
	}
	if err := s.decorateOperatorClaims(ctx, out, observedAt); err != nil {
		return nil, err
	}
	return out, nil
}

// StatusFleetFacts returns exact active counts, the latest ten terminal
// outcomes, and the complete leading infra-failure streak for each configured
// workflow. Work is independent of unrelated run history; an unusually long
// current failure streak is necessarily read in full so its reported length
// remains exact.
func (s *Local) StatusFleetFacts(ctx context.Context) ([]StatusFleetFact, error) {
	if !s.readModelReads || s.sources.ReadModel == nil {
		return nil, ErrReadModelUnavailable
	}
	activeRows, err := s.sources.ReadModel.ActiveRunCounts(ctx)
	if err != nil {
		return nil, err
	}
	active := make(map[string]int, len(activeRows))
	for _, row := range activeRows {
		active[row.Gaggle+"\x00"+row.Workflow] = row.Count
	}
	definitions := s.definitions.Load().set.Workflows
	seen := make(map[string]bool)
	facts := make([]StatusFleetFact, 0, len(definitions))
	for _, definition := range definitions {
		key := definition.Spec.Gaggle + "\x00" + definition.Name
		if seen[key] {
			continue
		}
		seen[key] = true
		fact := StatusFleetFact{Gaggle: definition.Spec.Gaggle, Workflow: definition.Name, ActiveRuns: active[key]}
		var cursor readmodel.ListCursor
		breakerSeen := false
		for {
			page, err := s.sources.ReadModel.ListRuns(ctx, readmodel.ListOptions{
				Gaggle: definition.Spec.Gaggle, Workflow: definition.Name,
				Limit: 200, Cursor: cursor, IncludeNoWork: true, OrderBy: readmodel.OrderLastActivity,
			})
			if err != nil {
				return nil, err
			}
			for _, row := range page.Runs {
				if !row.Terminal {
					continue
				}
				summary := summaryFromReadModel(row, s.now())
				fact.TerminalRuns = append(fact.TerminalRuns, summary)
				if !statusInfraFailure(summary) {
					breakerSeen = true
				}
				if len(fact.TerminalRuns) >= 10 && breakerSeen {
					break
				}
			}
			if len(fact.TerminalRuns) >= 10 && breakerSeen || !page.HasMore {
				break
			}
			cursor = page.Next
		}
		facts = append(facts, fact)
	}
	return facts, nil
}

func statusInfraFailure(run RunSummary) bool {
	return run.Phase == journal.PhaseFailed && run.Operator.LatestError != nil &&
		telemetry.ClassifyError(run.Operator.LatestError.Code).InfraFault()
}

func (s *Local) decorateOperatorClaims(ctx context.Context, runs []RunSummary, now time.Time) error {
	ledger, err := s.claimView(ctx)
	claimsUnavailable := errors.Is(err, ErrUnavailable)
	if err != nil && !claimsUnavailable {
		return fmt.Errorf("read claim leases for status: %w", err)
	}
	for i := range runs {
		if runs[i].Phase == journal.PhaseRunning &&
			runs[i].Operator.HeartbeatAgeMillis != nil {
			runs[i].Operator.Liveness = "recent"
			if s.sources.LivenessTimeout > 0 &&
				*runs[i].Operator.HeartbeatAgeMillis > s.sources.LivenessTimeout.Milliseconds() {
				runs[i].Operator.Liveness = "stale"
				runs[i].Operator.addBlocker(OperatorBlocker{
					Code: BlockerCodeHeartbeatStale, Source: BlockerSourceHeartbeat,
					Message: "stage heartbeat is stale", ObservedAt: runs[i].Operator.LastHeartbeatAt,
				}, now)
			}
		}
		if claimsUnavailable {
			// No ledger to project: say so on every run rather than imply
			// that none of them holds a claim.
			runs[i].Operator.Claim.LeaseStatus = "unavailable"
			continue
		}
		claimItemID := projectClaimLease(&runs[i], ledger.ForRunAll(runs[i].ID), ledger.HistoryForRun(runs[i].ID), now)
		s.verifyProviderClaimMarker(ctx, &runs[i], claimItemID, now)
	}
	return nil
}

// projectClaimLease records the run's lease status and returns the item ID
// the lease names: the live (or expired) lease, else the most recently
// released one, else "" when the run never held a claim. A run can hold
// several leases (a work item plus its decomposition-target lease, a PR plus
// its merge lock); a work-item lease is preferred, since it is the one with a
// provider claim marker.
func projectClaimLease(run *RunSummary, active, history []localscheduler.ClaimEntry, now time.Time) string {
	if len(active) > 0 {
		entry := preferWorkItemLease(active)
		expires := entry.ExpiresAt
		run.Operator.Claim.ExpiresAt = &expires
		if entry.ExpiresAt.After(now) {
			run.Operator.Claim.LeaseStatus = "active"
		} else {
			run.Operator.Claim.LeaseStatus = "expired"
		}
		if run.Operator.Issue == nil {
			run.Operator.Issue = &OperatorIssue{Number: entry.ItemID}
		}
		return entry.ItemID
	}
	if len(history) == 0 {
		return ""
	}
	run.Operator.Claim.LeaseStatus = "released"
	return latestReleasedLease(history).ItemID
}

// preferWorkItemLease returns the first work-item lease, else the first lease.
func preferWorkItemLease(entries []localscheduler.ClaimEntry) localscheduler.ClaimEntry {
	for _, entry := range entries {
		if localscheduler.IsWorkItemClaimKey(entry.ItemID) {
			return entry
		}
	}
	return entries[0]
}

// latestReleasedLease returns the most recently ended work-item lease, else
// the most recently ended lease of any kind.
func latestReleasedLease(history []localscheduler.ClaimEntry) localscheduler.ClaimEntry {
	latest := history[0]
	latestWorkItem := localscheduler.IsWorkItemClaimKey(latest.ItemID)
	for _, entry := range history[1:] {
		workItem := localscheduler.IsWorkItemClaimKey(entry.ItemID)
		newer := claimEntryEndedAt(entry).After(claimEntryEndedAt(latest))
		if (workItem && !latestWorkItem) || (workItem == latestWorkItem && newer) {
			latest, latestWorkItem = entry, workItem
		}
	}
	return latest
}

// claimEntryEndedAt orders released claim history: the release time when
// recorded, else the latest grant.
func claimEntryEndedAt(entry localscheduler.ClaimEntry) time.Time {
	if entry.ReleasedAt != nil {
		return *entry.ReleasedAt
	}
	return entry.LastGrantedAt()
}

// verifyProviderClaimMarker compares a run's claim lease with the provider's
// claim marker on the item the lease names (claimItemID), falling back to the
// run's linked issue only when the run never held a lease.
//
// The lease, not the display issue, decides what is verified: a merge-review
// run holding "pr/536" can carry a real linked-issue number from its own
// post-merge ref.touched events, and comparing the PR lease against that
// issue's claimed label manufactured drift blockers. Such a run is therefore
// not decorated with the linked issue's labels either.
//
// A ledger-only lease (a PR claim "pr/<n>", an advisory review, a
// decomposition target, a merge lock — localscheduler.IsWorkItemClaimKey) has
// no provider claim marker by contract and its key is not a work-item id, so
// it is reported as not-applicable without a provider lookup. Resolving it
// through the work-item API failed on every provider (ADO rejects the
// non-numeric id; GitHub 404s) and surfaced as a spurious "claim marker
// verification unavailable" diagnostic (#6798).
func (s *Local) verifyProviderClaimMarker(ctx context.Context, run *RunSummary, claimItemID string, now time.Time) {
	issueNumber := ""
	if run.Operator.Issue != nil {
		issueNumber = run.Operator.Issue.Number
	}
	itemID := claimItemID
	if itemID == "" {
		// No lease. A backlog worker's display number is its trigger ref —
		// the workflow name — until its claim stage records the item, and
		// there is nothing claimed to verify yet.
		if issueNumber == "" || issueNumber == run.Workflow {
			return
		}
		itemID = issueNumber
	}
	if !localscheduler.IsWorkItemClaimKey(itemID) {
		run.Operator.Claim.ProviderMarker = "not-applicable"
		return
	}
	if s.sources.WorkItemLookup == nil ||
		(run.Phase != journal.PhaseRunning &&
			run.Phase != journal.PhaseFailed &&
			run.Phase != journal.PhaseEscalated) {
		return
	}
	item, err := s.sources.WorkItemLookup(ctx, run.Gaggle, itemID)
	if err != nil {
		limitation := "provider work item lookup unavailable: " + err.Error()
		if run.Phase == journal.PhaseRunning {
			// The reader could not verify the marker; the run itself is
			// unaffected. This belongs to the diagnostics-limitations
			// channel, never to the run's blockers (#3346) — a
			// credential-less `goobers status` reported two healthy runs as
			// blocked and nearly triggered an investigation into them.
			run.Operator.Claim.ProviderMarker = "unavailable"
			limitation = "provider claim marker verification unavailable: " + err.Error()
		}
		run.Operator.DiagnosticsLimitations = append(run.Operator.DiagnosticsLimitations, limitation)
		return
	}
	// Decorate the displayed issue only when it is the item just read.
	if issueNumber == itemID {
		if run.Operator.Issue.Title == "" {
			run.Operator.Issue.Title = item.Title
		}
		run.Operator.Issue.Labels = append([]string(nil), item.Labels...)
	}
	if run.Phase != journal.PhaseRunning {
		return
	}
	reconcileProviderClaimMarker(run, item.HasLabel(providers.LabelClaimed), now)
}

// reconcileProviderClaimMarker classifies a running run's verified provider
// marker against its lease, recording observed drift as a run blocker.
func reconcileProviderClaimMarker(run *RunSummary, markerPresent bool, now time.Time) {
	active := run.Operator.Claim.LeaseStatus == "active"
	switch {
	case !active && markerPresent:
		run.Operator.Claim.ProviderMarker = "drift"
		run.Operator.addBlocker(OperatorBlocker{
			Code: BlockerCodeClaimMarkerDrift, Source: BlockerSourceClaim,
			Message: "provider claim marker exists without an active lease", ObservedAt: &now,
		}, now)
	case active && !markerPresent:
		run.Operator.Claim.ProviderMarker = "drift"
		run.Operator.addBlocker(OperatorBlocker{
			Code: BlockerCodeClaimMarkerDrift, Source: BlockerSourceClaim,
			Message: "active claim lease has no provider marker", ObservedAt: &now,
		}, now)
	case active:
		run.Operator.Claim.ProviderMarker = "verified"
	default:
		run.Operator.Claim.ProviderMarker = "not-present"
	}
}

// TimeToFirstPR merges the retained lifetime milestone with the successful-init
// instance event. Small histories can reconstruct a missing PR milestone;
// larger histories remain unavailable rather than scanning without a bound.
func (s *Local) TimeToFirstPR(ctx context.Context) (telemetry.TimeToFirstPRMetric, error) {
	initCompletedAt, firstPROpenAt, err := s.timeToFirstPRMilestones(ctx)
	if err != nil {
		return telemetry.TimeToFirstPRMetric{}, err
	}
	projected, err := s.instanceLog.snapshot(ctx, s.sources.Layout.SchedulerDir())
	if err != nil {
		return telemetry.TimeToFirstPRMetric{}, fmt.Errorf("read instance journal for time to first PR: %w", err)
	}
	if journaled := projected.initCompletedAt; !journaled.IsZero() &&
		(initCompletedAt.IsZero() || journaled.Before(initCompletedAt)) {
		initCompletedAt = journaled
	}
	if initCompletedAt.IsZero() ||
		(!firstPROpenAt.IsZero() && firstPROpenAt.Before(initCompletedAt)) {
		firstPROpenAt = time.Time{}
	}
	// #4249: once the persisted rollup already names a firstPROpenAt after
	// init completed, re-deriving it from a full journal walk on every call
	// cannot improve on it — only match it, at O(all runs) cost instead of
	// O(1). upsertTimeToFirstPR (internal/telemetry/rollup/onboarding.go)
	// only ever narrows this value toward the EARLIEST ref.touched "open"
	// event it has ingested, and ingestion runs for every run as its outcome
	// becomes known (resumeInterruptedRunsWithRunners's own doc comment), so
	// a later-starting run can only ever find a LATER open event, never an
	// earlier one — the milestone this loop looks for is monotonic once set.
	// Without an init anchor, no historical PR can establish a valid interval.
	if initCompletedAt.IsZero() || !firstPROpenAt.IsZero() {
		return telemetry.NewTimeToFirstPRMetric(initCompletedAt, firstPROpenAt), nil
	}
	runIDs, err := s.RunIDs(ctx)
	if err != nil {
		return telemetry.TimeToFirstPRMetric{}, err
	}
	if len(runIDs) > firstPRJournalFallbackLimit {
		return telemetry.TimeToFirstPRMetric{}, fmt.Errorf(
			"%w: first PR milestone is not recorded; historical fallback is limited to %d runs",
			ErrUnavailable, firstPRJournalFallbackLimit,
		)
	}
	firstPROpenAt, err = s.earliestPROpen(ctx, runIDs, initCompletedAt)
	if err != nil {
		return telemetry.TimeToFirstPRMetric{}, err
	}
	return telemetry.NewTimeToFirstPRMetric(initCompletedAt, firstPROpenAt), nil
}

func (s *Local) timeToFirstPRMilestones(ctx context.Context) (time.Time, time.Time, error) {
	var initCompletedAt, firstPROpenAt time.Time
	if s.sources.Telemetry == nil {
		return initCompletedAt, firstPROpenAt, nil
	}
	persisted, err := s.sources.Telemetry.TimeToFirstPR(ctx)
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	if persisted.InitCompletedAt != nil {
		initCompletedAt = *persisted.InitCompletedAt
	}
	if persisted.FirstPROpenAt != nil {
		firstPROpenAt = *persisted.FirstPROpenAt
	}
	return initCompletedAt, firstPROpenAt, nil
}

func (s *Local) earliestPROpen(ctx context.Context, runIDs []string, initCompletedAt time.Time) (time.Time, error) {
	var firstPROpenAt time.Time
	for _, runID := range runIDs {
		if err := ctx.Err(); err != nil {
			return time.Time{}, err
		}
		run, err := s.openRun(ctx, runID)
		if err != nil {
			return time.Time{}, fmt.Errorf(
				"read run %q for time to first PR: %w",
				runID,
				err,
			)
		}
		for _, record := range run.records {
			event := record.Event
			operation, _ := event.Runner["operation"].(string)
			if event.Type != journal.EventRefTouched ||
				event.ExternalRef == nil ||
				event.ExternalRef.Kind != "pr" ||
				operation != "open" ||
				event.Time.IsZero() {
				continue
			}
			if initCompletedAt.IsZero() || event.Time.Before(initCompletedAt) {
				continue
			}
			if firstPROpenAt.IsZero() || event.Time.Before(firstPROpenAt) {
				firstPROpenAt = event.Time
			}
		}
	}
	return firstPROpenAt, nil
}

// SchedulerStatus returns the current scheduler status recorded in the
// instance journal.
func (s *Local) SchedulerStatus(ctx context.Context) (SchedulerStatus, error) {
	if err := ctx.Err(); err != nil {
		return SchedulerStatus{}, err
	}
	projected, err := s.instanceLog.snapshot(ctx, s.sources.Layout.SchedulerDir())
	if err != nil {
		return SchedulerStatus{}, err
	}
	resetAt := projected.providerQuotaResumeAt
	restart := projected.restart
	refillBlocked := projected.refillBlocked
	if restart != nil {
		restart.Replacements, err = s.restartReplacements(ctx, restart.At)
		if err != nil {
			return SchedulerStatus{}, err
		}
	}
	status := SchedulerStatus{ClusterChecks: clustercheck.Snapshot(projected.clusterChecks, s.now()), SelfExecution: s.sources.Config.SelfExecutionStats(), ProviderQuotaResumeAt: resetAt, DaemonRestart: restart, ConfigReloadRejection: projected.configReloadRejection}
	if s.sources.InstanceLogStats != nil {
		stats := s.sources.InstanceLogStats()
		status.JournalHealth = &JournalHealthStatus{AppendsDropped: stats.AppendsDropped}
	}
	if s.sources.StorageHealthStats != nil {
		status.StorageHealth = storageHealthStatus(s.sources.StorageHealthStats())
	}
	status.TelemetryExporterHealth = telemetryExporterHealthStatus(s.sources.TelemetryExporterHealthStats)
	status.TelemetryIngest = telemetryIngestStatus(ctx, s.sources.Telemetry)
	for _, worker := range projected.workerDivergenceOrder {
		status.WorkerConfigDivergence = append(status.WorkerConfigDivergence, projected.workerDivergence[worker])
	}
	if s.sources.Config != nil {
		status.IsolationMandates = s.sources.Config.PlacementInventory("").ClassMandates
		status.TelemetryRetention = telemetryRetentionStatus(s.sources.Config, projected.telemetryRetention)
	}
	for _, key := range projected.engineFallbacks.order {
		status.EngineFallbacks = append(status.EngineFallbacks, projected.engineFallbacks.items[key])
	}
	for _, key := range projected.refusalOrder {
		status.RefusedWorkflows = append(status.RefusedWorkflows, projected.refusals[key])
	}
	activeCounts, err := s.activeRunCounts(ctx)
	if err != nil {
		return SchedulerStatus{}, err
	}
	definitions := s.definitions.Load().inventory.definitions
	status.StageServiceAccounts = stageServiceAccounts(definitions.Gaggles)
	status.RefillOccupancy = workflowRefillOccupancy(
		definitions.Workflows,
		activeCounts,
		refillBlocked,
	)

	// Retention diagnostics: expose the effective policy and live loop counters.
	if s.sources.Config != nil {
		retention := RetentionStatus{
			Window: s.sources.Config.ProjectionFullFidelityRetentionDays(),
		}
		if s.sources.RetentionStats != nil {
			stats := s.sources.RetentionStats()
			retention.AgedOut = stats.AgedOut
			retention.Passes = stats.Passes
			if !stats.LastPassAt.IsZero() {
				at := stats.LastPassAt
				retention.LastPassAt = &at
			}
		}
		status.Retention = &retention
	}
	if s.sources.RetentionStats != nil {
		status.Maintenance = maintenanceStatus(s.sources.RetentionStats())
	}
	return status, nil
}

func telemetryRetentionStatus(config *instance.Config, latest *TelemetryRetentionStatus) *TelemetryRetentionStatus {
	if config == nil {
		return nil
	}
	retentionConfig := instance.TelemetryRetentionConfig{}
	if config.Telemetry.Retention != nil {
		retentionConfig = *config.Telemetry.Retention
	}
	window, err := retentionConfig.WindowDuration()
	if err != nil {
		return nil // validated configs cannot reach this path
	}
	status := TelemetryRetentionStatus{
		Enabled:     retentionConfig.EnabledEffective(),
		Window:      formatTelemetryRetentionWindow(window),
		MaxRuns:     retentionConfig.MaxRunLimit(),
		FirstEnable: retentionConfig.FirstEnable,
	}
	if status.FirstEnable == "" {
		status.FirstEnable = "gracePeriod"
	}
	if latest != nil {
		if status.Enabled {
			status.EnforceAt = latest.EnforceAt
		}
		status.LastPassAt = latest.LastPassAt
		status.LastPassMode = latest.LastPassMode
		status.CandidateCount = latest.CandidateCount
	}
	return &status
}

func formatTelemetryRetentionWindow(window time.Duration) string {
	if window%(24*time.Hour) == 0 {
		return fmt.Sprintf("%dd", window/(24*time.Hour))
	}
	return window.String()
}

func workflowRefillOccupancy(
	definitions []apiv1.Workflow,
	activeCounts map[localscheduler.WorkflowIdentity]int,
	refillBlocked map[localscheduler.WorkflowIdentity]string,
) []RefillOccupancyStatus {
	refill := make([]RefillOccupancyStatus, 0)
	for _, def := range definitions {
		desired := def.Spec.Readiness.DesiredConcurrentRuns
		if desired <= 0 {
			continue
		}
		identity := localscheduler.WorkflowIdentity{Gaggle: def.Spec.Gaggle, Workflow: def.Name}
		occupancy := RefillOccupancyStatus{
			Gaggle:      def.Spec.Gaggle,
			Workflow:    def.Name,
			DesiredRuns: desired,
			ActiveRuns:  int32(activeCounts[identity]),
		}
		if occupancy.ActiveRuns < occupancy.DesiredRuns {
			if blocking, ok := refillBlocked[identity]; ok {
				occupancy.AdmissionBlocked = true
				occupancy.BlockingCondition = blocking
			}
		}
		refill = append(refill, occupancy)
	}
	sort.Slice(refill, func(i, j int) bool {
		if refill[i].Gaggle == refill[j].Gaggle {
			return refill[i].Workflow < refill[j].Workflow
		}
		return refill[i].Gaggle < refill[j].Gaggle
	})
	return refill
}

func maintenanceStatus(stats readmodel.RetentionStats) *MaintenanceStatus {
	status := &MaintenanceStatus{
		Kind:         stats.Kind,
		State:        stats.State,
		Trigger:      stats.Trigger,
		CurrentPhase: stats.CurrentPhase,
		Candidates:   stats.Candidates,
		Removed:      stats.Removed,
		Failures:     stats.Failed,
		LastResult:   stats.LastResult,
		ErrorSummary: stats.LastError,
	}
	if !stats.StartedAt.IsZero() {
		value := stats.StartedAt
		status.StartedAt = &value
	}
	if !stats.LastProgressAt.IsZero() {
		value := stats.LastProgressAt
		status.LastProgressAt = &value
	}
	if !stats.LastCompletedAt.IsZero() {
		value := stats.LastCompletedAt
		status.LastCompletedAt = &value
	}
	return status
}

type restartRun struct {
	id                   string
	itemID               string
	startedAt            time.Time
	failedAt             time.Time
	interruptedByRestart bool
	isReplaced           bool
}

func (s *Local) restartReplacements(ctx context.Context, restartedAt time.Time) ([]RunReplacement, error) {
	runIDs, err := s.RunIDs(ctx)
	if err != nil {
		return nil, fmt.Errorf("list runs for restart replacements: %w", err)
	}
	var failed, replacements []restartRun
	for _, runID := range runIDs {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		candidate, ok := s.restartRunCandidate(ctx, runID, restartedAt)
		if !ok {
			continue
		}
		if !candidate.failedAt.IsZero() &&
			candidate.startedAt.Before(restartedAt) &&
			candidate.interruptedByRestart {
			failed = append(failed, candidate)
		}
		if !candidate.startedAt.Before(restartedAt) {
			replacements = append(replacements, candidate)
		}
	}
	sort.Slice(replacements, func(i, j int) bool {
		return replacements[i].startedAt.Before(replacements[j].startedAt)
	})
	result := matchRestartReplacements(failed, replacements)
	sort.Slice(result, func(i, j int) bool {
		if result[i].ItemID == result[j].ItemID {
			return result[i].FailedRunID < result[j].FailedRunID
		}
		return result[i].ItemID < result[j].ItemID
	})
	return result, nil
}

func (s *Local) restartRunCandidate(ctx context.Context, runID string, restartedAt time.Time) (restartRun, bool) {
	run, err := s.openRun(ctx, runID)
	if err != nil || run.identity.Trigger.Kind != journal.TriggerItem || run.identity.Trigger.Ref == "" {
		return restartRun{}, false
	}
	candidate := restartRun{id: runID, itemID: run.identity.Trigger.Ref, startedAt: run.identity.StartedAt}
	var daemonRecovery, interruptionPending bool
	for _, record := range run.records {
		event := record.Event
		if event.Type == journal.EventRunnerAnnotation &&
			runnerString(event.Runner, "kind") == journal.RunnerAnnotationRunRecovery &&
			runnerString(event.Runner, "reason") == "daemon_restart" &&
			!event.Time.Before(restartedAt) {
			daemonRecovery = true
		}
		if event.Type == journal.EventStageFinished {
			interrupted, _ := event.Runner["interruptedAttempt"].(bool)
			interruptionPending = interrupted && event.Error != nil &&
				event.Error.Code == "interrupted" && daemonRecovery
		}
		if event.Type == journal.EventStageStarted && interruptionPending {
			interruptionPending = false
		}
		if event.Type == journal.EventRunFinished && event.Status == string(journal.PhaseFailed) &&
			!event.Time.Before(restartedAt) {
			candidate.failedAt = event.Time
			candidate.interruptedByRestart = interruptionPending
		}
	}
	return candidate, true
}

func matchRestartReplacements(failed, replacements []restartRun) []RunReplacement {
	var result []RunReplacement
	for _, old := range failed {
		for i := range replacements {
			replacement := &replacements[i]
			if replacement.isReplaced ||
				replacement.itemID != old.itemID ||
				replacement.startedAt.Before(old.failedAt) {
				continue
			}
			result = append(result, RunReplacement{
				ItemID:           old.itemID,
				FailedRunID:      old.id,
				ReplacementRunID: replacement.id,
			})
			replacement.isReplaced = true
			break
		}
	}
	return result
}

func runnerString(values map[string]any, key string) string {
	value, _ := values[key].(string)
	return value
}

func runnerInt(values map[string]any, key string) int {
	value, _ := values[key].(float64)
	return int(value)
}

func parseProviderQuotaResumeTime(reason string) (time.Time, bool) {
	if !strings.HasPrefix(reason, providerQuotaResumePrefix) {
		return time.Time{}, false
	}
	resetAt, err := time.Parse(time.RFC3339, strings.TrimPrefix(reason, providerQuotaResumePrefix))
	if err != nil {
		return time.Time{}, false
	}
	return resetAt, true
}

func stageServiceAccounts(gaggles []apiv1.Gaggle) map[string]string {
	accounts := make(map[string]string, len(gaggles))
	for _, gaggle := range gaggles {
		accounts[gaggle.Name] = gaggle.Spec.Isolation.EffectiveServiceAccount()
	}
	return accounts
}
