# `goobers` CLI reference

<!-- Generated from the command registry (cmd/goobers/runtime_capabilities.go) by `make docs`. Do not edit by hand; edits are overwritten and the CI drift guard will fail. -->

`goobers` is the Goobers command-line interface. This reference is generated from the CLI command registry, so it always matches the shipped binary.

## Core commands

| Command | Description |
| --- | --- |
| [`goobers completion`](#goobers-completion) | generate a shell completion script |
| [`goobers connect`](#goobers-connect) | connect an instance to your own GitHub or Azure DevOps repository |
| [`goobers cost`](#goobers-cost) | show bounded cost attribution by pull request or issue |
| [`goobers dashboard`](#goobers-dashboard) | serve and open the local operations portal |
| [`goobers down`](#goobers-down) | request a live daemon's graceful drain-shutdown from a separate terminal |
| [`goobers escalations`](#goobers-escalations) | list escalated runs newest first |
| [`goobers examples`](#goobers-examples) | browse canonical workflow examples embedded in the binary |
| [`goobers help`](#goobers-help) | show command or concept help |
| [`goobers init`](#goobers-init) | scaffold an instance root |
| [`goobers run`](#goobers-run) | trigger a run manually; --force bypasses cadence budgets |
| [`goobers scaffold`](#goobers-scaffold) | scaffold a goober, workflow, or gaggle |
| [`goobers service`](#goobers-service) | install and manage the platform-supervised daemon |
| [`goobers signal`](#goobers-signal) | fire an external signal to subscribed workflows |
| [`goobers stats`](#goobers-stats) | show the instance lifetime summary card |
| [`goobers status`](#goobers-status) | validate config, show warnings, list runs, report daemon health, or list live agentic stages |
| [`goobers trace`](#goobers-trace) | show a run's journal events or review verdicts, follow a live run, or show transcripts |
| [`goobers up`](#goobers-up) | run the daemon (scheduler + runner + loopback HTTP API) |
| [`goobers validate`](#goobers-validate) | validate an instance or checked-in config source tree |
| [`goobers version`](#goobers-version) | print build version, commit, and date (--json for structured output) |
| [`goobers workflow`](#goobers-workflow) | inspect workflows and validate child proposals |
| [`goobers workflow child-admission`](#goobers-workflow-child-admission) | Labs: review children held for human admission approval |
| [`goobers workflow clusters`](#goobers-workflow-clusters) | Labs: cluster workflows by structural shape or run behavior |
| [`goobers workflow show`](#goobers-workflow-show) | show a workflow as a text DAG |
| [`goobers workflow validate-child`](#goobers-workflow-validate-child) | validate a child proposal against its configured parent |

## Advanced operator commands

Less-common commands for configuration, maintenance, and diagnostics.

| Command | Description |
| --- | --- |
| [`goobers advisory-pr-reset`](#goobers-advisory-pr-reset) | clear one private advisory disposition by explicit operator action |
| [`goobers agent-kit`](#goobers-agent-kit) | install, inspect, or update the release-matched agent toolkit |
| [`goobers agent-kit check`](#goobers-agent-kit-check) | report agent toolkit version and drift |
| [`goobers agent-kit install`](#goobers-agent-kit-install) | install the release-matched agent toolkit |
| [`goobers agent-kit update`](#goobers-agent-kit-update) | review or explicitly apply an agent toolkit update |
| [`goobers apply`](#goobers-apply) | reconcile a live daemon's workflow definitions now |
| [`goobers approve`](#goobers-approve) | approve a paused or escalated gate |
| [`goobers blocked`](#goobers-blocked) | inspect and clear the learned blocked-item ledger |
| [`goobers blocked clear`](#goobers-blocked-clear) | safely remove one blocked-item record, under claims.lock |
| [`goobers blocked list`](#goobers-blocked-list) | print the learned blocked-item ledger (scheduler/blocked.json) |
| [`goobers claims`](#goobers-claims) | inspect and force-release claim leases |
| [`goobers claims active`](#goobers-claims-active) | print what is actively claimed now: item, workflow, run, holder, and age |
| [`goobers claims list`](#goobers-claims-list) | print current claim leases, optionally only expired leases |
| [`goobers claims release`](#goobers-claims-release) | force-release a claim through the live daemon or claims.lock |
| [`goobers completion bash`](#goobers-completion-bash) | generate a bash completion script |
| [`goobers completion fish`](#goobers-completion-fish) | generate a fish completion script |
| [`goobers completion powershell`](#goobers-completion-powershell) | generate a PowerShell completion script |
| [`goobers completion zsh`](#goobers-completion-zsh) | generate a zsh completion script |
| [`goobers config`](#goobers-config) | inspect, materialize, and compare instance configuration |
| [`goobers config diff`](#goobers-config-diff) | compare active workflows with canonical definitions |
| [`goobers config materialize`](#goobers-config-materialize) | apply the recorded checked-in source to the runtime instance |
| [`goobers config show`](#goobers-config-show) | render the effective instance config (secrets redacted) |
| [`goobers config templates`](#goobers-config-templates) | manage tracked gaggle templates |
| [`goobers config templates backprop`](#goobers-config-templates-backprop) | persist runtime edits into the user's config checkout |
| [`goobers config templates check`](#goobers-config-templates-check) | check tracked templates without applying updates |
| [`goobers config templates import`](#goobers-config-templates-import) | import an opt-in tracked gaggle template |
| [`goobers config templates status`](#goobers-config-templates-status) | show cached template update availability |
| [`goobers config templates update`](#goobers-config-templates-update) | merge template changes into the user's config source |
| [`goobers config-seed`](#goobers-config-seed) | seed a private worker instance from a rendered configuration mirror |
| [`goobers diagnostics`](#goobers-diagnostics) | collect redacted support evidence or classify one run |
| [`goobers diagnostics bundle`](#goobers-diagnostics-bundle) | write a portable, redacted support bundle |
| [`goobers diagnostics triage`](#goobers-diagnostics-triage) | classify one run before filing a Goobers defect |
| [`goobers doctor`](#goobers-doctor) | preflight a Kubernetes cluster, repository forge policy, or Windows antivirus exclusions |
| [`goobers e2e`](#goobers-e2e) | check the Goobernetes distributed e2e proof harness's assertions against a recorded run |
| [`goobers e2e kill-inject`](#goobers-e2e-kill-inject) | perform one live S6 kill-matrix cell (pod-kill) against a real cluster |
| [`goobers e2e verify`](#goobers-e2e-verify) | verify the Goobernetes S1-S9 e2e proof harness against one completed run's recorded data |
| [`goobers escalations resolve`](#goobers-escalations-resolve) | resolve an escalated run through the daemon's HITL plane |
| [`goobers escalations show`](#goobers-escalations-show) | show escalation cause, verdict, and per-stage artifact timeline |
| [`goobers examples list`](#goobers-examples-list) | list canonical embedded workflow examples |
| [`goobers examples show`](#goobers-examples-show) | print a canonical embedded workflow example |
| [`goobers explain`](#goobers-explain) | project field facts from an embedded JSON Schema |
| [`goobers features`](#goobers-features) | list the workflow-DSL features this build supports |
| [`goobers fix`](#goobers-fix) | mechanically migrate workflows to a target dslVersion, one step at a time (DVL-6) |
| [`goobers fleet`](#goobers-fleet) | associate this instance with a Fleet service (experimental; superseded) |
| [`goobers fleet join`](#goobers-fleet-join) | discover and enroll this instance with a Fleet service (experimental; superseded) |
| [`goobers fleet leave`](#goobers-fleet-leave) | remove this instance's Fleet association and protected secrets (experimental; superseded) |
| [`goobers fleet status`](#goobers-fleet-status) | show durable Fleet registration and connection state (experimental; superseded) |
| [`goobers gaggle`](#goobers-gaggle) | export or import sanitized portable gaggle bundles |
| [`goobers gaggle export`](#goobers-gaggle-export) | export a sanitized portable gaggle bundle |
| [`goobers gaggle import`](#goobers-gaggle-import) | atomically create a gaggle from a validated bundle |
| [`goobers harness`](#goobers-harness) | inspect or manage harness lifecycle operations |
| [`goobers harness auth`](#goobers-harness-auth) | inspect or manage harness authentication |
| [`goobers harness auth copilot`](#goobers-harness-auth-copilot) | inspect or manage Copilot harness authentication |
| [`goobers harness auth copilot login`](#goobers-harness-auth-copilot-login) | delegate to the native Copilot login flow |
| [`goobers harness auth copilot logout`](#goobers-harness-auth-copilot-logout) | report whether native Copilot logout is supported |
| [`goobers harness auth copilot status`](#goobers-harness-auth-copilot-status) | report Copilot harness authentication without exposing credentials |
| [`goobers journal`](#goobers-journal) | the one sanctioned edit to the append-only journal |
| [`goobers journal redact`](#goobers-journal-redact) | remove a leaked secret from a stored blob (SEC-041) |
| [`goobers labs`](#goobers-labs) | Labs: experimental, advisory reports |
| [`goobers labs fluid-ui`](#goobers-labs-fluid-ui) | Labs: Fluid UI customization reports |
| [`goobers labs fluid-ui report`](#goobers-labs-fluid-ui-report) | Labs: rank Fluid UI customization shapes as advisory promotion candidates |
| [`goobers lint`](#goobers-lint) | lint config via the single authoritative validation engine (alias for validate) |
| [`goobers netpol-render`](#goobers-netpol-render) | render per-runner-class NetworkPolicy reference manifests from the runners: inventory |
| [`goobers onboarding`](#goobers-onboarding) | run non-interactive onboarding actions |
| [`goobers onboarding stub-agent-instructions`](#goobers-onboarding-stub-agent-instructions) | install agent-instruction assets into a config source |
| [`goobers onboarding stub-sample`](#goobers-onboarding-stub-sample) | materialize the getting-started sample tree |
| [`goobers override`](#goobers-override) | override a nondeterministic gate with a rationale |
| [`goobers portal-extension`](#goobers-portal-extension) | install, inspect, or update the user-scoped Goobers Portal canvas extension bundled with this binary |
| [`goobers portal-extension install`](#goobers-portal-extension-install) | install the bundled Goobers Portal extension for the current user |
| [`goobers portal-extension status`](#goobers-portal-extension-status) | report installed Goobers Portal extension version and drift |
| [`goobers portal-extension update`](#goobers-portal-extension-update) | update the managed Goobers Portal extension to this binary's bundled version |
| [`goobers pr`](#goobers-pr) | operator actions on pull requests |
| [`goobers pr retry`](#goobers-pr-retry) | route an escalated or parked PR to merge-review, remediation, or human hold (audited) |
| [`goobers preflight`](#goobers-preflight) | check WSL full-isolation readiness and optionally hand off a command |
| [`goobers queue-explain`](#goobers-queue-explain) | explain historical PR queue eligibility and claim observations |
| [`goobers recovery-abandon`](#goobers-recovery-abandon) | explicitly abandon one retained recovery snapshot |
| [`goobers recovery-restore`](#goobers-recovery-restore) | restore retained implementation onto current main |
| [`goobers rerun-stage`](#goobers-rerun-stage) | rerun a stage with a recorded instruction addendum |
| [`goobers reset-rate-limit`](#goobers-reset-rate-limit) | clear the hourly run-rate budget without deleting runs/ |
| [`goobers retry-stage`](#goobers-retry-stage) | retry a previously-run deterministic task |
| [`goobers roots`](#goobers-roots) | inspect and manage instance roots |
| [`goobers roots decommission`](#goobers-roots-decommission) | mark a stopped instance root as historical |
| [`goobers roots discover`](#goobers-roots-discover) | discover likely instance roots and daemon ownership |
| [`goobers run abort`](#goobers-run-abort) | mark a stuck non-terminal run aborted |
| [`goobers run cancel`](#goobers-run-cancel) | cancel a live in-flight run via the daemon |
| [`goobers runs`](#goobers-runs) | list runs and report per-run disk usage |
| [`goobers runs du`](#goobers-runs-du) | report per-run journal and artifact bytes |
| [`goobers runs list`](#goobers-runs-list) | alias for the status run table (same flags, no --watch) |
| [`goobers scaffold gaggle`](#goobers-scaffold-gaggle) | scaffold a gaggle, or rename one with --from |
| [`goobers scaffold goober`](#goobers-scaffold-goober) | scaffold a goober in a gaggle |
| [`goobers scaffold workflow`](#goobers-scaffold-workflow) | scaffold a workflow in a gaggle |
| [`goobers schema`](#goobers-schema) | emit a JSON Schema embedded in this build |
| [`goobers self-update`](#goobers-self-update) | stage and request a supervised binary update |
| [`goobers service install`](#goobers-service-install) | install, enable, and start the supervised daemon |
| [`goobers service start`](#goobers-service-start) | resume an installed-but-stopped daemon |
| [`goobers service status`](#goobers-service-status) | report whether the supervised daemon is installed and running |
| [`goobers service stop`](#goobers-service-stop) | halt the running daemon without disabling or removing it |
| [`goobers service task-install`](#goobers-service-task-install) | install a per-user Windows Scheduled Task supervisor |
| [`goobers service task-start`](#goobers-service-task-start) | start a per-user Windows Scheduled Task supervisor |
| [`goobers service task-status`](#goobers-service-task-status) | report per-user Windows Scheduled Task state and identity |
| [`goobers service task-stop`](#goobers-service-task-stop) | stop a per-user Windows Scheduled Task supervisor |
| [`goobers service task-uninstall`](#goobers-service-task-uninstall) | remove a per-user Windows Scheduled Task supervisor |
| [`goobers service uninstall`](#goobers-service-uninstall) | gracefully stop and remove the supervised daemon |
| [`goobers speech`](#goobers-speech) | preflight and test local speech notifications |
| [`goobers speech preflight`](#goobers-speech-preflight) | check the configured local speech engine without emitting sound |
| [`goobers speech test`](#goobers-speech-test) | speak the fixed local readiness phrase |
| [`goobers telemetry`](#goobers-telemetry) | configure, test, query, export, mark fixes, label runs, record or read claims, prune, or compact telemetry |
| [`goobers telemetry claim`](#goobers-telemetry-claim) | append a Backprop claim from inside an agentic stage |
| [`goobers telemetry claims`](#goobers-telemetry-claims) | print the Backprop claims earlier stages of this run recorded |
| [`goobers telemetry compact`](#goobers-telemetry-compact) | drop aged scheduler journal/rollup rows and reclaim disk (VACUUM) |
| [`goobers telemetry configure`](#goobers-telemetry-configure) | configure customer-owned Application Insights export from a secret reference |
| [`goobers telemetry errors`](#goobers-telemetry-errors) | recent errors across runs, by class, with run/stage refs |
| [`goobers telemetry export`](#goobers-telemetry-export) | re-emit a span-start-time window from journaled OTLP/JSON |
| [`goobers telemetry gaggle`](#goobers-telemetry-gaggle) | report gaggle-wide Backprop credit, recurring findings, trends, and links |
| [`goobers telemetry label`](#goobers-telemetry-label) | record a ground-truth verdict for a Backprop-enrolled run |
| [`goobers telemetry mark-fix`](#goobers-telemetry-mark-fix) | mark a Backprop finding for post-fix verification |
| [`goobers telemetry merges`](#goobers-telemetry-merges) | confirmed PR landings and daily counts by originating instance |
| [`goobers telemetry prune`](#goobers-telemetry-prune) | remove terminal runs outside configured retention bounds |
| [`goobers telemetry prune-orphans`](#goobers-telemetry-prune-orphans) | report or delete old orphan and unfinished run directories |
| [`goobers telemetry shadow`](#goobers-telemetry-shadow) | compare Backprop shadow-mode findings with actual run outcomes |
| [`goobers telemetry stats`](#goobers-telemetry-stats) | success rate and duration aggregates per workflow and stage |
| [`goobers telemetry test`](#goobers-telemetry-test) | send one secret-safe Application Insights connectivity probe |
| [`goobers temporal`](#goobers-temporal) | operate Temporal payload services |
| [`goobers temporal codec-server`](#goobers-temporal-codec-server) | serve authenticated Temporal payload decoding over TLS |
| [`goobers versions`](#goobers-versions) | print the supported DSL, Go toolchain, and OS/arch matrix (--json for structured output) |
| [`goobers work-items`](#goobers-work-items) | list pull requests and issues changed by Goobers |
| [`goobers workflow-gym`](#goobers-workflow-gym) | validate, replay, compare, evaluate, or hand off Workflow Gym evidence |
| [`goobers workflow-gym evaluate`](#goobers-workflow-gym-evaluate) | gate and rank paired tournament results |
| [`goobers workflow-gym list`](#goobers-workflow-gym-list) | list a file-backed benchmark dataset |
| [`goobers workflow-gym promotion-validate`](#goobers-workflow-gym-promotion-validate) | validate promotion evidence for Workflow CD |
| [`goobers workflow-gym replay`](#goobers-workflow-gym-replay) | replay a historical benchmark task offline |
| [`goobers workflow-gym tournament`](#goobers-workflow-gym-tournament) | compare candidates over an identical benchmark task suite |
| [`goobers workflow-gym validate`](#goobers-workflow-gym-validate) | validate a file-backed benchmark dataset |
| [`goobers workspace`](#goobers-workspace) | explicitly recover pinned repository workspaces |
| [`goobers workspace reset`](#goobers-workspace-reset) | tear down and re-materialize a pinned repository workspace |

## Workflow-stage and connector commands

Runner-invoked workflow internals; these remain directly invocable but are not typically run by hand.

| Command | Description |
| --- | --- |
| [`goobers advisory-pr-publish`](#goobers-advisory-pr-publish) | publish an advisory observation or private skip (a workflow stage) |
| [`goobers advisory-pr-select`](#goobers-advisory-pr-select) | select one open PR for a private advisory review (a workflow stage) |
| [`goobers apply-verdict`](#goobers-apply-verdict) | publish a managed or advisory merge-review verdict (a workflow stage) |
| [`goobers backlog-assignment`](#goobers-backlog-assignment) | assign eligible backlog items from a configured roster (a workflow stage) |
| [`goobers backlog-dedupe`](#goobers-backlog-dedupe) | surface ranked duplicate candidates for curator judgment (a workflow stage) |
| [`goobers backlog-health`](#goobers-backlog-health) | snapshot ready-pool depth and age (a workflow stage) |
| [`goobers backlog-query`](#goobers-backlog-query) | query/claim one eligible backlog item (a workflow stage) |
| [`goobers cancel-pending-ci`](#goobers-cancel-pending-ci) | cancel pending provider CI for an exact reviewed PR head (a workflow stage) |
| [`goobers check-fail-first`](#goobers-check-fail-first) | enforce fail-first evidence for a new workflow gate (a workflow stage) |
| [`goobers check-issue-staleness`](#goobers-check-issue-staleness) | route a PR to remediation if its linked issue changed since implementation began (a workflow stage) |
| [`goobers config-checkout`](#goobers-config-checkout) | clone the instance config repository for a config-repo-targeted stage (a workflow stage) |
| [`goobers decide`](#goobers-decide) | ask the decision model a thresholded yes/no question (a workflow stage) |
| [`goobers docs-churn`](#goobers-docs-churn) | emit the docs-drift churn digest since the watermark (a connector stage) |
| [`goobers elect-lander`](#goobers-elect-lander) | elect the landing PR among a merge-review cohort (a workflow stage) |
| [`goobers file-issues`](#goobers-file-issues) | file a validated nominations artifact as deduped, budgeted issues (a workflow stage) |
| [`goobers fluid-ui-request`](#goobers-fluid-ui-request) | load a Labs Fluid UI request or validate its customization candidate (a workflow stage) |
| [`goobers gate-removal-guard`](#goobers-gate-removal-guard) | block a tutor run that removes/loosens its own flagged gate without proof (a workflow stage) |
| [`goobers gather-ci-failures`](#goobers-gather-ci-failures) | add failing CI diagnostics to a remediation brief (a workflow stage) |
| [`goobers gather-implement-context`](#goobers-gather-implement-context) | load first-pass implementation review and hot-file context (a workflow stage) |
| [`goobers gather-issue-context`](#goobers-gather-issue-context) | add originating issue bodies to a remediation brief (a workflow stage) |
| [`goobers gather-pr-context`](#goobers-gather-pr-context) | pr-remediation entrypoint: select and load a PR's context (a workflow stage) |
| [`goobers gather-review-threads`](#goobers-gather-review-threads) | add native reviews and anchored inline threads to a remediation brief (a workflow stage) |
| [`goobers gather-sibling-context`](#goobers-gather-sibling-context) | load other open PRs as review evidence (a workflow stage) |
| [`goobers ios-simulator-test`](#goobers-ios-simulator-test) | run XCUITest on an iOS simulator and parse its xcresult (a workflow stage) |
| [`goobers issue-close-out`](#goobers-issue-close-out) | comment + close out the claimed issue (a workflow stage) |
| [`goobers mcp-io`](#goobers-mcp-io) | run the generic publish/read/list MCP server the harness spawns for a goober (a workflow stage) |
| [`goobers merge-pr`](#goobers-merge-pr) | conjunctive auto-merge via direct-merge or merge-queue (a workflow stage) |
| [`goobers merge-queue-poll`](#goobers-merge-queue-poll) | watch an enqueued PR until merged, evicted, timed out, or opted out (a workflow stage) |
| [`goobers open-pr`](#goobers-open-pr) | open or update the run's PR (a workflow stage) |
| [`goobers post-merge`](#goobers-post-merge) | post-merge fan-out + close the referenced issue (a workflow stage) |
| [`goobers pr-claim`](#goobers-pr-claim) | check PR liveness or release its remediation claim (a workflow stage) |
| [`goobers pr-comment-watch`](#goobers-pr-comment-watch) | label open goober PRs carrying unaddressed human comments (a workflow stage) |
| [`goobers pr-select`](#goobers-pr-select) | select one managed or advisory open PR for merge-review (a workflow stage) |
| [`goobers preflight-repo-write`](#goobers-preflight-repo-write) | check whether the configured credential can push this run's branch namespace, without mutating anything (a workflow stage) |
| [`goobers publish-batch`](#goobers-publish-batch) | publish a verified decomposition batch behind one eligibility barrier (a workflow stage) |
| [`goobers push-branch`](#goobers-push-branch) | push the worktree's checked-out branch to origin (a workflow stage) |
| [`goobers push-remediated`](#goobers-push-remediated) | force-push the remediated branch and clear needs-remediation (a workflow stage) |
| [`goobers rebase-pr`](#goobers-rebase-pr) | rebase-first, finding-driven remediation routing (a workflow stage) |
| [`goobers reconcile-branches`](#goobers-reconcile-branches) | report bounded stale goobers/* branch candidates (a workflow stage) |
| [`goobers reconcile-post-merge`](#goobers-reconcile-post-merge) | reconcile late merge-queue merges (a workflow stage) |
| [`goobers record-merge-refusal`](#goobers-record-merge-refusal) | record a merge refusal and demote a persistently-stuck lander (a workflow stage) |
| [`goobers recovery-resume`](#goobers-recovery-resume) | restore retained implementation into the receiving run (a workflow stage) |
| [`goobers remediation-checkpoint`](#goobers-remediation-checkpoint) | durable per-cause attempt budgets + same-diff escalation (a workflow stage) |
| [`goobers report-pr-status`](#goobers-report-pr-status) | publish goobers' verdict + CI evidence as a policy-gate-able PR status (a workflow stage) |
| [`goobers resolve-review-threads`](#goobers-resolve-review-threads) | reply to and resolve remediated native review threads (a workflow stage) |
| [`goobers respond-to-findings`](#goobers-respond-to-findings) | post a validated per-finding remediation response to the claimed PR (a workflow stage) |
| [`goobers security-alerts-query`](#goobers-security-alerts-query) | emit bounded, untrusted security alerts for work nomination (a connector stage) |
| [`goobers select-source`](#goobers-select-source) | select and claim an unconsumed L6 decomposition disposition (a workflow stage) |
| [`goobers set-milestone`](#goobers-set-milestone) | assign an existing milestone to an issue (a workflow stage) |
| [`goobers telemetry-query`](#goobers-telemetry-query) | emit versioned candidate findings (a connector stage) |
| [`goobers update-behind-pr`](#goobers-update-behind-pr) | API-update a clean behind-base PR, else route to remediation (a workflow stage) |
| [`goobers validate-plan`](#goobers-validate-plan) | validate a decomposition plan against its selector artifact and the live parent (a workflow stage) |

## `goobers advisory-pr-publish`

publish an advisory observation or private skip (a workflow stage)

~~~text
Usage: goobers advisory-pr-publish [path]

Publish a strict advisory reviewer artifact or record a permanent private skip. Inputs: reviewType, reviewerStage, selectionStage.
~~~

**Examples**

~~~console
$ goobers advisory-pr-publish
~~~

## `goobers advisory-pr-reset`

clear one private advisory disposition by explicit operator action

~~~text
Usage: goobers advisory-pr-reset --gaggle NAME --owner OWNER --repo REPO --review-type TYPE --pr NUMBER [path]

Explicitly clear one private advisory disposition on the local instance.
~~~

**Examples**

~~~console
$ goobers advisory-pr-reset --gaggle goobers --owner Agent-Clubhouse --repo Goobers --review-type architecture --pr 123 ./instance
~~~

## `goobers advisory-pr-select`

select one open PR for a private advisory review (a workflow stage)

~~~text
Usage: goobers advisory-pr-select [path]

Select one open PR for a private-disposition advisory review. Input: reviewType.
~~~

**Examples**

~~~console
$ goobers advisory-pr-select
~~~

## `goobers agent-kit`

install, inspect, or update the release-matched agent toolkit

~~~text
Usage: goobers agent-kit <subcommand> [flags] [path]

Install, inspect, or explicitly update the release-matched Goobers agent
toolkit in a checked-in configuration repository.

Subcommands:
  install  install product-owned assets and a minimal harness reference
  check    report installed version, drift, missing files, and updates
  update   show a reviewable diff, then write only with --write

Default path is ".". Targets must be repository roots and may not traverse
symbolic links or parent path segments.
~~~

**Examples**

~~~console
$ goobers agent-kit install --harness generic ./config-repo
$ goobers agent-kit check ./config-repo
~~~

## `goobers agent-kit check`

report agent toolkit version and drift

~~~text
Usage: goobers agent-kit check [path]

Compare the installed manifest and product-owned file digests with the toolkit
bundled in this binary. Report the exact bundle and binary release identities,
modified or missing owned files, and whether an explicit update is available.

Exit codes: 0 = current, 1 = drift, missing manifest, available update, or
inspection error, 2 = usage error.
~~~

**Examples**

~~~console
$ goobers agent-kit check ./config-repo
~~~

## `goobers agent-kit install`

install the release-matched agent toolkit

~~~text
Usage: goobers agent-kit install [--harness copilot|claude|generic] [path]

Install the toolkit bundled with this Goobers binary beneath the product-owned
`.goobers/agent-toolkit/` boundary and add a minimal adapter reference to the
selected harness instruction file. Existing instructions are preserved; install
only appends a clearly delimited managed reference when one is not already present.
Skills and other repository content are never overwritten.

Exit codes: 0 = installed or already current, 1 = unsafe target, collision, or
write error, 2 = usage error.
~~~

**Examples**

~~~console
$ goobers agent-kit install --harness copilot ./config-repo
~~~

## `goobers agent-kit update`

review or explicitly apply an agent toolkit update

~~~text
Usage: goobers agent-kit update [--dry-run | --write [--replace-modified]] [path]

Show a reviewable diff from the repository's current files to the toolkit
bundled in this binary. The default and --dry-run never write. --write applies
only manifest-owned changes and preserves user-created files. If the installed
manifest has semantic drift or an owned file differs from its installed digest,
--replace-modified is also required.

Exit codes: 0 = diff shown or update written, 1 = unsafe target, ownership
collision, unacknowledged modification, or write error, 2 = usage error.
~~~

**Examples**

~~~console
$ goobers agent-kit update ./config-repo
$ goobers agent-kit update --write ./config-repo
~~~

## `goobers apply`

reconcile a live daemon's workflow definitions now

~~~text
Usage: goobers apply [path]

Ask a live `goobers up` daemon to reconcile its workflow definitions
now, instead of waiting for the configured source's poll interval. For
a git-tracked workflowSource, first pulls
the tracked ref's latest commit; for a local-dir source, just forces an
immediate validate-and-reload of the config directory as it stands.

On success the daemon's live definitions swap to the new commit/edit
immediately. An invalid pulled/edited config is rejected: the daemon
keeps running its last-known-good definitions, and this command reports
the validation failure. Exit codes: 0 = applied or already current,
1 = no live daemon found or the pulled/edited config was rejected,
2 = usage/IO error.
~~~

**Examples**

~~~console
$ goobers apply
$ goobers apply ./instance
~~~

## `goobers apply-verdict`

publish a managed or advisory merge-review verdict (a workflow stage)

~~~text
Usage: goobers apply-verdict [--gate name] [path]

Read the holistic review gate's Verdict from this run's own journal,
cross-check its optional SHA echo against the deterministic review
pin, re-check that pin against the PR's current head/base, and — if
still valid — publish the verdict. Managed PRs receive a native GitHub
review plus the PR-comment handoff; non-pass verdicts also receive a
remediation label. Every published verdict also sets the
goobers/merge-review commit status on the reviewed head (success for
pass, failure for needs-changes/fail/escalate, pending for defer; the
description records the reviewed base), which a required status check
enforces on every merge path (#4199). advisoryMode=true publishes only
the non-blocking comment, without closing, labeling, electing, or
merging the PR. A stale SHA pin voids the verdict: no new verdict, the
standing comment is marked stale, and a standing verdict status on the
unchanged head turns pending; exit 0 (this
cycle's work is simply moot, not an error — merge-review re-reviews
next tick). Requires selectedNumber, selectedHeadSha, and
selectedBaseSha from Task.InputsFrom. Every published verdict carries
standingFindings: the findings earlier reviews raised on the same head
that no verdict answered in its dispositions (resolved with evidence,
or rejected with a reason). A pass that leaves one standing is
published as needs-changes (#5890). Exit codes: 0 = applied (or
voided), 1 = business error, 2 = usage/IO error.
~~~

**Examples**

~~~console
$ goobers apply-verdict
~~~

## `goobers approve`

approve a paused or escalated gate

~~~text
Usage: goobers approve [--decision=pass] [--actor=<identity>] [--api=<url>] <run-id> <gate> [path]

Approve a paused human gate or an escalated human/reviewer gate. The daemon
records the authenticated actor, decision, and resulting resume in the run
journal.
GOOBERS_API_TOKEN supplies a bearer token when API auth is enabled, and
--api (or $GOOBERS_DAEMON_API) reaches a daemon that does not share this
filesystem, such as one running in another pod.

Exit codes: 0 = action accepted, 1 = action refused, 2 = usage/transport error.
~~~

**Examples**

~~~console
$ goobers approve <run-id> <gate>
~~~

## `goobers backlog-assignment`

assign eligible backlog items from a configured roster (a workflow stage)

~~~text
Usage: goobers backlog-assignment [path]

Assign eligible, open, unassigned backlog items using the configured
strategy and JSON roster. Supported strategies are constant-cap and
round-robin. The trustLabel input and a valid, non-empty roster are
required; invalid configuration fails before any provider mutation.

Exit codes: 0 = assignment pass completed, 1 = configuration/provider/IO
error, 2 = usage error.
~~~

**Examples**

~~~console
$ goobers backlog-assignment
~~~

## `goobers backlog-dedupe`

surface ranked duplicate candidates for curator judgment (a workflow stage)

~~~text
Usage: goobers backlog-dedupe [path]

Surface ranked likely-duplicate pairs for the current curation run. The
command compares this run's claimed issues against a comparison set (by
default every open backlog item) using title/body similarity, shared closing
references, external references, and links. It writes a structured candidate
artifact for curator judgment; it never changes or closes an issue. A
candidate's closeEligibleId is present only when its newer issue belongs to
this run's claimed, trusted batch; unclaimed comparison issues are read-only
evidence.

The maxCandidates stage input defaults to 20 and must be between 1 and 100.
It bounds the ranked output only (outputTruncated).

Comparison scope inputs, independent of how the claimed work was selected:
compareState is open (default) or all (open plus closed history);
compareLabels lists labels every comparison item must carry, sent to the
provider query; compareFieldPredicate filters retrieved items by native
fields exactly (Azure DevOps also narrows its query by required exact
System.AreaPath and System.WorkItemType equalities when it accepts them);
compareScanLimit (default 10000, at most 50000) bounds the raw candidates
read and is never exceeded. Claimed items must fall inside the comparison
scope to be compared. The artifact's input section reports whether
collection was complete, why it stopped, which constraints every provider
query applied, how many pages fell back to a broader query, the claimed
items not compared, and that pages are not an atomic snapshot. An
incomplete input is a usable but partial assessment; a complete one with
no candidates does not prove that no duplicate exists.

Exit codes: 0 = candidate artifact written, 1 = config/credential/provider
error, 2 = usage error.
~~~

**Examples**

~~~console
$ goobers backlog-dedupe
~~~

## `goobers backlog-health`

snapshot ready-pool depth and age (a workflow stage)

~~~text
Usage: goobers backlog-health [--feedback] [path]

Snapshot ready-pool depth and age from provider label-event timestamps, and
persist the paginated ready-transition ledger for telemetry rollups.
The ledger resumes from a durable per-repo/label event cursor; a full history
scan runs only on the first cycle or an integrity mismatch, bounded by the
transitionScanMaxPages input. Below the transitionScanQuotaFloor fraction of
the provider rate-limit window the scan defers to the next cycle rather than
spending the shared credential to zero.
--feedback instead de-readies items whose consecutive failed/escalated
implementation runs meet the implementationFailureThreshold input (minimum 2).
Exit codes: 0 = OK, 1 = provider/IO error, 2 = usage error.
~~~

**Examples**

~~~console
$ goobers backlog-health
~~~

## `goobers backlog-query`

query/claim one eligible backlog item (a workflow stage)

~~~text
Usage: goobers backlog-query [--debug] [--read-only | --claim [--resweep] | --reconcile | --release] [path]

Query the provider for eligible backlog items — labeled with trustLabel
(SEC-047: required on public repos, since backlog content is untrusted
input otherwise), requireLabels, excludeLabels, and the optional
labelPredicate CEL expression. CEL supports string membership in `labels`
combined with &&, ||, and !.
Park filtering uses a separate comma-separated parkLabels input (empty
by default). filterParkLabels defaults to true; false ignores only that
list, preserving excludeLabels, requireLabels, and labelPredicate. Shipped
curation declares its park labels separately; opting out never adds ready.
fieldPredicate adds typed comparisons against
provider-native scalar fields using fields["name"]; unavailable fields fail
explicitly. With --claim, claims
exactly one via the local claim ledger (source of truth) mirrored to a
provider-visible marker, and writes it to the declared result file.
trustLabel is required with --claim (SEC-047 fails closed, not open) —
a plain list (no --claim) does not require it. --read-only also bypasses
claim locks, blocked-record reconciliation, scan cursors, and read caches,
and uses only the github:issues:read capability routed to the configured
backlog provider (GitHub, Azure DevOps, or Gitea). When inputs.resultFile
is declared, it also writes a read-only candidate report with scan coverage;
candidates are for inspection, not claims or permission to re-ready work.

The --resweep modifier requires --claim and selects only re-sweep work;
its calling workflow owns cadence through schedule/readiness controls.

--debug writes candidate eligibility, exclusion, and claim-loss details to
stderr. Diagnostics contain item IDs and selection metadata only; normal
output and claim behavior are unchanged.

With --release, removes the provider-visible claim marker and then releases
every claim this run holds in the local ledger (issues #234/#1003). A
workflow that only reads/labels an item, never opening a PR or closing the
issue — e.g. backlog-curation — must release its own claim explicitly,
since issue-close-out's release is reached only by implementation. Claims
require github:issues:write so the label mirror stays symmetric with the
ledger. Idempotent: releasing claims this run does not hold (already
released, e.g. re-run after a crash) is a no-op success, not an error.
With --reconcile, repairs drifted backlog labels against the claim ledger
and live issue/child state, then writes the actual correction count to the
declared result file. --claim, --reconcile, and --release are mutually
exclusive.

With --claim, contested-file dispatch awareness (#1085) deprioritizes
claiming an issue whose referenced files are already contested by
contestedFileMinPRs+ (default 2) open PRs, so new work isn't fed into an
overlap cluster faster than merge-review can drain it. It only reorders
candidates (never drops one — an all-contested cycle still claims FIFO)
and falls back to FIFO on any provider error. Disable with input
deprioritizeContestedFiles=false.

selectionPriority (#1335) is an opt-in, ordered comma-separated label
list (highest priority first, e.g. "security,bug") applied before FIFO:
eligible items carrying an earlier-listed label claim ahead of items
carrying only a later one or none at all; FIFO still breaks ties within
a priority tier. An item carrying more than one listed label ranks by
whichever appears earliest in selectionPriority. Unset (the default)
preserves plain FIFO exactly. fieldOrder is an optional comma-separated
field[:asc|desc] list applied within each label-priority tier before FIFO.

A separate scheduled workflow uses --claim --resweep to recheck blocked
dependencies and ready items; a bounded resweepMaxItems enables it. Forward
candidates reserve maxItems capacity first but are never claimed by this
mode. The sweep uses leftover capacity and rotates within selectionPriority
tiers. The two lanes have independent budgets: resweepMaxItems bounds
ready-drift reviews, and resweepDependencyMaxItems (default 25, at most
250) bounds how many blocked items have their native blockers rechecked.
Both lanes share the leftover batch capacity, dependency rechecks first.
Cadence belongs to workflow schedule/readiness; resweepInterval and
inline re-sweep inputs on ordinary --claim runs are retired. Ready items
already in implementation/review are emitted as read-only context and are
never claimed.

respectAssignee (#1820) is an opt-in claim-scoping flag, default off (the
assignee field is ignored entirely, exactly as today). Once true,
assignedTo selects the mode: a real identity (either a literal login, or
left undeclared so the runner's configured self identity fills it in at
run time) makes only items assigned to that identity eligible — assigned
to anyone else, or unassigned, is excluded. assignedTo declared with no
value is the null/unassigned-only mode: only items with no assignee at
all are eligible.

Exit codes: 0 = eligible item found (and claimed, if --claim) / released
(--release), 1 = business error (no eligible/claimable item, missing
trustLabel with --claim, config/credential/provider error), 2 =
usage/IO error.
~~~

**Examples**

~~~console
$ goobers backlog-query
$ goobers backlog-query --claim
~~~

## `goobers blocked`

inspect and clear the learned blocked-item ledger

~~~text
Usage: goobers blocked <command> [flags] [path]

Inspect and clear scheduler/blocked.json, the learned dependency-block
ledger (#552). Reads and writes go through the same claims.lock the
daemon holds, so they are safe against a concurrent tick.

Commands:
  list     print the current blocked-item records
  clear    remove one blocked-item record by item id
~~~

## `goobers blocked clear`

safely remove one blocked-item record, under claims.lock

~~~text
Usage: goobers blocked clear <item-id> [path]

Remove one scheduler/blocked.json record by item id (e.g. "955" or
"pr/955"), or by the owner/repo#N ref shown by `blocked list`
when the id is ambiguous. Default path is ".". Exit codes: 0 =
cleared, 1 = no unique record, 2 = usage/IO error.
~~~

**Examples**

~~~console
$ goobers blocked clear 955
~~~

## `goobers blocked list`

print the learned blocked-item ledger (scheduler/blocked.json)

~~~text
Usage: goobers blocked list [--json] [path]

Print one dependency line per scheduler/blocked.json record, snapshotted
under claims.lock. A single-repository ledger uses #N (or PR #N); when
multiple repositories are present, refs use owner/repo#N. --json emits a
stable ordered array with ref, kind (issue or pull_request), and blockedBy.
Default path is ".". Exit codes: 0 = printed, 2 = usage/IO error.
~~~

**Examples**

~~~console
$ goobers blocked list
$ goobers blocked list --json
~~~

## `goobers cancel-pending-ci`

cancel pending provider CI for an exact reviewed PR head (a workflow stage)

~~~text
Usage: goobers cancel-pending-ci [path]

Cancel a bounded set of provider CI runs still pending for the exact
reviewed pull-request head. Requires pullNumber and headSha inputs.
Unsupported providers and provider failures are reported as explicit
non-fatal result states so a published review verdict is never hidden.
~~~

**Examples**

~~~console
$ goobers cancel-pending-ci
~~~

## `goobers check-fail-first`

enforce fail-first evidence for a new workflow gate (a workflow stage)

~~~text
Usage: goobers check-fail-first [path]

Enforce TUT-A2's fail-first validation-authorship contract (#1214): any
new Workflow gate this run's branch adds under workflows/*.yaml must be
accompanied by fail-first evidence — a JSON file (default
fail-first-evidence.json, override with the evidenceFile input) proving
the new gate fails against the pre-change config and passes against the
post-change config. A branch that adds no gate passes trivially.
[path] defaults to the current directory (the stage's worktree).
Exit codes: 0 = no new gate, or every new gate has valid fail-first
evidence; 1 = a new gate lacks evidence; 2 = usage/IO error.
~~~

**Examples**

~~~console
$ goobers check-fail-first
~~~

## `goobers check-issue-staleness`

route a PR to remediation if its linked issue changed since implementation began (a workflow stage)

~~~text
Usage: goobers check-issue-staleness [path]

Re-fetch the PR's pinned linked issue and compare its title and body
against the snapshot taken when the PR was opened. If the issue spec
changed since implementation began, label the PR goobers:needs-
remediation and post an explanatory comment instead of letting review
proceed against stale copied criteria. A PR with no pin (predates this
feature, or its linked issue never resolved an updatedAt) is never
considered stale — there is nothing to compare against. Declared
inputs: pullNumber (required), head/base/advisoryMode (passed through
unchanged for the next stage's inputsFrom). Writes
issueStale/number/head/base/advisoryMode to the declared result file.
Exit codes: 0 = evaluated, 1 = business error, 2 = usage/IO error.
~~~

**Examples**

~~~console
$ goobers check-issue-staleness
~~~

## `goobers claims`

inspect and force-release claim leases

~~~text
Usage: goobers claims <command> [flags] [path]

Inspect and force-release scheduler/claims.json without racing a live
daemon. Operations delegate to `goobers up` when it is running.

Commands:
  list       print current claim leases
  active     print what is actively claimed now
  release    force-release one item by id
~~~

## `goobers claims active`

print what is actively claimed now: item, workflow, run, holder, and age

~~~text
Usage: goobers claims active [--json] [--gaggle=name] [--provider=name] [path]

Print what this instance has actively claimed now: item, workflow, run,
holder, and age, oldest first. Expired, released, and revoked leases are
omitted (`goobers claims list --stale` shows expired ones). Holder is the owning instance
for a shared-visibility claim, otherwise "local". The daemon API serves
the same view at GET /api/v1/claims/active. Default path is ".".
~~~

**Examples**

~~~console
$ goobers claims active
$ goobers claims active --json
~~~

## `goobers claims list`

print current claim leases, optionally only expired leases

~~~text
Usage: goobers claims list [--json] [--stale] [--gaggle=name] [--provider=name] [path]

Print item id, gaggle, provider, run id, workflow, claimed-at, and
expires-at for each claim. Filters may be combined. Default path is ".".
~~~

**Examples**

~~~console
$ goobers claims list
$ goobers claims list --stale
~~~

## `goobers claims release`

force-release a claim through the live daemon or claims.lock

~~~text
Usage: goobers claims release [--publication-custody-reason=text] [--force] [--gaggle=name --provider=name] <item-id> [path]

Print the claim holder, age, and expiry, then force-release the item.
--force is required while the holding run is non-terminal. The override
is recorded as claim.force_released in the instance journal. Publication
locks additionally require --publication-custody-reason and audit the OS
operator identity before release. Default
path is ".". Scope flags are required when the item id exists in more
than one namespace. Exit codes: 0 = released, 1 = refused/not found/
ambiguous, 2 = usage/IO error.
~~~

**Examples**

~~~console
$ goobers claims release 955
$ goobers claims release --force 955
~~~

## `goobers completion`

generate a shell completion script

~~~text
Usage: goobers completion <bash|zsh|fish|powershell>

Generate a shell completion script. Source the output in the target shell.
~~~

**Examples**

~~~console
$ goobers completion bash
$ goobers completion zsh
$ goobers completion powershell
~~~

## `goobers completion bash`

generate a bash completion script

~~~text
Usage: goobers completion <bash|zsh|fish|powershell>

Generate a shell completion script. Source the output in the target shell.
~~~

## `goobers completion fish`

generate a fish completion script

~~~text
Usage: goobers completion <bash|zsh|fish|powershell>

Generate a shell completion script. Source the output in the target shell.
~~~

## `goobers completion powershell`

generate a PowerShell completion script

~~~text
Usage: goobers completion <bash|zsh|fish|powershell>

Generate a shell completion script. Source the output in the target shell.
~~~

## `goobers completion zsh`

generate a zsh completion script

~~~text
Usage: goobers completion <bash|zsh|fish|powershell>

Generate a shell completion script. Source the output in the target shell.
~~~

## `goobers config`

inspect, materialize, and compare instance configuration

~~~text
Usage: goobers config <subcommand> [flags] [path]

Inspect, materialize, and compare instance configuration.

Subcommands:
  templates    import, update, backprop, and check tracked gaggle templates
  show         render the effective instance config (secrets redacted)
  materialize  apply the recorded checked-in source to the runtime instance
  diff         compare active workflows with the shipped canonical workflows

Run `goobers config show -h`, `goobers config materialize -h`, or
`goobers config diff -h` for details.
Default path is ".".
~~~

**Examples**

~~~console
$ goobers config show
$ goobers config materialize ./instance
$ goobers config diff ./instance
~~~

## `goobers config diff`

compare active workflows with canonical definitions

~~~text
Usage: goobers config diff [--against <canonical-root>] [instance-root]

Compare the active workflows under <instance-root>/config with a canonical
config source tree. The canonical root defaults to ./reference-workflows; use --against
when running outside the Goobers source checkout or comparing another set.

Schedule, maxConcurrentRuns, maxRunsPerHour, maxRunsPerDay, maxOpenPRs,
and trigger presence (enablement) are operational tuning: they are printed
as INFO and do not fail the command. Every other workflow difference is
structural drift, printed as ERROR with active and canonical values.

Exit codes: 0 = structurally identical (informational tuning is allowed),
1 = structural drift or invalid config, 2 = usage/IO error.
~~~

**Examples**

~~~console
$ goobers config diff ./instance
$ goobers config diff --against ./reference-workflows ./instance
~~~

## `goobers config materialize`

apply the recorded checked-in source to the runtime instance

~~~text
Usage: goobers config materialize [instance-root]

Validate and apply the checked-in local config source recorded in
<instance-root>/instance.yaml. The source's instance.yaml.example becomes
the runtime instance.yaml (with workflowSource retained), and manifest.yaml
plus gaggles/ replace the runtime config/ tree. Journals, scheduler data,
workcopies, credential values, and telemetry remain untouched.

Stop the daemon before materializing, then restart it to use the new
definitions. GitHub-backed guided sources use their local checkout, so pull
the desired revision into that checkout first.

Exit codes: 0 = materialized, 1 = invalid source or apply error, 2 = usage
error or not an instance root.
~~~

**Examples**

~~~console
$ goobers config materialize
$ goobers config materialize ./instance
~~~

## `goobers config show`

render the effective instance config (secrets redacted)

~~~text
Usage: goobers config show [--json] [path]

Render the effective instance configuration loaded from <path>/instance.yaml
(repos, API/webhook bind config, run conditions, credential grants, timezone),
as YAML by default or as JSON with --json.

Secrets are redacted by construction: a token reference is only ever a
locator — the env var name or file path the secret is read from at runtime
(CFG-009/SEC-010 forbid inline values) — so `config show` prints where each
credential comes from and never reads or prints the secret value itself.

Exit codes: 0 = OK, 1 = load/render error, 2 = usage error or not an
instance root.
~~~

**Examples**

~~~console
$ goobers config show
$ goobers config show --json
~~~

## `goobers config templates`

manage tracked gaggle templates

~~~text
Usage: goobers config templates <import|update|backprop|check|status> [flags] [instance-root]

Manage opt-in, repository-backed gaggle copies. Existing gaggles are unchanged.
Imports start disabled. Updates are explicit and never overwrite conflicting
local edits. Backprop writes a reviewable user's config checkout, never the
template repository, and does not commit or push.
See docs/guides/gaggle-templates.md for package authoring and recovery.
~~~

## `goobers config templates backprop`

persist runtime edits into the user's config checkout

~~~text
Usage: goobers config templates backprop --gaggle <name> [--source <config-root>] [instance-root]

Persist runtime edits into the user's config checkout using the recorded
deployment baseline. --source defaults to a local workflowSource; it must be
separate from the runtime instance. Source changes merge or report conflicts.
Stop the daemon first. No commit or push is performed: review and commit the
reported files in YOUR repository. The shared template is never modified.
~~~

## `goobers config templates check`

check tracked templates without applying updates

~~~text
Usage: goobers config templates check [instance-root]

Check enrolled runtime gaggles for template changes and persist notify-only
status. Fetches source branches but never changes definitions or accepted pins.
Reports changed files, merge conflicts, pending backprop and check errors.
Exit 0 means checks succeeded (updates may be available); 1 means a check failed.
~~~

## `goobers config templates import`

import an opt-in tracked gaggle template

~~~text
Usage: goobers config templates import --repository <repo> --directory <path> --gaggle <name> [--ref <branch>] [--token-env <name>] [--source <config-root>] [instance-root]

Import a self-contained gaggle from a committed local Git repository or HTTPS
repository. The ref is a branch (default main); directory is repository-relative.
HTTPS sources require a read-only token environment variable. No hooks run.
Writes ordinary definitions plus .template/source.yaml and lock.json to the
user's config source, and registers the gaggle in its manifest. Starts disabled.
--source defaults to a local workflowSource, otherwise the instance config/.
Stop the daemon first. Review, commit, and deploy the user's source afterwards.
~~~

## `goobers config templates status`

show cached template update availability

~~~text
Usage: goobers config templates status [instance-root]

Show cached template update state without network access. No prior check or a
failed/stale check is not reported as up to date. Unenrolled gaggles are omitted.
~~~

## `goobers config templates update`

merge template changes into the user's config source

~~~text
Usage: goobers config templates update --gaggle <name> [--source <config-root>] [instance-root]

Fetch the tracked template branch and three-way merge the previous pristine
template, local customizations, and updated template. Conflicts or validation
errors leave the accepted files and lock unchanged. No automatic update.
Stop the daemon first. Review, commit, and deploy the user's source afterwards.
~~~

## `goobers config-checkout`

clone the instance config repository for a config-repo-targeted stage (a workflow stage)

~~~text
Usage: goobers config-checkout [dir]

Clone the instance CONFIG repository (the workflowSource repository) at
its tracked ref into [dir] (default: the configRepoDir input, else
"config-repo", relative to the stage workspace) and check out the run's
branch there, so a stage can edit the configured workflowSource.dir and
push-branch/open-pr (--config-repo) can publish only changes under that
directory. Requires the stage to declare
configrepo:write. The credential authenticates the clone through the git
environment only; it is never written to .git/config.

Inputs: head (branch to create/reuse; default the run's stable branch),
configRepoDir, and for stage pods without instance config, configRepo
(owner/name), configRepoBase, and configRepoSourceDir.
A pre-existing branch on the remote (a repass) is checked out and
continued rather than recreated. A non-empty [dir] is refused.
Exit codes: 0 = checked out, 1 = business error, 2 = usage/IO error.
~~~

**Examples**

~~~console
$ goobers config-checkout
~~~

## `goobers config-seed`

seed a private worker instance from a rendered configuration mirror

~~~text
Usage: goobers config-seed --mirror <absolute-path> --instance <absolute-path>

Seed a dedicated worker instance from the daemon's rendered-config mirror.
The mirror is read-only; no config-repository credentials are needed.
The instance path must be a child of a private worker volume, not a mount point.
A complete validated tree is published at once. A repeated init-container run
validates and retains its completed seed, even if the mirror has since changed.
It refuses to overwrite an unrelated instance. Recreate the private worker
volume to seed a newer generation; this command is not a live config updater.
~~~

**Examples**

~~~console
$ goobers config-seed --mirror /mnt/config-mirror --instance /var/lib/worker/instance
~~~

## `goobers connect`

connect an instance to your own GitHub or Azure DevOps repository

~~~text
Usage: goobers connect <repository> [--token-env NAME] [--seed] [--replace] [--json] [path]

Connect an instance to a GitHub or Azure DevOps repository — the connect rung of the
onboarding ladder. The command rewrites the template placeholders
(your-org/your-repo) in instance.yaml repos[] and in every materialized
gaggle's project and backlog under config/gaggles/, then validates the
result in-process. Configuration already pointing at a real repository is
left alone (and reported skipped) unless --replace is set.

Credentials are recorded by NAME only: --token-env stores the environment
variable name (default GOOBERS_GITHUB_TOKEN) in the repo's token
reference. Token values never pass through this command; a value that looks
like a pasted token is rejected.

Use owner/repository for GitHub, or organization/project/repository (or a
dev.azure.com URL) for Azure DevOps. Initialize ADO instances with
--template=standard --provider=ado first; init defaults the repository to
azure-cli authentication. Connect keeps the repository's existing credential
source (azure-cli, workload-identity, managed-identity, or a PAT's own token
reference) unless --token-env is given explicitly; then it records PAT
authentication reading that variable (GOOBERS_ADO_TOKEN is the ADO default).
A kept source that names no token variable skips the token reachability
check (run validate --check-repos) and --seed authenticates through it.
Connect never changes an existing provider.
See docs/guides/ado-authentication.md for other authentication modes.

For GitHub, --seed derives two label sets from the connected gaggles and idempotently
ensures every one of them exists on the repository: the backlog SELECTORS
(backlog labels plus each workflow's trustLabel/requireLabels inputs) and
the labels those workflows WRITE or exclude on (the goobers:claimed claim
mirror, each issue-close-out stage's park/status label, readyLabel inputs,
and every excludeLabels entry) — a run dies at its first park or close-out
when those do not exist yet. The one safe starter issue it files carries
the selector labels only, never the lifecycle ones. Seeding uses the same
--token-env; when that variable is unset the issue is reported pending and
the local rewrite still completes.

For ADO, --seed creates an Azure Boards Task with selector tags only, in
the connected gaggle's backlog.project. Tags are not a global label catalog.
Repeat runs recognize the repository-specific seed marker. The duplicate
scan is bounded to 1000 items and refuses creation if incomplete. Multiple
Boards projects require explicit seeding. Provider seed failures leave the
validated local connection in place; fix access and rerun --seed.

When the token variable is set, the target repository's reachability is
checked with the exact credential path a real run would use BEFORE any
file is written, and a failed connect leaves the instance exactly as it
was. After a successful GitHub connect the same credential reports how many
open issues match your selectors. For ADO, validate --check-repos also checks
the Boards project and Work Items read access independently of Git access.

Flags:
  --token-env <name>  repository token environment variable name (default GOOBERS_GITHUB_TOKEN)
  --seed              ensure selector labels + one starter issue on the repository
  --replace           also rewrite entries already pointing at a real repository
  --json              emit the versioned onboarding action envelope

Exit codes: 0 = connected (or already connected), 1 = refusal, validation,
or provider error, 2 = usage error.
~~~

**Examples**

~~~console
$ goobers connect acme/web ./my-instance
$ goobers connect acme/web --token-env MY_GITHUB_TOKEN --seed ./my-instance
$ goobers connect acme/web --json ./my-instance
~~~

## `goobers cost`

show bounded cost attribution by pull request or issue

~~~text
Usage: goobers cost [--pr=<id> | --issue=<id>] [--provider=<name>] [--window=<duration>] [--since=<RFC3339>] [--until=<RFC3339>] [--json] [--rebuild] [path]

Show exact recorded AI usage attributed to pull requests and issues. The
default window is 7d ending now; --since replaces --window, and every
query is capped at 90d. Native AI credits/USD and normalized estimates are
reported separately. Missing measurements make totals lower bounds.
Exit codes: 0 = OK, 2 = usage, query, or I/O error.
~~~

**Examples**

~~~console
$ goobers cost
$ goobers cost --pr 4398 --json
$ goobers cost --issue 4398 --window 30d
~~~

## `goobers dashboard`

serve and open the local operations portal

~~~text
Usage: goobers dashboard [--port=<port|auto>] [--listen=<host:port>] [--wait-for-daemon[=<duration>]] [--no-open] [--dev-assets=<dir>] [path]

Serve the embedded portal against the live daemon when `goobers up` is
running, or against a standalone read-only service otherwise. The default
port is 8081; --port=auto increments from there until a port is available.
--wait-for-daemon optionally waits up to 30s for a concurrently starting
daemon's read API; recovery may still be running when the portal opens.
Use --wait-for-daemon=<duration> to choose another bound. A daemon that
reports its startup budget or progress extends that bound (up to 1h).
--listen overrides the full bind address (host:port) and takes the place
of --port when given; binding a non-loopback host requires api.auth to be
configured in instance.yaml (SEC-043) — there is no insecure override.
Blocks until interrupted. Exit codes: 0 = clean shutdown, 1 = service or
browser failure, 2 = usage/IO error.
~~~

**Examples**

~~~console
$ goobers dashboard
$ goobers dashboard --port=auto --no-open
~~~

## `goobers decide`

ask the decision model a thresholded yes/no question (a workflow stage)

~~~text
Usage: goobers decide --name <id> --question <text> --state-file <path> [flags] [path]

Ask the instance's decision model a yes/no question about a JSON state
document and write a thresholded, deterministic-ish decision to the stage
result file. Code, not the model, owns facts: use this only for semantic
judgments, never for structural validity.

Requires decisionGate to be on in the instance config. In shadow mode the
model is still called and recorded but the reported decision is always
"uncertain", so a shadowed step never changes a run's outcome.

Result keys: decision (yes|no|uncertain|unavailable), probability, mode,
fallback, stateDigest. An uncertain or unavailable answer follows
decisionGate.fallback: fail exits 1; agent and escalate exit 0 so the
workflow can route to an agent or a human.
Flags:
  --name <id>         stable question name (letters, digits, - _ .)
  --question <text>   the yes/no question
  --true <text>       what "yes" means (optional)
  --false <text>      what "no" means (optional)
  --state-file <path> JSON file the question is about
  --accept <p>        yes at or above this probability (default from config, else 0.9)
  --reject <p>        no at or below this probability (default from config, else 0.1)
  --optional          when the gate is off or unreachable, report "unavailable" and exit 0

Advisory CI failure triage (opt-in, shadow first; the existing path is the fallback):
  --ci-log <path>     classify a failed CI log as flaky, real, infra or environment. Code
                      decides known facts first; otherwise the model sees only a redacted,
                      size-bounded excerpt. Result keys: class (unsure keeps today's path;
                      always unsure in shadow mode), predicted, source, digest.
  --ci-baseline <v>   code fact: pr-introduced or shared-baseline-failure
  --run-key <id>      record the prediction (or outcome) under this run identity
  --ci-outcome <c>    record the eventual cause (flaky|real|infra|environment) for --run-key
  --ci-matrix         report the confusion matrix of predictions joined to outcomes
Exit codes: 0 = decision written, 1 = failed, 2 = usage error.
~~~

**Examples**

~~~console
$ goobers decide --name complete --question "Does the summary cover the request?" --state-file handoff.json
~~~

## `goobers diagnostics`

collect redacted support evidence or classify one run

~~~text
Usage: goobers diagnostics <subcommand> [flags] [path]

Collect portable, redacted support evidence from this binary and an instance
directory alone — reading Goobers' own source must never be a prerequisite
for reading a Goobers incident.

Subcommands:
  bundle  write a redacted diagnostics archive (or --json to stdout)

  triage  classify one run before filing a Goobers defect

Default path is ".".
~~~

**Examples**

~~~console
$ goobers diagnostics bundle ./my-instance
$ goobers diagnostics triage --run 8f2c --json ./my-instance
~~~

## `goobers diagnostics bundle`

write a portable, redacted support bundle

~~~text
Usage: goobers diagnostics bundle [--run <id>] [--pr <number>] [--max-runs <n>] [--output <path>] [--json] [path]

Collect a portable, redacted support bundle from this binary and an instance
directory alone — no checkout of the Goobers source required, on this machine
or on the one that reads it.

The bundle carries the binary's build identity and contract surface (journal
schema, admitted DSL versions, every built-in stage command with the
capabilities it requires), daemon lifecycle, the loaded config generation and
its workflow/goober digests, declared credentials by NAME and SOURCE, and for
each run in scope its stage timeline, artifact metadata, selector decisions,
and decisive error in full.

It cannot contain a credential. Values are never resolved and never read:
a credential contributes its capability, source kind and source name only.
Agent transcripts and stage stdout are excluded wholesale rather than
filtered, and artifacts contribute metadata, not content. Everything that
does survive is then passed through the same secret-pattern net the journal
writes behind.

--output writes a gzipped tar (default `goobers-diagnostics-<instance>.tar.gz`
in the working directory); --json writes the machine-readable document to
stdout instead. Two collections of the same instance state produce identical
bytes apart from the collection timestamp.

Exit codes: 0 = bundle written, 1 = collection failed, 2 = usage error.
~~~

**Examples**

~~~console
$ goobers diagnostics bundle ./my-instance
$ goobers diagnostics bundle --run 8f2c --output /tmp/incident.tar.gz ./my-instance
$ goobers diagnostics bundle --pr 4123 --json ./my-instance
~~~

## `goobers diagnostics triage`

classify one run before filing a Goobers defect

~~~text
Usage: goobers diagnostics triage --run <id> [--json] [path]

Classify one failed run from the redacted diagnostics evidence Goobers can
collect from an instance directory. The output is a provider-neutral support
case verdict for intake surfaces; it does not file, comment on, or mutate any
issue. Ambiguous, contradictory, or incomplete evidence fails closed to
`insufficient_evidence` rather than becoming a Goobers defect candidate.

--json writes the versioned support-triage contract. Without --json, a short
human-readable verdict is printed.

Exit codes: 0 = triage written, 1 = collection failed, 2 = usage error.
~~~

**Examples**

~~~console
$ goobers diagnostics triage --run 8f2c --json ./my-instance
$ goobers diagnostics triage --run 8f2c ./my-instance
~~~

## `goobers docs-churn`

emit the docs-drift churn digest since the watermark (a connector stage)

~~~text
Usage: goobers docs-churn [--repo <dir>] [--workflow <name>] [--gaggle <name>] [--since <duration>] [--buffer-multiplier <float>] [--format churn-digest] [path]

Report the code churn since docs were last refreshed for the docs-updater
workflow (#1015). Reads and advances a durable per-(gaggle,workflow)
watermark under the instance's scheduler dir, and writes a versioned
churn-digest to GOOBERS_INPUT_resultFile when declared, else stdout.
[path] is the instance root (default $GOOBERS_INSTANCE_ROOT, else ".").

Exit codes: 0 = OK (including a clean no-work result), 1 = business error,
2 = usage/IO error.
~~~

**Examples**

~~~console
$ goobers docs-churn --format churn-digest
~~~

## `goobers doctor`

preflight a Kubernetes cluster, repository forge policy, or Windows antivirus exclusions

~~~text
Usage: goobers doctor --k8s [--instance <root>] [--kubeconfig <path>] [--context <name>] [--report text|json]
                          [--oidc-issuer <url>] [--registry <host>] [--egress <host:port,...>]
                          [--temporal-hostport <host:port>] [--temporal-namespace <name>]
                          [--overlay-dir <dir>] [--image-runtime docker|podman]
                          [--image-pull-policy always|never]
                          [--record-instance <root>] [--result-max-age <duration>]
                          [--image-tools <tool,...>] [--image-ca <root.pem>]
                          [--psa-namespaces <namespace,...>] [--psa-service-account <name>]
                          [--checks <id,...>] [--apiserver-endpoint <url>] [--timeout <duration>]
       goobers doctor --temporal-codec [--report text|json] [instance-root]
       goobers doctor --repo [--report text|json] [instance-root]
       goobers doctor --harness-auth [--report text|json] [instance-root]
       goobers doctor --av-exclusions [--report text|json] [--work-root <dir>] [instance-root]

--k8s preflights a target Kubernetes cluster against the documented
infrastructure shape (docs/design/k8s-infra-shape.md) before installing
Goobers on it — the install-time enforcement of that document (#668).

The --k8s check set, each row citing the shape-doc section it enforces:

  pod-security-admission optional #5284 rendered Linux/Windows stage pods (server dry-run)
  cluster-version    required  §1     cluster reachable, supported version
  network-none-dns    optional  D12    class DNS grants; dataplane UNVERIFIED
  networkpolicy-api  required  §5     NetworkPolicy API served (warn: enforcement unverified)
  rbac-install       required  §1/§3  permissions to install goobers-system
  rbac-gaggle        required  §3/§5  permissions to stamp per-gaggle namespaces
  storage-rwx        required  §4     instance-root StorageClass topology
  mixed-os-placement required  §7     Linux workloads cannot land on Windows nodes
  oidc-issuer        required* §1/§3  issuer discovery document reachable
  egress             required* §1/§5  outbound targets reachable from this host
  temporal-namespace required* §2/§4  configured Temporal namespace is registered
  temporal-worker-routing required* §2/§4 worker deployment routes tasks to live engine workers
  registry           optional  §1     registry reachable (host-side sanity)

  apiserver-ipblock-drift required §5 marked API egress IPs match the endpoint
  runner-class-capacity required §7 active runner pod requests fit a compatible node
  pod-health           required §2 every observed container is healthy
  otlp-signal-set      optional §4 currently unconfigured by this CLI
  overlay-pin-agreement required* #4298 remote base, image, and runner pins agree
  overlay-image-contract required* #4298 binary stamp, executable, PATH, and CA checks

Checks marked required* apply when their probe target is configured; left
unconfigured they report a skipped warn. Checks persist no cluster resources.
Required checks that cannot run report fail with the
reason — never a silent pass. Reference manifests expressing the same
requirements live under deploy/reference/ (#663).

--record-instance persists check outcomes in the instance journal for status.
--result-max-age sets their freshness window (default 2h); the cluster monitoring
CronJob owns scheduling. No recording occurs unless --record-instance is set.

--checks limits --k8s to the named check IDs; unknown or duplicate IDs are errors.
For a least-privilege drift monitor, use --checks apiserver-ipblock-drift.
That check inspects only egress policies labeled goobers.dev/apiserver-egress=true.
--apiserver-endpoint overrides the comparison endpoint when in-cluster service IPs
differ from the actual control-plane endpoint used by the network policy. It does
not change the authenticated Kubernetes client address.

pod-security-admission is informational: --psa-namespaces selects targets (default:
namespaces labeled goobers.dev/gaggle); --psa-service-account defaults to goobers-stage.
Each Linux/Windows dispatcher image pod is submitted with dryRun=All. The report
names current enforcement and admission errors. Baseline acceptance does not prove
restricted compatibility; custom templates need a separate dry-run.

--overlay-dir additionally renders the consumer overlay with kubectl and pulls
its pinned images using --image-runtime (default docker). Image checks run
temporary network-isolated containers and remove them afterwards. Use trusted
overlays/images only. Omitted --image-tools or --image-ca leaves that part
explicitly unchecked, never PASS. --timeout bounds each render/pull/probe.

--image-pull-policy never inspects cached artifacts only; it does not verify
the registry's current tag. Default always fails if the pull fails. A configured
memory high-water gate also requires gh API access to verify source ancestry.

networkpolicy-api warns even when the API is served: a served API is only a
correlate of enforcement — a CNI can serve it and still ignore policies
silently. This check is API-discovery only; enforcement can only be proven
by a denied attempt from an in-cluster negative control, never by doctor
--k8s alone.

--temporal-codec reports per-instance opt-in and strict mode without probing keys.
--k8s --instance <root> applies the instance Temporal TLS and payload codec.

temporal-worker-routing compares the "goobers" worker deployment's current and
ramping traffic shares with the builds polling the engine task queue
(engine.taskQueue with --instance, else goobers-engine). It fails when no live
worker serves any share, warns when a share has no live worker, a live build
that is not draining gets none, or routing cannot be read, and hints the
Temporal CLI command to run. It never changes the routing itself.

--repo diffs each configured repo's declared forge-policy manifest
(<instance-root>/instance.yaml repos[].policy: required merge method,
merge-queue requirement, required status checks — issue #916, Tier 4 of
#903) against its live GitHub state. Repos with no policy declared are
skipped. Token-scope introspection is reported as unavailable when GitHub
does not expose it (fine-grained PAT / GitHub App tokens) — never inferred
from a failed call. instance-root defaults to ".".

--harness-auth reports credential-free Copilot harness authentication state
for the configured launcher/profile: authenticated, signed-out, or unknown,
plus executable, version when available, runner, and profile directory.

--av-exclusions lists every directory Goobers writes and immediately reads
back — the set real-time antivirus scanning on Windows must exclude, or a
scan holding a handle on a just-written file surfaces minutes later as an
unrelated git "Permission denied" (#3480, #3161–#3164). The list is
derived from the same path code the daemon (instance root, run journals,
scheduler ledger, blob store, workcopies, TEMP), the worker (--work-root,
which applies to this mode only, and its workcopies/scratch subtrees) and
a Windows stage pod (C:\workspace, the tmp:ephemeral TEMP, the container
user's profile) actually use, so it cannot drift from what the binary
writes. Each gaggle's own spec.workcopies.root is enumerated separately,
since it beats the instance-wide one and may name any drive; when config/
cannot be read, that is reported rather than passed off as no gaggles.
On a Windows host it also reads
Microsoft Defender's exclusion list (Get-MpPreference, read-only) and
reports each directory as excluded, not-excluded, or unknown; elsewhere
it lists the set and reports unknown. ADVISORY: exit 0 whatever the
coverage — an organisation-wide AV policy is the operator's to set, and
nothing here changes it. Declare the answer on each windows runner as
provides.windows.avExclusionsVerified (validate warns RNR006 without it).

--report json emits the stable machine-readable report; text (default)
prints a human-readable table (--k8s), per-repo findings (--repo), or the
per-directory coverage list (--av-exclusions).

Exit codes: 0 = conformant (warns allowed for --k8s; always for
--av-exclusions), 1 = a required check failed or drift was found,
2 = usage/IO error.
~~~

**Examples**

~~~console
$ goobers doctor --k8s
$ goobers doctor --k8s --report json --oidc-issuer https://login.example.com/tenant/v2.0
$ goobers doctor --av-exclusions --report json ./instance
~~~

## `goobers down`

request a live daemon's graceful drain-shutdown from a separate terminal

~~~text
Usage: goobers down [path]

Request a live `goobers up` daemon for this instance to perform the
same graceful drain-shutdown SIGINT/SIGTERM already trigger, from a
separate terminal or from automation. No daemon HTTP API, port, or
auth surface is required or added. Exits 0 once the shutdown request
has been delivered — the daemon picks it up and begins draining on its
next sweep. With no live daemon for this instance, fails fast with a
clear message rather than hanging. Exit codes: 0 = shutdown requested,
1 = no live daemon found, 2 = usage/IO error.
A supervisor restarts the daemon at boot or logon; to keep work paused,
see docs/guides/desired-concurrency-and-pause.md.
~~~

**Examples**

~~~console
$ goobers down
$ goobers down ./instance
~~~

## `goobers e2e`

check the Goobernetes distributed e2e proof harness's assertions against a recorded run

~~~text
Usage: goobers e2e verify [flags]
       goobers e2e kill-inject [flags]

verify:      check the Goobernetes S1-S9 distributed e2e proof harness's
             assertions (#3517) against one already-completed run's
             recorded data.
kill-inject: perform one live S6 kill-matrix cell (pod-kill) against a
             real cluster (#3513).
~~~

## `goobers e2e kill-inject`

perform one live S6 kill-matrix cell (pod-kill) against a real cluster

~~~text
Usage: goobers e2e kill-inject --run <run-id> --stage <stage-name>
       --stage-class builtin --namespace <k8s-namespace>
       [--poll-timeout <duration>] [--out <record.json>]

Perform ONE live S6 kill-matrix cell (#3513/#3517, goobernetes-smoke.md §4
S6) against a real cluster: pod-kill only, one stage class per invocation.
This is the minimal live CellDriver implementation — it does not run the
full six-cell matrix (RunKillMatrix), and it does not implement node-kill.

--stage names the REAL workflow stage (e.g. "probe-builtin") whose currently
running pod should be killed; --stage-class records which of S6's three
abstract classes (builtin, agentic, local-ci) that stage plays, for the
emitted record only.

Finds the target pod by label selector (goobers.dev/run=<run-id>,
goobers.dev/stage=<stage>) — the same labels every dispatcher-created stage
pod carries (internal/dispatcher.LabelRun/LabelStage) — NOT by asking the
daemon: its read API defaults to loopback-only and cannot be reached from
outside its own pod. No kubectl exec anywhere.

Procedure:
  1. Poll for a Running pod matching the label selector.
  2. Delete it via the Kubernetes API (client-go — in-cluster config when
     running as a pod, else standard kubeconfig loading), in --namespace.
  3. Poll the same selector for a DIFFERENT pod (the dispatcher's retry) to
     appear.
  4. Emit one internal/e2e.CellInjectionRecord as JSON — to --out, or
     stdout. InterruptedAttempt/SuccessorAttempt are built from pod data
     only (name, labels, phase, node) — thinner than the journal-sourced
     StageAttempt goobers e2e verify produces, and RunCompletedSuccessfully
     is always false here: no pod carries the overall run's terminal phase,
     only its own stage's outcome, so this command does not guess it.
     Rendering S6's actual pass/fail verdict needs this record combined with
     the run's journal-sourced data separately.

--poll-timeout bounds BOTH polling phases independently (default 10m each) —
this command fails loudly on timeout rather than hanging forever; a partial
record (injection performed, no successor observed yet) is still emitted
with RunCompletedSuccessfully=false, since D5 requires every injection be
recorded even when the retry hasn't landed by the time this command gives up.

Exit codes:
  0 = injection performed and a successor pod was observed
  1 = injection performed but no successor pod appeared within
      --poll-timeout — the record is still emitted
  2 = usage / IO / Kubernetes API error, or the target pod never appeared
      within --poll-timeout (nothing was injected, no record produced)
~~~

**Examples**

~~~console
$ goobers e2e kill-inject --run <run-id> --stage probe-builtin --stage-class builtin --namespace gaggle-goobers
~~~

## `goobers e2e verify`

verify the Goobernetes S1-S9 e2e proof harness against one completed run's recorded data

~~~text
Usage: goobers e2e verify --run <run-id> [--gaggle <name>] [--expected <topology.json>] [--out <bundle.json>] [path]
       goobers e2e verify --print-runner-class <restriction[,restriction...]>

Verify the Goobernetes S1-S9 distributed e2e proof harness's assertions
(#3517, docs/design/goobernetes-smoke.md) against one already-completed
run's recorded data — StageAttempt placement provenance and the run
journal, fetched the same way `goobers trace` and `goobers runs list` do. This
command drives no cluster, applies no workflow, and kills nothing. It
verifies a run that already happened; a separate, infra-side orchestration
(outside this repo, likely shell) produces the run and calls this command
afterward.

PURE FUNCTION, RE-RUNNABLE FROM ITSELF (goobernetes-smoke.md §5 rule 4):
every verdict is computed from the run's on-disk journal (via the read
side), --expected, and whatever captures --expected inlines — never a
cluster, network, or other live dependency. The emitted bundle records
--expected's own path (Collateral.S8CapturePath/S9ProbeOutputPath, when
those items were checked) alongside the run's journal directory
(Collateral.RunJournalPaths), so every verdict is re-derivable offline
from the bundle plus those two paths alone.

Always checked, from the run's recorded data alone:
  S1        fresh pod per stage attempt, never reused
  S2        at least one Linux and one Windows stage attempt, run completed

Checked only when --expected supplies the needed data; skipped (not
recorded as a failure) otherwise:
  S8        a live portal/SSE observation of a stage transition, timestamped
            before the run's terminal event (needs "liveVisibility"). A
            JOURNAL timestamp cannot stand in for this: a closed-run
            projection has the same early stage.started/stage.finished
            times a genuine live capture would, so it is blind to exactly
            the failure mode S8 exists to catch (terminal-only visibility)
            — per goobernetes-smoke.md §5 rule 2, an observer that was not
            actually exercised is never a pass. Supply the consumer's own
            recorded portal/SSE capture, or S8 is skipped, never passed.
  ARCH11-7  no ledger-touching stage attempt placed on Windows (needs
            "ledgerTouchingStages")
  ARCH11-8  a declared capability gap was caught (needs "capabilityGap")
  S9        the network:allowlist negative-control triple (needs
            "negativeControl")

--expected DECLARES INTENDED TOPOLOGY — what the operator meant to deploy,
or what the workflow's own DSL declares should happen — never a restatement
of the run's actual recorded data (that would be circular: checking the
run against a description of itself). A mismatch between --expected and
the recorded run is a real FINDING (an item FAILS), never a usage error:

  {
    "liveVisibility": {
      "source": "portal",
      "observations": [
        {"stage": "implement", "transition": "started", "observedAt": "2026-08-01T12:00:01Z"}
      ]
    },
    "ledgerTouchingStages": ["implement"],
    "capabilityGap": {
      "wantUnsatStage": "windows-only-stage",
      "unsatisfiableStages": [
        {"stage": "windows-only-stage", "kind": "requirement", "diagnostic": "..."}
      ]
    },
    "negativeControl": {
      "denial":                            {"endpoint": "blocked.example.com:443", "exitCode": 28},
      "positiveControl":                   {"endpoint": "allowed.example.com:443", "exitCode": 0},
      "modelEndpoints":                    ["api.anthropic.com"],
      "controlVantage":                    {"endpoint": "blocked.example.com:443", "exitCode": 0},
      "restrictedRunnerRestrictions":      ["network:allowlist"],
      "controlVantageRunnerRestrictions":  []
    }
  }

negativeControl's two "...Restrictions" fields name the RESTRICTION EFFECTS
(the same closed vocabulary a runners: inventory entry declares) of the
Denial/PositiveControl leg's restricted runner and the ControlVantage leg's
second runner, not a runner-class LABEL VALUE — this command GENERATES that
value itself via internal/runnercap.RunnerClassValue (delivery decision
015, the dispatcher's own stamping function), the same way
--print-runner-class does, so a topology file never hand-transcribes a
class string that could drift from what the dispatcher actually stamps.
Use --print-runner-class <restriction[,restriction...]> to see the derived
value before authoring a topology file; it needs no --run, no instance
root, and touches no cluster.

S3-S7 (declared-edge handoff, artifact materialization, repass, write-API
trigger/escalation, and the S6 kill matrix) need a live topology-driving
orchestration to produce their evidence and are not checked by this
command — see internal/e2e's per-item doc comments.

--out writes the evidence bundle (internal/e2e.Bundle, JSON) there; default
is stdout. Exit codes distinguish "the design/system is broken" from "the
observer machinery is broken" — opposite responses (D4/§5 rule 2's
invalid-is-never-a-pass rule applied to the driver's own control flow):
  0 = every checked item PASSED
  1 = at least one item FAILED (act on the design — this wins even if an
      INVALID item is also present; it still appears in the bundle)
  2 = usage / IO / --expected parse error / run or gaggle did not resolve
      (the command itself could not run at all — no bundle was produced)
  3 = at least one item was INVALID and none FAILED (the observer
      machinery broke, not necessarily the product — fix instrumentation
      and re-run; includes an item --expected asked this invocation to
      check but that came back unproven)
~~~

**Examples**

~~~console
$ goobers e2e verify --run <run-id>
$ goobers e2e verify --run <run-id> --expected topology.json --out bundle.json
$ goobers e2e verify --print-runner-class network:allowlist
~~~

## `goobers elect-lander`

elect the landing PR among a merge-review cohort (a workflow stage)

~~~text
Usage: goobers elect-lander [--gate name] [path]

Read the holistic review gate's Verdict from this run's journal and, when
it is entirely cross-PR-ordering asks and the selected PR is the elected
lander of its overlap cluster (lowest PR number), emit elected=true to
route the PR into merge-pr; otherwise emit elected=false to route it to
apply-verdict. Advisory-mode PRs are never elected. Requires selectedNumber
and advisoryMode (inputsFrom gather-sibling-context).
Exit codes: 0 = decided (elected or not — both normal), 1 = business
error, 2 = usage/IO error.
~~~

**Examples**

~~~console
$ goobers elect-lander
~~~

## `goobers escalations`

list escalated runs newest first

~~~text
Usage: goobers escalations [--json] [--limit=<n>] [--since=<time>] [--api=<url>] [path]
       goobers escalations show [--json] [--include-verdict] [--api=<url>] <run-id> [path]
       goobers escalations resolve --resolution=approve|deny|redirect [flags] <run-id> [path]

List escalated runs newest first. Use `escalations show` to inspect an
escalation cause and the artifacts available before and after each stage,
and `escalations resolve` to approve, redirect, or deny one. The list is
bounded to 50 runs by default; use --limit 0 only when an explicit full scan
is acceptable.
~~~

**Examples**

~~~console
$ goobers escalations
$ goobers escalations --json
~~~

## `goobers escalations resolve`

resolve an escalated run through the daemon's HITL plane

~~~text
Usage: goobers escalations resolve --resolution=approve|deny|redirect [--gate=<gate>] [--decision=<name>]
                                  [--rationale=<text>] [--actor=<identity>] [--api=<url>] <run-id> [path]

Resolve an escalated run through the daemon's HITL plane: approve resumes
it through the escalated gate's pass branch, redirect resumes it through a
chosen decision branch, and deny records the escalation resolved-denied and
leaves the run terminal. approve and redirect name the escalated gate with
--gate; redirect also names the branch with --decision. deny and redirect
require --rationale. The actor, resolution, and rationale are recorded in
the run journal.
GOOBERS_API_TOKEN supplies a bearer token when API auth is enabled, and
--api (or $GOOBERS_DAEMON_API) reaches a daemon that does not share this
filesystem, such as one running in another pod.

Exit codes: 0 = resolution accepted, 1 = resolution refused, 2 = usage/transport error.
~~~

**Examples**

~~~console
$ goobers escalations resolve --resolution approve --gate review <run-id>
$ goobers escalations resolve --resolution deny --rationale="not worth it" <run-id>
~~~

## `goobers escalations show`

show escalation cause, verdict, and per-stage artifact timeline

~~~text
Usage: goobers escalations show [--json] [--include-verdict] [--api=<url>] <run-id> [path]

Show an escalation's structured cause and per-stage artifact timeline.
Use --include-verdict to include reviewer verdict rationale and findings.
~~~

**Examples**

~~~console
$ goobers escalations show <run-id>
$ goobers escalations show --include-verdict <run-id>
~~~

## `goobers examples`

browse canonical workflow examples embedded in the binary

~~~text
Usage: goobers examples <list|show> [name]

Browse the canonical workflow examples embedded in this binary. No source
checkout or instance root is required.

Commands:
  list         print the available example names and descriptions
  show <name>  print an example's exact Workflow YAML

Run `goobers examples list -h` or `goobers examples show -h` for details.
~~~

**Examples**

~~~console
$ goobers examples list
$ goobers examples show implementation
~~~

## `goobers examples list`

list canonical embedded workflow examples

~~~text
Usage: goobers examples list

Print the canonical embedded workflow examples, one per line, as the
example name followed by its one-line description. Pass a name to
`goobers examples show` to print its YAML.

Exit codes: 0 = listed, 1 = embedded catalog error, 2 = usage error.
~~~

**Examples**

~~~console
$ goobers examples list
~~~

## `goobers examples show`

print a canonical embedded workflow example

~~~text
Usage: goobers examples show <name>

Print the exact canonical Workflow YAML embedded in this binary. Use
`goobers examples list` to discover names. No source checkout or instance
root is required.

Exit codes: 0 = printed, 1 = unknown name or embedded catalog error,
2 = usage error.
~~~

**Examples**

~~~console
$ goobers examples show implementation
~~~

## `goobers explain`

project field facts from an embedded JSON Schema

~~~text
Usage: goobers explain [--human] <selector>

Project field guidance from the embedded schema and feature registries using
a dotted or slash-
separated selector such as goober.spec.capabilities or
workflow/spec/gates[]/evaluator. Array elements use []. Output includes the
field purpose, type, allowed values, lifecycle, and a schema-grounded example.
JSON is the default; --human prints a terminal rendering. Exit codes: 0 = OK,
1 = unknown selector or output error, 2 = usage error.
~~~

**Examples**

~~~console
$ goobers explain goober.spec.capabilities
$ goobers explain --human workflow.spec.gates[].evaluator
~~~

## `goobers features`

list the workflow-DSL features this build supports

~~~text
Usage: goobers features [--json] [--dsl-version <version>] [--used] [path]

List the workflow-DSL features this build understands by DSL version,
including each feature's support level (preview/ga/deprecated/removed).
Use --dsl-version to scope the matrix to one declared version. This reads
the same registry and SupportMatrix the committed
docs/feature-matrix.md is generated from, so the two never disagree.

With --json, emit a versioned feature-discovery envelope instead of the
human-readable table. With --used, list only the features the instance at path (default ".")
actually references across its workflows and goobers — the subset that
instance's config exercises. Exit codes: 0 = OK, 1 = invalid instance
config, 2 = usage/IO error.
~~~

**Examples**

~~~console
$ goobers features
$ goobers features --json --dsl-version 2.0
$ goobers features --used
~~~

## `goobers file-issues`

file a validated nominations artifact as deduped, budgeted issues (a workflow stage)

~~~text
Usage: goobers file-issues [--check] [path]

file-issues is the nomination workflows' deterministic issue filer —
TBH-1 #2251's first slice, built on the decomposition binding (a typed
goobers.dev/nominations/v1 artifact, a digest-bound check, a publisher
that owns every goobers:* label). The finder proposes area/type labels
and evidence; this stage dedupes by body marker against every issue
carrying the nominated label, excludes anything flake-watch already
fingerprints, enforces maxPerRun, and creates issues with a retry-safe
idempotency key.

file-issues files GitHub issues only. It refuses any other repository
provider (Azure DevOps, Gitea) with an error, so work nomination is not
available there.

goobers:approved (the SEC-047 trust label) is applied on one condition
only (decision 004): the nomination's evidence names a finding — a go
vet diagnostic, a golangci-lint issue (linter + file + line) or a go
test failure (package + test) — that the deterministic signalsStage's
stdout artifact of THIS run contains byte for byte, as parsed by this
stage from the run journal; plus riskClass low, type:bug, one package,
no load-bearing path, no needs-human trigger, and no open or recently
closed nominated issue naming the same finding (a body marker the
filer computes from the finding, not the model's dedupeKey), nor an
earlier nomination of the same artifact naming it. autoApprove=
deterministic-only (exactly; default never) opts in and the label is
added with the github:issues:approve credential only.
Everything else files unapproved with the reasons in the result. The
journal read goes through the run-scoped journal plane, so a dispatched
stage pod confirms against the same artifact a daemon host does; a
half-configured plane is a hard failure, and a run whose signals stage
recorded nothing simply approves nothing and says so.

With --check, only validate the artifact and run the read-only dedupe
scan (github:issues:read); nothing is created. The write path must be
bound to a --check that marked this artifact valid: wire the check
stage's nominationsDigest output to the checkDigest input (inputsFrom),
or point checkFile at its result, or run on a self runner where the
checkStage's recorded result is in the run journal.

Inputs: nominationsFile (nominations.json), producerStage (triage),
backlogLabel (required), partitionLabel (required), maxPerRun (3),
dedupeWindowDays (21), nominatedLabel, autoApprove (never), signalsStage
(collect-repo-signals), checkDigest, checkFile (nomination-check.json),
checkStage (validate-nominations), resultFile (filed-nominations.json).
Exit codes: 0 = filed or checked / 1 = business or provider error / 2 = usage error.
~~~

**Examples**

~~~console
$ goobers file-issues --check
$ goobers file-issues
~~~

## `goobers fix`

mechanically migrate workflows to a target dslVersion, one step at a time (DVL-6)

~~~text
Usage: goobers fix (--to <version> | --instance-schema | --rollback) [--write] [--allow-policy-expansion] [path]

Exactly one mode is required per invocation.

--to <version> mechanically migrates workflows; --instance-schema repairs
instance.yaml's schema revision. They are separate remedies over separate
files, so they are never combined in one run.

Mechanically migrate every workflow under an instance root (default path
".") from its current dslVersion to <version>, one registered version
step at a time (DVL-6). Prints a reviewable unified diff per changed
workflow file by default; --write applies the diff to each file in
place instead. Refuses a workflow that is already at <version>, and
refuses any jump for which no direct one-step migration is registered —
chain multiple `fix` invocations for a multi-step upgrade, never a
silent multi-step rewrite. Never runs automatically; this is always an
author-run, reviewable change. Exit codes: 0 = migrated (or nothing to
migrate), 1 = one or more workflows could not be migrated,
2 = usage/IO error.

DSL 2.0 to 2.1 is an opt-in PREVIEW migration. Watcher comment-on-issue
additions are listed in the diff; --write requires --allow-policy-expansion
when new actions are added. The diff also includes each Workflow's required
metadata.annotations goobers.dev/allow-preview-features: "true" opt-in.
--to 2.1 --write accepts this displayed preview target. Authored opt-outs
are refused; Instance/Gaggle settings stay unchanged.
2.1 writes save one bounded .dsl21-migration-backup.json outside config.
--rollback restores its original bytes, refusing modified destinations.
After acceptance, archive/remove that backup before another migration.

--instance-schema is the one-line remedy for the instance.yaml load
refusal "runners: requires schemaVersion 2" (#4217): a config that
declares a runners: inventory must also declare the schema revision that
introduced it, so an older binary refuses the file outright instead of
loading it and silently dropping the whole inventory. It inserts
"schemaVersion: 2" after the apiVersion:/kind: header and changes
nothing else — comments, ordering and formatting survive byte for byte,
because this repairs a file the strict loader currently refuses to parse.
A schemaVersion line that is present but wrong is reported, never
rewritten: that is a deliberate operator value, not an omission. Prints a
diff by default; --write applies it. Cannot be combined with --to.
~~~

**Examples**

~~~console
$ goobers fix --to 2.0
$ goobers fix --to 2.0 --write ./instance
$ goobers fix --instance-schema --write ./instance
~~~

## `goobers fleet`

associate this instance with a Fleet service (experimental; superseded)

~~~text
Usage: goobers fleet <join|status|leave> [flags] [path]

Experimental and superseded embedded Fleet connector: opt-in and locally
operable, but not the supported production path. This connector remains
provider-neutral and preserves Fleetless local operation; it does not add a
hosted Fleet transport or Fleet-owned authorization to the repository.

Associate a local Goobers instance with a Fleet service, inspect its durable
connection state, or remove the association. Fleet identity and credentials
are stored outside the instance root so copying an instance does not clone its
identity.
~~~

**Examples**

~~~console
$ goobers fleet join --url https://fleet.example
$ goobers fleet status
$ goobers fleet leave
~~~

## `goobers fleet join`

discover and enroll this instance with a Fleet service (experimental; superseded)

~~~text
Usage: goobers fleet join --url <url> [--enrollment-token-file <path>] [--grant-local-admin | --no-grant-local-admin] [--projection <name>] [path]

Experimental and superseded embedded Fleet connector. Discover and enroll an
instance with a Fleet service. By default the one-time enrollment grant is read
from a protected terminal prompt and never accepted as a command-line value.
--enrollment-token-file supports automation and is accepted only when the file
is private to its owner.

When discovery advertises a local administrator principal, interactive use
offers an explicit instance:read self-grant. Noninteractive use must choose
--grant-local-admin or --no-grant-local-admin. An empty ACL always requires an
explicit opt-out or interactive confirmation.

--projection grants a data projection to the Fleet association and may be
repeated. Supported projections: labs.workflowFeatures.
~~~

**Examples**

~~~console
$ goobers fleet join --url https://fleet.example
$ goobers fleet join --url https://fleet.example --enrollment-token-file ./grant.txt --grant-local-admin
~~~

## `goobers fleet leave`

remove this instance's Fleet association and protected secrets (experimental; superseded)

~~~text
Usage: goobers fleet leave [path]

Experimental and superseded embedded Fleet connector. Remove the Fleet
association, private key, and bearer credential. A running daemon observes the
removal and stops reconnecting.
~~~

**Examples**

~~~console
$ goobers fleet leave
~~~

## `goobers fleet status`

show durable Fleet registration and connection state (experimental; superseded)

~~~text
Usage: goobers fleet status [--json] [path]

Experimental and superseded embedded Fleet connector. Show the durable Fleet
registration, connection, heartbeat, projection, ACL version, and credential expiry state.
Private key and bearer credential material are never printed.
~~~

**Examples**

~~~console
$ goobers fleet status
$ goobers fleet status --json
~~~

## `goobers fluid-ui-request`

load a Labs Fluid UI request or validate its customization candidate (a workflow stage)

~~~text
Usage: goobers fluid-ui-request (--load | --validate) [path]

fluid-ui-request is the fluid-ui-customize workflow's deterministic stage
(Labs Fluid UI, docs/labs-fluid-ui.md).

--load writes the ID of the request this run serves (never its text), the
requester's current portal.customization/v1 document and the surface to
the result file, for the propose stage to read. The daemon binds the run to
its request when the trigger is accepted; --load waits briefly for that
binding.

--validate reads the propose stage's candidate and classifies it as a
valid customization, an explicit unsupported request, or invalid output
(repassable once, with its validation errors). It never applies anything:
the daemon re-validates the candidate and the user applies it.

Exit codes: 0 = result written (an invalid candidate is not an error) /
1 = IO or binding error / 2 = usage error.
~~~

**Examples**

~~~console
$ goobers fluid-ui-request --load
$ goobers fluid-ui-request --validate
~~~

## `goobers gaggle`

export or import sanitized portable gaggle bundles

~~~text
Usage: goobers gaggle export|import [flags]

A team or bounded workforce: its project/backlog connections, goobers, and workflows.

Export or import a sanitized, portable gaggle bundle. Bundles contain only
declarative gaggle, workflow, stage, Goober, instruction, skill, repository
reference, and provenance data. Structured credentials and runtime state are
excluded; companion text with recognized credential or local-path shapes is refused.
~~~

**Examples**

~~~console
$ goobers gaggle export example
$ goobers gaggle import --name copied-example example.bundle.json
~~~

## `goobers gaggle export`

export a sanitized portable gaggle bundle

~~~text
Usage: goobers gaggle export [--output <file>] <gaggle> [path]

Validate the source configuration and write a deterministic JSON bundle.
The digest is stable for unchanged sanitized definitions; exportedAt is not
part of the digest. Without --output, write the bundle to stdout.
~~~

**Examples**

~~~console
$ goobers gaggle export example
$ goobers gaggle export --output example.bundle.json example ./instance
~~~

## `goobers gaggle import`

atomically create a gaggle from a validated bundle

~~~text
Usage: goobers gaggle import --name <destination-name> <bundle-file> [path]

Validate the complete bundle and destination repository authorizations before
atomically creating a new gaggle. The source remains unchanged. Any schema,
digest, reference, name-conflict, authorization, validation, or write failure
leaves the destination configuration unchanged.
~~~

**Examples**

~~~console
$ goobers gaggle import --name copied-example example.bundle.json ./instance
~~~

## `goobers gate-removal-guard`

block a tutor run that removes/loosens its own flagged gate without proof (a workflow stage)

~~~text
Usage: goobers gate-removal-guard [--config-repo] [path]

With --config-repo (TUT-A8) the guard inspects the instance config
repository checkout (configRepoDir input, default "config-repo") against
the workflowSource ref instead of the stage worktree.

Block a tutor run whose drafted change removes or loosens the specific
gate its own finding flagged as noisy, unless the finding cites
independent proof the gate is dead. Runs after draft-change, before
validate-config, reading the analyze stage's finding.md from the run
journal and diffing every changed workflow YAML file against base.
A finding unrelated to gate noise, or a diff that doesn't touch the
named gate, is a no-op pass-through.
Exit codes: 0 = clear (or nothing to check), 1 = blocked, 2 = usage/IO error.
~~~

**Examples**

~~~console
$ goobers gate-removal-guard
~~~

## `goobers gather-ci-failures`

add failing CI diagnostics to a remediation brief (a workflow stage)

~~~text
Usage: goobers gather-ci-failures [path]

Enrich this run's remediation brief with failing check names,
conclusions, summaries, and annotations. Passing CI leaves the brief
unchanged and performs no provider API calls. On GitHub and Gitea raw
job logs are never fetched: their per-check volume bound is 0 bytes.
On Azure DevOps each failing build or status policy is traced to its
build, and the build's failed jobs and tasks are reported with their
issues and a bounded excerpt of each failed step's log; every check's
summary grades its evidence (complete, partial_bound, partial_provider,
unsupported, failed or stale), so an external status or a missing log
is explicit. [path] is the instance root, defaulting to
GOOBERS_INSTANCE_ROOT. Exit codes:
0 = evidence gathered (or passing-CI no-op), 1 = business error,
2 = usage/IO error.
~~~

**Examples**

~~~console
$ goobers gather-ci-failures
~~~

## `goobers gather-implement-context`

load first-pass implementation review and hot-file context (a workflow stage)

~~~text
Usage: goobers gather-implement-context [path]

Emit bounded first-pass implementation context: the shipped merge-review
verdict taxonomy and a hot-file map aggregated from currently-open goober
pull requests plus exact base-sync conflict files journaled in the last 30
days. The result is a workflow-stage artifact carried to implement
through the runner's ordinary contextPointers path. maxHotFiles defaults
to 100 and is capped at 500. Exit codes: 0 = context gathered (an empty
hot-file map is valid), 1 = business/provider/journal error, 2 = usage/IO
error.
~~~

**Examples**

~~~console
$ goobers gather-implement-context
~~~

## `goobers gather-issue-context`

add originating issue bodies to a remediation brief (a workflow stage)

~~~text
Usage: goobers gather-issue-context [path]

Read this run's latest remediation brief, resolve the selected PR's
Fixes/Closes/Resolves issue references, and replace only the brief's
gatherIssueContext section with the originating issue bodies. Missing
PRs, absent references, and referenced issues that no longer resolve
produce an empty issues list rather than failing the remediation cycle.

With the parentTraversal input set to true, the section also carries
gatherIssueContext.ancestry: the originating issues' provider-native
parents (Azure DevOps Hierarchy-Reverse links, read in one workitemsbatch
call per level; GitHub sub-issue parents), bounded by parentMaxDepth
(default 3, at most 10) and parentMaxItems (default 10, at most 100).
parentIncludeTypes (comma-separated, any type by default) selects the
work-item types serialized, parentFields the fields (default Azure DevOps
description and acceptance criteria; GitHub body), each cut to
parentMaxFieldBytes (default 4096). parentCrossProject is deny (default)
or allow. Cycles, bounds, denied or missing parents are listed as
omissions and never fail the stage; a provider with no parent relation
reports status unsupported. Traversal is off by default.

[path] defaults to GOOBERS_INSTANCE_ROOT. Exit codes: 0 = issue context
gathered (possibly empty), 1 = business/provider/journal error, 2 =
usage/IO error.
~~~

**Examples**

~~~console
$ goobers gather-issue-context
~~~

## `goobers gather-pr-context`

pr-remediation entrypoint: select and load a PR's context (a workflow stage)

~~~text
Usage: goobers gather-pr-context [path]

Select one open, goober-authored PR labeled goobers:needs-remediation
or reporting failing CI, falling back to a PR behind its base only when
neither stronger signal is present. A run dispatched for one pull
request (goobers run --pr, or a pull_request webhook delivery) selects
that PR and no other, and reports no-work naming the reason when it is
not selectable. Check out its branch into this stage's worktree and
load the latest merge-review verdict + PR-thread
comments + whether the base has advanced since this PR branched, writing
the versioned remediation-brief artifact to the declared result file.
[path] is the instance root (matching
pr-select/apply-verdict), defaulting to GOOBERS_INSTANCE_ROOT; git
operations run against the stage's actual worktree (the process's
current directory), not path — same split push-branch already relies
on. Exit codes: 0 = context gathered (or no-work if no PR is eligible),
1 = business error, 2 = usage/IO error.
~~~

**Examples**

~~~console
$ goobers gather-pr-context
~~~

## `goobers gather-review-threads`

add native reviews and anchored inline threads to a remediation brief (a workflow stage)

~~~text
Usage: goobers gather-review-threads [path]

Read this run's latest remediation brief and replace its gatherReviewThreads
section with native review bodies and inline review comments, refresh its
general PR comments from the same read, and pin all of it in an immutable
feedbackSnapshot (goobers.dev/pr-feedback-snapshot/v1) that later stages
compare against before acting on the feedback. File, line, side,
diff-hunk, resolved, and outdated metadata are preserved so the remediator
can distinguish live feedback from stale threads. A pull request that is
no longer at this run's selected head ends the run as a stale-selection
no-work. [path] defaults to GOOBERS_INSTANCE_ROOT. Exit codes: 0 = review
context gathered (possibly empty) or no-work, 1 = business/provider/journal
error, 2 = usage/IO error.
~~~

**Examples**

~~~console
$ goobers gather-review-threads
~~~

## `goobers gather-sibling-context`

load other open PRs as review evidence (a workflow stage)

~~~text
Usage: goobers gather-sibling-context [--no-cache] [--no-verdict-cache] [path]

Load the other open PRs' touched files + state as
evidence for the holistic review (a workflow stage, follows
pr-select). authorScope=any permits an outside-headPrefixes selection and
requires pr-select's advisoryMode output. Managed selections retain their
namespace-wide goober sibling set; advisory selections see every open PR.
Requires selectedNumber from Task.InputsFrom. Sibling files are memoized
per head SHA under the instance scheduler dir, while check state is
always refreshed; --no-cache bypasses the file memo entirely (neither
read nor written) to force a fully fresh gather. Separately, this stage
also computes the selected PR's
reviewDigest and checks the PR's own most recent verdict comment for a
matching one (issue #523's verdict-level cache) — a match is emitted as
cachedVerdictJson, letting the runner skip the reviewer gate's LLM call
entirely. For a managed PR, however, a matching fail verdict is marked
stale and not emitted when an operator has cleared goobers:merge-escalated,
so the stage forces a fresh review instead; --no-verdict-cache skips that
lookup, always forcing a fresh review. It also resolves the selected PR's
base drift deterministically (selectedBaseDrift: current|behind|unknown,
with selectedMergeBaseSha/selectedBaseTipSha) so the reviewer is told
whether the base moved instead of inferring it, and lists as
standingFindings the findings an earlier review raised on the selected
head that no later review resolved or rejected, for the reviewer to
answer (#5890). Exit codes: 0 = context
gathered (possibly empty — no siblings is not an error), 1 = business
error, 2 = usage/IO error.
~~~

**Examples**

~~~console
$ goobers gather-sibling-context
~~~

## `goobers harness`

inspect or manage harness lifecycle operations

~~~text
Usage: goobers harness auth copilot status [path]
       goobers harness auth copilot login [path]
       goobers harness auth copilot logout [path]

Inspect or delegate Copilot harness authentication using the same configured
command, environment policy, model-credential precedence, and launcher
preflight path used before agentic stages. Status output is credential-free:
it reports authenticated, signed-out, or unknown with the selected executable,
version when available, runner, and profile directory. Login delegates to the
native Copilot CLI login flow. Logout reports unsupported for current direct
Copilot CLI installations instead of clearing the wrong profile.
~~~

**Examples**

~~~console
$ goobers harness auth copilot status
$ goobers harness auth copilot login
~~~

## `goobers harness auth`

inspect or manage harness authentication

~~~text
Usage: goobers harness auth copilot status [path]
       goobers harness auth copilot login [path]
       goobers harness auth copilot logout [path]

Inspect or delegate Copilot harness authentication using the same configured
command, environment policy, model-credential precedence, and launcher
preflight path used before agentic stages. Status output is credential-free:
it reports authenticated, signed-out, or unknown with the selected executable,
version when available, runner, and profile directory. Login delegates to the
native Copilot CLI login flow. Logout reports unsupported for current direct
Copilot CLI installations instead of clearing the wrong profile.
~~~

## `goobers harness auth copilot`

inspect or manage Copilot harness authentication

~~~text
Usage: goobers harness auth copilot status [path]
       goobers harness auth copilot login [path]
       goobers harness auth copilot logout [path]

Inspect or delegate Copilot harness authentication using the same configured
command, environment policy, model-credential precedence, and launcher
preflight path used before agentic stages. Status output is credential-free:
it reports authenticated, signed-out, or unknown with the selected executable,
version when available, runner, and profile directory. Login delegates to the
native Copilot CLI login flow. Logout reports unsupported for current direct
Copilot CLI installations instead of clearing the wrong profile.
~~~

## `goobers harness auth copilot login`

delegate to the native Copilot login flow

~~~text
Usage: goobers harness auth copilot status [path]
       goobers harness auth copilot login [path]
       goobers harness auth copilot logout [path]

Inspect or delegate Copilot harness authentication using the same configured
command, environment policy, model-credential precedence, and launcher
preflight path used before agentic stages. Status output is credential-free:
it reports authenticated, signed-out, or unknown with the selected executable,
version when available, runner, and profile directory. Login delegates to the
native Copilot CLI login flow. Logout reports unsupported for current direct
Copilot CLI installations instead of clearing the wrong profile.
~~~

**Examples**

~~~console
$ goobers harness auth copilot login
~~~

## `goobers harness auth copilot logout`

report whether native Copilot logout is supported

~~~text
Usage: goobers harness auth copilot status [path]
       goobers harness auth copilot login [path]
       goobers harness auth copilot logout [path]

Inspect or delegate Copilot harness authentication using the same configured
command, environment policy, model-credential precedence, and launcher
preflight path used before agentic stages. Status output is credential-free:
it reports authenticated, signed-out, or unknown with the selected executable,
version when available, runner, and profile directory. Login delegates to the
native Copilot CLI login flow. Logout reports unsupported for current direct
Copilot CLI installations instead of clearing the wrong profile.
~~~

**Examples**

~~~console
$ goobers harness auth copilot logout
~~~

## `goobers harness auth copilot status`

report Copilot harness authentication without exposing credentials

~~~text
Usage: goobers harness auth copilot status [path]
       goobers harness auth copilot login [path]
       goobers harness auth copilot logout [path]

Inspect or delegate Copilot harness authentication using the same configured
command, environment policy, model-credential precedence, and launcher
preflight path used before agentic stages. Status output is credential-free:
it reports authenticated, signed-out, or unknown with the selected executable,
version when available, runner, and profile directory. Login delegates to the
native Copilot CLI login flow. Logout reports unsupported for current direct
Copilot CLI installations instead of clearing the wrong profile.
~~~

**Examples**

~~~console
$ goobers harness auth copilot status
~~~

## `goobers help`

show command or concept help

~~~text
Usage: goobers help [all|stages|COMMAND|CONCEPT]

List core commands with no topic, show the complete or workflow-stage command
list with all or stages, show a command's full help, or explain one of these concepts:
instance, gaggle, goober, workflow, stage, gate, harness, capability.
~~~

## `goobers init`

scaffold an instance root

~~~text
Usage: goobers init [--allow-ephemeral] [--guided [--instance-path <dir>] [--port=<port|auto>] [--no-open] [--dev-assets=<dir>] [--workdir <dir>] | --demo [--insecure] | --template=quickstart [--harness <name>] [--source-tree <path> [--json]] | --template=standard [--repo <repository>] [--branch <name>] [--issue-scope=all|assigned] [--assigned-to <identity>] [--pr-ci | --ci-command <JSON-argv> --required-capabilities <list>] [--workflows <list>] [--provider=github|ado] [--repo-auth-kind <kind>] [--repo-token-env <name>] [--work-tracking-token-env <name>] [--pr-token-env <name>] [--push-token-env <name>] [--github-cli-user <name>] [--model-token-env <name>] [--harness <name>]] [path]

Scaffold an instance root at path (default "."): instance.yaml, config/
(seeded with a starter example), gaggles/, scheduler/, and a telemetry.db
placeholder. The daemon creates per-gaggle runs/ and workcopies/ under
gaggles/<gaggle>/ at runtime. Re-running is safe — existing pieces are left
untouched. Durable root identity is stored in .instance-id;
.instance-id.lock serializes identity creation.
--guided opens the browser-based setup for a real repository and instance;
use --instance-path to select its instance root.
It prepares and validates configuration but does not run a workflow. When the
GitHub Copilot app is detected, setup also offers to install the release-matched
user-scoped Portal canvas extension.
For GitHub PAT setup, use https://github.com/settings/personal-access-tokens/new,
select the repository's Resource owner, choose Only select repositories, and
grant the permissions documented in docs/guides/github-token-scopes.md.
--template=standard non-interactively seeds backlog-curation and implementation
with their three canonical personas by default. Use --workflows to select
implementation, backlog-curation, merge-review, and/or work-nomination. On
GitHub, merge-review's pull-request, review, merge and branch-delete
capabilities use the --pr-token-env token.
--repo accepts a GitHub owner/name or Azure DevOps identity; --branch
defaults to main.
Implementation requires either --pr-ci or an explicit --ci-command JSON argv
array plus comma-separated --required-capabilities (e.g. node@24).
Use --issue-scope=assigned with --assigned-to to limit implementation work.
Use --provider=ado for Azure DevOps placeholders; the default provider is
github. On Azure DevOps the default modules also include merge-review,
work-nomination is refused (file-issues is GitHub-only), and
--repo-auth-kind defaults to azure-cli (also workload-identity,
managed-identity, or pat, which reads GOOBERS_ADO_TOKEN). --repo-token-env
without --repo-auth-kind selects pat; with another kind it is refused. See
docs/guides/ado-authentication.md and docs/guides/ado-limitations.md.
It creates placeholders: configure repository identity and credential refs
before running. It does not start workflows and refuses configured targets.
--template=quickstart seeds the versioned onboarding workflow; it is
intentionally not production-safe. With --source-tree <path>, it instead
seeds the checked-in source layout (instance.yaml.example, manifest.yaml,
and gaggles/) without runtime state. The source-tree action is non-interactive,
preserves every existing file, and reports each created or skipped path;
--json emits its versioned machine-readable result envelope. With
--harness <name> (copilot or claude-code), every seeded goober uses that
harness, so the generated instance needs no goober.yaml edits to switch;
omitting it keeps the template's default harness. --demo seeds a hermetic mock-provider full-loop tour
requiring no repo, provider credentials, model tokens, or network writes. The
demo is supported on Linux and macOS, where network isolation is enforced; it is
fail-closed on Windows (no enforced network:none equivalent exists there), and
also fail-closed on a Linux host that restricts unprivileged user namespaces
(#4267), unless --insecure is also given, which scaffolds the demo anyway and
reports the isolation limitation — an explicit, narrowly-scoped opt-in that does
not alter the general sandbox policy (#651). Use `goobers preflight` to check
isolation capability, or (on Windows) launch the fully isolated WSL 2 route
instead. --insecure requires --demo.
--allow-ephemeral permits initialization inside a linked or hosted workspace
only when that location is intentionally persistent; it is refused by default
to protect GitHub/App sessions whose worktrees may be deleted.
~~~

**Examples**

~~~console
$ goobers init
$ goobers init --template=quickstart ./tutorial
$ goobers init --template=quickstart --source-tree ./tutorial-config --json
$ goobers init --demo ./demo
~~~

## `goobers ios-simulator-test`

run XCUITest on an iOS simulator and parse its xcresult (a workflow stage)

~~~text
Usage: goobers ios-simulator-test (--project <path> | --workspace <path>) --scheme <name> [flags]

Run an XCUITest scheme on an available iPhone simulator, parse the xcresult
summary, and write flat workflow outputs to GOOBERS_INPUT_RESULTFILE. A workflow
using this command must declare runner requirements os=darwin and xcode so
scheduling rejects incompatible hosts before invocation. The result records the
selected Xcode, simulator device, and runtime versions; failure output includes
the parsed xcresult test diagnostics.

Flags:
  --project <path>         Xcode project path (mutually exclusive with --workspace)
  --workspace <path>       Xcode workspace path (mutually exclusive with --project)
  --scheme <name>          shared test scheme to run
  --device <name>          exact simulator device name (default: first available iPhone)
  --runtime <version>      iOS runtime version, name, or identifier (default: latest available)
  --only-testing <target>  optional xcodebuild only-testing selector
  --result-bundle <path>   relative xcresult bundle path (default: ios-simulator.xcresult)
~~~

**Examples**

~~~console
$ goobers ios-simulator-test --project App.xcodeproj --scheme AppUITests
~~~

## `goobers issue-close-out`

comment + close out the claimed issue (a workflow stage)

~~~text
Usage: goobers issue-close-out [path]

Comment on the issue this run claimed, linking its PR, and mark it done;
status=in-review leaves it open for merge-review. status=needs-human parks
it by replacing goobers:ready with goobers:needs-human (a decision only a
human can make); status=needs-remediation parks it with goobers:needs-
remediation instead (a mechanical failure needing a fix, not a decision —
#2028). Release the claim ledger lease early rather than waiting for it to
expire. Exit codes: 0 = done, 1 = business error, 2 = usage/IO error.
~~~

**Examples**

~~~console
$ goobers issue-close-out
~~~

## `goobers journal`

the one sanctioned edit to the append-only journal

~~~text
Usage: goobers journal <redact> [flags]

redact: remove a leaked secret from a run's stored blob and append a
        redaction event — the one sanctioned edit to the append-only
        journal (ARCHITECTURE.md §4, SEC-041).
~~~

## `goobers journal redact`

remove a leaked secret from a stored blob (SEC-041)

~~~text
Usage: goobers journal redact --run <id> --path <blob> --reason <text> [--secret-file <f>] [instance-path]

Registers the leaked secret with the run's scrubber, rewrites the target blob
with the secret redacted, removes the leaked bytes from rest, and appends a
redaction event recording old→new digests (ARCHITECTURE.md §4, SEC-041).

The secret's exact bytes are read from stdin (or --secret-file) — never a flag —
so the value is not exposed in the process table or shell history. It must match
the leaked bytes exactly (no trailing newline unless the secret has one):

  printf %s "$LEAKED_TOKEN" | goobers journal redact --run <id> \
      --path inputs/creds.env --reason 'token pasted into the issue body'

Exit codes: 0 = redacted, 1 = nothing redacted / business error, 2 = usage/IO error.
~~~

**Examples**

~~~console
$ printf %s "$LEAKED" | goobers journal redact --run <id> --path inputs/creds.env --reason 'leak'
~~~

## `goobers labs`

Labs: experimental, advisory reports

~~~text
Usage: goobers labs fluid-ui report [flags] [path]

Labs (experimental) reports. Results are advisory and never change
configuration, gates, global defaults, or any user's customization.

Commands:
  fluid-ui report  rank Fluid UI customization shapes as promotion candidates
~~~

**Examples**

~~~console
$ goobers labs fluid-ui report
~~~

## `goobers labs fluid-ui`

Labs: Fluid UI customization reports

~~~text
Usage: goobers labs fluid-ui report [flags] [path]

Labs (experimental) reports. Results are advisory and never change
configuration, gates, global defaults, or any user's customization.

Commands:
  fluid-ui report  rank Fluid UI customization shapes as promotion candidates
~~~

## `goobers labs fluid-ui report`

Labs: rank Fluid UI customization shapes as advisory promotion candidates

~~~text
Usage: goobers labs fluid-ui report [--json] [path]

Labs (experimental): rank the Fluid UI customization shapes users apply as
candidates for the standard Portal (#8419). Shapes are ranked by distinct
users who kept them applied for at least 7 days, then by a lower reversion
rate, then by distinct users. One user's repeated revisions count once.
Unmet needs list request categories the customization schema cannot express.

The report reads the learning log under <path>/labs/fluid-ui (default path
"."). It holds only counts, shapes, and category labels: never prompt text,
identities, panel IDs, saved-view names, or routes.

Candidates are advisory product proposals. They never change global defaults
or any user's customization.
~~~

**Examples**

~~~console
$ goobers labs fluid-ui report
$ goobers labs fluid-ui report --json ./instance
~~~

## `goobers lint`

lint config via the single authoritative validation engine (alias for validate)

~~~text
Usage: goobers lint [--json] [--github-annotations] [--check-harness] [--check-repos] [--check-dispatch-namespaces] [--source-tree [--instance <path>]] [--target local|cloud [--format text|json]] [--strict] [path]

Lint an instance's instance.yaml and config/ directory (default path
".") against the single authoritative validation engine. This is an
alias for `goobers validate`: identical flags, identical checks, and
identical exit codes, so CI and local development share one validation
path instead of drifting between ad-hoc checks. --source-tree lints a
checked-in config source tree, optionally solving against a real instance
document supplied with --instance. Without it, placement and capability
solving uses instance.yaml.example and is explicitly advisory. --json
emits the same versioned findings envelope as
`goobers validate --json`. --github-annotations writes each finding to
stderr as a GitHub Actions file annotation (#687), for use as a
config-repo PR check. --strict promotes config warnings to validation errors except DVL020, REF012, RNR006, WS001, CFG011, CFG012, CAP006, WF027, WF029, RUNTIME001, RUNTIME002, SAF001, SAF002, SAF003, SAF004, SAF005, SAF006, SAF007. Those strict-neutral compatibility/advisory findings are still printed and emitted by --json, but never change the exit code; automation may rely on this stable code set. --check-harness additionally preflights every agent
harness referenced by a goober (GBO-011). --check-repos resolves each
target repository's token and verifies authenticated git access. Exit
codes: 0 = clean, 1 = findings, 2 = usage/IO error.
~~~

**Examples**

~~~console
$ goobers lint
$ goobers lint --json
$ goobers lint --check-harness --check-repos
$ goobers lint --source-tree --instance /etc/goobers/instance.yaml ./config-repo
~~~

## `goobers mcp-io`

run the generic publish/read/list MCP server the harness spawns for a goober (a workflow stage)

~~~text
Usage: goobers mcp-io --config <path>

Run the goobers-io MCP server over stdio: publish_output, list_inputs,
read_input, and grep_input — the generic replacement for writing an
agentic stage's declared output with a file-editing tool (#2406). Not
meant to be run interactively — the harness spawns this automatically
via --additional-mcp-config for any eligible stage (one with a declared
artifactFile and/or upstream context); nothing in a goober's own YAML
needs to name it. --config points at the workspace-relative runtime
config (workspace, declared artifactFile, available inputs) the
harness writes before invocation — deliberately not $COPILOT_HOME-
relative, so this works whether or not the invocation has Copilot's
stored-login auth or any other MCP server configured.
Exit codes: 0 = the stdio session ended cleanly (stdin closed),
1 = missing or invalid configuration, 2 = usage error.
~~~

**Examples**

~~~console
$ goobers mcp-io --config .goobers/mcp-io/goobers-io-config.json
~~~

## `goobers merge-pr`

conjunctive auto-merge via direct-merge or merge-queue (a workflow stage)

~~~text
Usage: goobers merge-pr [path]

Merge a pull request, but only when every independent conjunct holds:
verdict=pass, CI green, not a draft, the SHA-pin still matches the PR's
live head/base, and — for a sibling-overlap PR — completed single-lander
election evidence (elected:true, #1071) — never a bare self-approval.
When the live head carries the goobers/merge-review verdict status
(GitHub, Gitea), it must be a pass recorded for the pinned base: a
failure, a pending, or a pass for another base refuses the merge.
Declared inputs: pullNumber, verdict, headSha, baseSha (the SHA-pin,
all required; in the shipped merge-review workflow, headSha/baseSha
come from gather-sibling-context's selectedHeadSha/selectedBaseSha,
passed through elect-lander — a fresh re-fetch, not whatever
pr-select saw several stages earlier), verdictAuthor (required for
the default commit message; supplied by
apply-verdict), advisoryMode (default false — report only, no merge
attempted), mergeMethod (merge/squash/rebase; default squash),
commitMessage (default: PR title + review rationale + referenced
issues), preMergeCheck (optional; one command per line, run without a
shell on the PR head merged onto the CURRENT base branch tip — a
failure refuses the merge as pre-merge-check-failed),
blockUnansweredFeedback (default true: refuse as unanswered-human-feedback
while the newest open human review feedback — a PR comment, a submitted
review body, or a comment in an unresolved review thread, on Azure
DevOps any active thread — is unacknowledged by every Goobers response;
approving reviews and Bot-typed authors never wait on an answer. The
feedback is read again after a preMergeCheck, right before landing.
record-merge-refusal routes the PR to remediation, and parks it
goobers:needs-human when the same comment is refused again. Gitea reports
no thread resolution and keeps a dismissed review's state, so there every
review comment counts until answered. Feedback that
cannot be read refuses as human-feedback-unverifiable. Comments are
classified as pr-comment-watch classifies them, under the same
identityMode and excludeAuthors inputs. Set false to merge over
comments), resultFile (default merge-result.json). It also refuses
while a finding an earlier review raised on the live head stands
unanswered: a later pass clears none without a resolved or rejected
disposition (#5890). Successful merges
also report headBranch and branchCleanup (deleted, skipped-stacked,
skipped-moved on Azure DevOps, or failed). Exit codes: 0 = evaluated
(merged or not — see the result file's "merged" field), 1 = business
error (missing capability/config, malformed inputs, provider failure),
2 = usage/IO error.
~~~

**Examples**

~~~console
$ goobers merge-pr
~~~

## `goobers merge-queue-poll`

watch an enqueued PR until merged, evicted, timed out, or opted out (a workflow stage)

~~~text
Usage: goobers merge-queue-poll [path]

Watch a pull request already enqueued to its repo's merge queue (issue
#758's Land, in merge-queue-enqueue policy) until the queue merges or
evicts it, or this stage's own poll times out. Declared inputs:
pullNumber (required), pollIntervalSeconds/pollMaxIntervalSeconds/
pollTimeoutSeconds (time.ParseDuration strings, default to
internal/executor's ci-poll defaults), resultFile (default
queue-result.json). An eviction or timeout applies
goobers:needs-remediation plus an explanatory comment before reporting
its queueOutcome — a failure to apply that trail is a stage failure,
not a swallowed warning. A live goobers:no-merge-review or run-aborted
opt-out, or a route to remediation that removed goobers:merge-ready,
withdraws the pull request (GitHub: dequeue; Azure DevOps: cancel the
armed auto-complete) and reports skipped without remediation. Each poll
of a still-queued pull request also runs merge-pr's unanswered-human-
feedback check (#6134; blockUnansweredFeedback, identityMode,
verdictAuthor (merge-pr's, bound via inputsFrom) and
excludeAuthors as on merge-pr, default on): open human review feedback
that no Goobers response has acknowledged withdraws the pull request,
removes goobers:merge-ready and routes it to remediation with the
unanswered-human-feedback reason. A feedback read that fails keeps it
queued and is retried on the next poll. Exit codes:
0 = evaluated (merged, evicted, skipped, or still-pending-timeout —
see the result file's queueOutcome field),
1 = business error (missing capability/config,
provider failure), 2 = usage/IO error.
~~~

**Examples**

~~~console
$ goobers merge-queue-poll
~~~

## `goobers netpol-render`

render per-runner-class NetworkPolicy reference manifests from the runners: inventory

~~~text
Usage: goobers netpol-render [--out <dir>] [--check] [--baseline <path>]
                             [--write-baseline] [--timeout <duration>]
                             [--print-blob-endpoint] [instance-root]

Render the per-runner-class NetworkPolicy reference manifests from the
runners: inventory — the decision-016 single source of the network reference
manifests (issue #3568, docs/design/goobernetes-restrictions.md §6/§7).

One manifest set is emitted per DISTINCT restriction set (runner class). Every
policy selects on goobers.dev/runner-class derived by the SAME shared function
the dispatcher stamps stage pods with, so selector and stamp agree by
construction. Each policy also carries the goobers.dev/runner-class-restrictions
ANNOTATION — the human-readable restriction set behind the (possibly opaque)
class value, so `kubectl get netpol -o yaml` answers "which class is this".

Per class: a network:none class gets only the blob-endpoint data path;
every other class additionally gets the instance-configured egress.allowlist
CIDR groups (instance.yaml egress: — operator-supplied; the render REFUSES
CHANGE-ME documentation placeholders rather than emitting a stub). Every class,
restricted included, carries the blob-endpoint egress row: it is the class's
own artifact data path, and each cross-namespace grant is composed as
namespaceSelector AND podSelector in a single peer element.

--keep-dns-for-network-none temporarily retains DNS for migration. Deprecated at
introduction; removed in the next minor. Upgrade the dispatcher to stamp Service
host aliases before applying policies without DNS.

--out writes one file per class plus a kustomization.yaml; without it the
manifests stream to stdout.

--check validates instead of writing:
  - provenance drift: every egress.allowlist group with a source URL is
    re-fetched and EVERY sourceSHA256 marker compared (a stale CIDR set
    otherwise fails mid-run as a connect timeout indistinguishable from a
    correct denial);
  - coverage ratchet: per-class model-endpoint coverage, measured in
    ADDRESSES (never CIDR-block counts), compared against the committed
    baseline — failing on a rise or an unfrozen class;
  - output freshness: with --out, the on-disk manifests must match a fresh
    render.

--write-baseline freezes the current per-class coverage into the baseline
file (--baseline; defaults to <out>/coverage-baseline.json).

--print-blob-endpoint prints the blob endpoint (namespace, pod labels,
container port) as JSON and exits, touching no cluster and needing no instance
root. The goobers-system ingress half of the blob grant (#3585) lives in a
separate repo and renders its ingress peer FROM this value rather than
restating it, so the endpoint is derived once and cannot drift.

The rendered manifests are REFERENCE manifests the cluster operator applies;
this command never touches a cluster, and rendering says nothing about
enforcement — `goobers doctor --k8s` owns enforcement honesty (D12).

An instance with no pod-hosted runners (no runners: block, or self-only)
renders nothing and exits 0.

Exit codes: 0 = OK, 1 = refusal or check failure, 2 = usage/IO error.
~~~

**Examples**

~~~console
$ goobers netpol-render --out ./deploy/netpol
$ goobers netpol-render --out ./deploy/netpol --write-baseline
$ goobers netpol-render --out ./deploy/netpol --check
~~~

## `goobers onboarding`

run non-interactive onboarding actions

~~~text
Usage: goobers onboarding <command> [flags]

Run non-interactive, machine-readable onboarding actions. Actions never
prompt, write secrets, create a remote, or touch a repository that was not
explicitly named.

Commands:
  stub-agent-instructions  install agent assets into a config source
  stub-sample              materialize the getting-started sample tree

Run `goobers onboarding <command> -h` for action flags.
~~~

**Examples**

~~~console
$ goobers onboarding stub-sample --destination ./getting-started-task-api --json
$ goobers onboarding stub-agent-instructions --source-tree ./config-repo --harness copilot --json
~~~

## `goobers onboarding stub-agent-instructions`

install agent-instruction assets into a config source

~~~text
Usage: goobers onboarding stub-agent-instructions --source-tree <path> [--harness <name>] [--json]

Install the release-matched Goobers agent toolkit and the selected harness
instruction reference into a checked-in config source repository. This action
delegates to `agent-kit install`: product-owned toolkit files are installed
beneath `.goobers/agent-toolkit/`, existing user instructions are preserved,
and collisions or drift fail without overwriting files.

Flags:
  --source-tree <path>  required config source repository root
  --harness <name>      required: copilot, claude, or generic
  --json                emit the versioned config-source action envelope

Exit codes: 0 = installed or already current, 1 = unsafe target, collision,
drift, or write error, 2 = usage error.
~~~

**Examples**

~~~console
$ goobers onboarding stub-agent-instructions --source-tree ./config-repo --harness copilot --json
~~~

## `goobers onboarding stub-sample`

materialize the getting-started sample tree

~~~text
Usage: goobers onboarding stub-sample --destination <path> [--work-tracking <owner/repo>] [--token-env <NAME>] [--force] [--json]

Materialize the bundled getting-started sample into a destination tree. The
action writes only beneath the requested path, refuses conflicting user-owned
files unless `--force` is set, and optionally seeds starter work items when
both a repository target and a token are supplied.

Flags:
  --destination <path>     required sample destination
  --work-tracking <owner/repo>  optional GitHub repo to seed with starter issues
  --token-env <NAME>       issue token environment variable (default: GOOBERS_GITHUB_ISSUES_TOKEN)
  --force                  replace conflicting regular files
  --json                   emit the versioned action envelope

Exit codes: 0 = created or refreshed the sample, 1 = write or seeding error, 2 = usage error.
~~~

**Examples**

~~~console
$ goobers onboarding stub-sample --destination ./getting-started-task-api --json
~~~

## `goobers open-pr`

open or update the run's PR (a workflow stage)

~~~text
Usage: goobers open-pr [--config-repo] [path]

Open the run's PR — or, on a repass through this stage, find and update
the PR it already opened (idempotent: the run's branch name is stable
across repasses, providers.BranchName). Writes prNumber/pull-request-url
to the declared result file for a downstream stage's Task.InputsFrom.

Config-repo target (TUT-A8): flag --config-repo opens the PR in the
instance CONFIG repository (the workflowSource repository) with the
stage's declared configrepo:write credential instead of the gaggle's
repository with provider:pr:write. base defaults to workflowSource's ref,
and the write-boundary / Tutor-classification diffs are computed in the
config-repo checkout (configRepoDir input, default "config-repo", as
created by `goobers config-checkout`), so actionRoots/docsRoots/configRoot
paths are relative to the config repo root (e.g. gaggles/<gaggle>).
configRepo/configRepoBase name the repository where no instance config is
readable (a stage pod).

Inputs (Task.Inputs / inputsFrom): title, body, head (default the run's
stable branch), base (default GOOBERS_BASE_BRANCH, else "main"), itemID,
itemTitle, reviewers, resultFile, timeout. PR metadata is configured through these
workflow inputs — there are no --title/--body flags — and a stage may
bind them from an upstream stage's declared output with inputsFrom
rather than a static value:

    - name: open-pr
      run:
        command: ["goobers", "open-pr"]
      inputs:
        resultFile: "pr-result.json"
      inputsFrom:
        # bare key = the immediately preceding stage's output;
        # "plan.prTitle" would name an earlier stage explicitly.
        title: prTitle

Title precedence: an explicitly set non-empty title wins; otherwise the
claimed item's title, recovered from the run journal (or the journal
plane in a stage pod, so it survives a resume, repass, or pod placement);
otherwise the generic "Automated implementation" with a warning naming
why no item title was available. An empty value is not an override — every
empty input falls back.

itemID explicitly identifies a selected backlog item when the workflow
read it without claiming. If a claimed item also exists, the IDs must
match. On ADO, native work-item linking separately uses the
ado:work-items:write capability, which the ADO repository credential backs
when the stage declares it. Without it the pull request still opens, with
a text reference and a note that the item is not linked natively; a
delivered credential that ADO rejects fails the stage. GitHub never
resolves that capability.

Body precedence: an explicitly set non-empty body is used as given and
bypasses structured rendering; otherwise a structured body is rendered
from the run journal's recorded review and local-CI evidence; otherwise a
generic one-line body. A claimed item still augments an unstructured body
— explicit or generic — with a "Fixes #<id>" back-reference, so explicit
body text does not cost the issue linkage. The structured body carries
its own linkage and is never appended to. When the backlog lives on
another provider than the pull request (a GitHub backlog for Azure
DevOps code), both name the item by its full URL instead of "#<id>",
which that provider would read as one of its own items.

A workflow that claims no item, or whose journal holds no recognized
review/local-CI evidence, therefore gets generic metadata unless it sets
these inputs. That is the fallback working, not a missing feature.
reviewers (optional) is a comma- or newline-separated list of reviewer
logins (GitHub/Gitea) or identities (ADO) requested on the PR after it is
opened. A failed request never fails the stage: the PR stays opened, a
warning is printed, and the result file records reviewersRequested (the
list sent, on success) or reviewersRequestError (the failure). Leading
'@' is stripped and duplicates dropped. Gaggle credentials need the
provider's pull-request write scope (GitHub's requested_reviewers API
rejects the PR author as a reviewer — that surfaces as the warning).

Exit codes: 0 = opened/updated, 1 = business error, 2 = usage/IO error.
~~~

**Examples**

~~~console
$ goobers open-pr
~~~

## `goobers override`

override a nondeterministic gate with a rationale

~~~text
Usage: goobers override --rationale=<text> [--decision=pass] [--actor=<identity>] [--api=<url>] <run-id> <gate> [path]

Override a nondeterministic gate on an escalated or failed run and continue
from the selected configured branch. The rationale and authenticated actor
are recorded in the run journal.
GOOBERS_API_TOKEN supplies a bearer token when API auth is enabled, and
--api (or $GOOBERS_DAEMON_API) reaches a daemon that does not share this
filesystem, such as one running in another pod.

Exit codes: 0 = action accepted, 1 = action refused, 2 = usage/transport error.
~~~

**Examples**

~~~console
$ goobers override --rationale="accepted risk" <run-id> <gate>
~~~

## `goobers portal-extension`

install, inspect, or update the user-scoped Goobers Portal canvas extension bundled with this binary

~~~text
Usage: goobers portal-extension <subcommand> [flags]

Install, inspect, or update the user-scoped Goobers Portal canvas extension.
The extension is bundled with this binary, so its installed release identity
always matches the Goobers version supplying it.

Subcommands:
  install  install the bundled extension for the current user
  status   report installed version, drift, and updates
  update   replace a managed installation with this binary's version
~~~

**Examples**

~~~console
$ goobers portal-extension install
$ goobers portal-extension status
$ goobers portal-extension update
~~~

## `goobers portal-extension install`

install the bundled Goobers Portal extension for the current user

~~~text
Usage: goobers portal-extension install [--copilot-home <path>]

Install the Portal canvas extension beneath the current user's Copilot home.
Existing unmanaged, outdated, or locally modified directories are not replaced.
~~~

**Examples**

~~~console
$ goobers portal-extension install
~~~

## `goobers portal-extension status`

report installed Goobers Portal extension version and drift

~~~text
Usage: goobers portal-extension status [--copilot-home <path>]

Compare the installed Portal extension with the version bundled in this binary.
Exit codes: 0 = current, 1 = not installed, outdated, modified, or unmanaged.
~~~

**Examples**

~~~console
$ goobers portal-extension status
~~~

## `goobers portal-extension update`

update the managed Goobers Portal extension to this binary's bundled version

~~~text
Usage: goobers portal-extension update [--replace-modified] [--copilot-home <path>]

Update a managed Portal extension through a staged, crash-recoverable replacement
binary. Local changes require --replace-modified. Persisted Portal sources and
preferences live outside the code directory and are preserved.
~~~

**Examples**

~~~console
$ goobers portal-extension update
$ goobers portal-extension update --replace-modified
~~~

## `goobers post-merge`

post-merge fan-out + close the referenced issue (a workflow stage)

~~~text
Usage: goobers post-merge [path]

Run the two actions that follow a successful merge: triage every
other open PR targeting the same base branch and label ONLY the
conflicted or file-overlapping ones goobers:needs-remediation, recording
the merged PR and overlapping paths on each affected PR (issue
#715 — a clean disjoint sibling is left untouched), and mark each
issue the merged PR's body references (Fixes/Closes/Resolves #N)
done. When the backlog lives on another provider than the PR (a
GitHub backlog for Azure DevOps code), only references by the
issue's full URL count. Declared input: pullNumber (required — the
just-merged PR). With github:pr:review declared, withdraw native passes
whose reviewed files were invalidated by the base movement.
Exit codes: 0 = done (even if the PR body references no issue, or
there are no other open PRs — both are normal outcomes, not
errors), 1 = business error, 2 = usage/IO error.
~~~

**Examples**

~~~console
$ goobers post-merge
~~~

## `goobers pr`

operator actions on pull requests

~~~text
Usage: goobers pr <retry> [flags]

retry: route an escalated or parked pull request to merge-review,
       remediation, or human hold with an audited operator reason.
~~~

## `goobers pr retry`

route an escalated or parked PR to merge-review, remediation, or human hold (audited)

~~~text
Usage: goobers pr retry --pr <number> --route merge-review|remediation|hold --reason <text>
                        [--gaggle <name>] [--actor <identity>] [--dry-run] [--json] [path]

Move a parked or escalated pull request to an explicit lifecycle route
without hand-editing provider labels or durable remediation state:
  merge-review  clear escalation and remediation labels and reset the
                durable retry state so merge-review can elect a lander
  remediation   clear escalation labels, reset the durable retry state
                and apply goobers:needs-remediation
  hold          park the PR for a human (goobers:merge-escalated and
                goobers:needs-human); remediation labels are cleared

--dry-run reports the PR's current labels, claim lease, remediation
checkpoint and escalation generation, head/base SHA, and the proposed
transition without mutating anything. Otherwise the transition is applied,
an audit comment naming the operator and reason is recorded on the PR, and
the provider state is re-read to verify the result. Re-running a completed
retry changes nothing. The command refuses a closed, merged, or healthy
PR, a PR whose claim lease is still live, and a merge-review route for a PR
with failing CI or both goobers:needs-remediation and
goobers:blocked-on-sibling.
--reason is required; --actor defaults to the invoking user. The provider
credential is read like any stage's (github:pr:write).
The resulting eligibility is printed and is immediately visible in
goobers status, which reads the same provider labels.
Exit codes: 0 = applied, already applied, or dry-run reported; 1 = refused or
provider error; 2 = usage/IO error.
~~~

**Examples**

~~~console
$ goobers pr retry --pr 533 --route remediation --reason 'review contract corrected' --dry-run
~~~

## `goobers pr-claim`

check PR liveness or release its remediation claim (a workflow stage)

~~~text
Usage: goobers pr-claim [--release] [--verify-feedback] [--classify-feedback-repass] [path]

At a pr-remediation stage boundary, verify that this run's claimed pull
request is still open and still at the exact source revision this run
selected (or itself published). If it has merged or closed, release the
claim and return a terminal no-work result; if it moved to a different
head, release the claim and return a distinct stale-selection no-work
result, so the runner stops the workflow either way. A missing or
malformed head fails closed.
With --verify-feedback, also re-read the PR's review threads and comments
and compare them with the feedback snapshot this run's brief pinned; a
difference keeps the claim and reports a typed staleInput reason
(new_feedback, changed_feedback, missing_feedback, changed_thread_state,
incomplete_collection, stale_head) for the workflow to route on; beside a
stale verdict it records the workspace head as localHead.
With --classify-feedback-repass, report feedbackNoop=true when this run
re-gathered stale feedback and the agent's repass left the branch at the
head the stale check recorded (already reviewed, CI-validated or
published): the feedback is acknowledged with no change needed. No
provider call is made.
With --release, explicitly release the run's PR claim without querying the
provider. Releasing an already-released claim is an idempotent success.

Exit codes: 0 = PR current, terminal/stale no-work, or released;
1 = business error; 2 = usage/IO error.
~~~

**Examples**

~~~console
$ goobers pr-claim
$ goobers pr-claim --release
~~~

## `goobers pr-comment-watch`

label open goober PRs carrying unaddressed human comments (a workflow stage)

~~~text
Usage: goobers pr-comment-watch [path]

Scan open goober-authored PRs (head under the gaggle branch namespace)
and label any whose newest human comment is newer than Goobers' own
newest comment with goobers:needs-remediation, so pr-remediation updates
that PR in place. A PR parked for a human (needs-human / merge-escalated)
is un-parked when a fresh human comment lands: the park label is cleared
and needs-remediation added, since the human the PR was parked for has
now weighed in. With blockUnansweredFeedback "true" (declare policy
action disarm-landing) a PR that is landing (goobers:merge-ready) is
scanned too, by its open feedback: fresh human feedback first disarms
its armed landing — on Azure DevOps it cancels the auto-complete; on
GitHub queue-watch withdraws the queued PR once it is routed — then
removes merge-ready and routes it. Default false: landing PRs are
skipped, as before; set it false to merge over comments.
Works on GitHub, Gitea and Azure DevOps. On Azure DevOps
general comments and review-thread replies both count; deleted comments
and system threads (votes, pushes, policy status) never do.

A comment is Goobers' own when it carries a Goobers marker (the
attribution footer or a review-thread response marker) on a line of its
own. With identityMode=dedicated, an unmarked comment by the credential's
own identity (its login; its identity id on Azure DevOps) is Goobers' own
too. With identityMode=shared, for Goobers running as a person's own
identity, such a comment is that person's and counts as human.
rebase-pr and update-behind-pr classify comments by this same rule
before they clear needs-remediation; give them the same identityMode and
excludeAuthors.

With DSL 2.1, 3.0 or 3.1, shared mode permits three routing attempts
per PR head, recorded on the PR; declare label-issue and comment-on-issue.
Further attempts park it with needs-human and merge-escalated and a
visible note; feedback remains unaddressed. A new head resets the budget.
An explicit DSL 2.0 workflow keeps label-only routing without this budget
or its comment writes. Dedicated mode does not use the shared-mode cap.
Standalone calls without a DSL pin or stage context use the guarded default.
Stages must carry their pinned DSL version; a missing or unknown version
is refused before provider writes.

Remediation responses carry a feedback-ack frontier: the newest
timestamp in the feedback snapshot the run assessed, to the second. Such
a response acknowledges only human comments within that second or
earlier, so feedback that lands after the snapshot stays fresh until a
run assesses it; comments sharing the frontier's second count as
assessed, and edits never re-route. Azure DevOps verdict thread comments
carry an empty frontier and acknowledge nothing. A Goobers comment
without a frontier keeps the legacy rule (it acknowledges every earlier
human comment); PRs whose newest human comment only such a comment
acknowledges are listed as unboundAcknowledged in the result.

Inputs: maxPullRequests (default 20), headPrefixes (default the branch
namespace), base (default the gaggle base branch), excludeLabels (labels
that hard-exclude a PR from the scan), unparkLabels (park labels a fresh
human comment clears while routing, default needs-human,merge-escalated),
excludeAuthors (extra automation identities to ignore: logins, or
identity ids on Azure DevOps), identityMode (dedicated or shared; default
shared on Azure DevOps, dedicated elsewhere), resultFile (default
comment-watch-result.json).
Credentials: github:issues:write on GitHub and Gitea; github:pr:write on
Azure DevOps, where the routing labels are pull-request labels.
Exit codes: 0 = scanned (labeled zero or more), 1 = business error,
2 = usage/IO error.
~~~

**Examples**

~~~console
$ goobers pr-comment-watch
~~~

## `goobers pr-select`

select one managed or advisory open PR for merge-review (a workflow stage)

~~~text
Usage: goobers pr-select [path]

Select at most one open, non-draft PR for merge-review to evaluate this
cycle (a workflow stage). CI must be passing unless allowPendingChecks is
true; known failing and unknown states are never eligible. authorScope
defaults to goobers;
set it to any to admit PRs outside headPrefixes as advisory-only. PRs
may be filtered by exact author, assignee, and requestedReviewer inputs.
PRs labeled goobers:no-merge-review are always excluded. A run-aborted
PR is excluded unless audited recovery proves a later remediation completed
or a valid merge-review pass matches its current head and base.
Before selection,
park narrower PRs behind open PRs that clearly dominate a shared-file
rewrite or deletion. Writes the
selected PR's number/head/base/headSha/baseSha/url/advisoryMode to the declared
result file. Exit codes: 0 = selected (or no-work), 1 = business error,
2 = usage/IO error.
~~~

**Examples**

~~~console
$ goobers pr-select
~~~

## `goobers preflight`

check WSL full-isolation readiness and optionally hand off a command

~~~text
Usage: goobers preflight [--instance <path> --workflow <name> [--execution-identity actual] [--check-readiness] [--json]]
       goobers preflight [--distro <name>] [--launch-wsl -- <goobers-command> [args...]]

With --instance and --workflow, emit the versioned runtime preflight report for
one workflow without provider mutation, package installation, repository writes,
or model execution. Source metadata is inspected without resolving secrets.
With --check-readiness, also run bounded read-only harness version/authentication
probes in the reporting process. Source presence is not authentication; local
observations do not prove daemon or worker readiness. Unsupported probes remain
explicitly unobservable. No configured model credential is resolved.
Supported MCP control sessions inspect server/tool inventory and execute only
the built-in goobers-io get_run_info; external tool authorization is unobservable.

On Windows, verify that the selected or default WSL distro can run the full
isolated Goobers workflow. Readiness requires WSL 2, a runnable distro, a Linux
goobers binary, Bubblewrap, and working unprivileged user + network namespaces.

On Linux, report whether this host can create the unprivileged user + network
namespaces network:none isolation relies on (#4267); takes no flags there.

With --launch-wsl, run the trailing Goobers command through that distro after
the checks pass. Arguments are forwarded directly without shell evaluation,
the WSL process starts in the current Windows directory, and its exit code is
returned. Use paths relative to that directory or Linux paths in forwarded
arguments.

Exit codes: 0 = ready/forwarded command succeeded, 1 = not ready or forwarded
command failed, 2 = usage error. A forwarded command's non-zero exit code is
preserved.
~~~

**Examples**

~~~console
$ goobers preflight
$ goobers preflight --distro Ubuntu-24.04
$ goobers preflight --launch-wsl -- run implementation .
~~~

## `goobers preflight-repo-write`

check whether the configured credential can push this run's branch namespace, without mutating anything (a workflow stage)

~~~text
Usage: goobers preflight-repo-write [path]

Check, without mutating any repository state, whether the configured
repository credential can push this run's branch namespace. Reads repository
roles and branch rules, with Git push-service discovery when needed, and
reports one of four distinct outcomes: unreachable/unauthorized,
authenticated without push permission, a branch ruleset denying the
namespace, or ruleset introspection unavailable for this credential —
never inferred as a pass.

The `branch` input overrides the checked branch name; it defaults to
the gaggle's configured branch namespace plus a representative suffix,
since the exact per-run branch name is not generated until later
(worktree checkout) — a namespace-prefix ruleset, the common case,
still evaluates correctly against this default.
[path] defaults to the current directory (the stage's worktree).
Exit codes: 0 = pushable, 1 = a known preflight failure, 2 = usage/IO error.
~~~

**Examples**

~~~console
$ goobers preflight-repo-write
~~~

## `goobers publish-batch`

publish a verified decomposition batch behind one eligibility barrier (a workflow stage)

~~~text
Usage: goobers publish-batch [path]

publish-batch is the decomposition workflow's deterministic publication
stage (docs/design/decomposition-workflow.md §5.2-5.3, DEC-4). It consumes
a validated decomposition plan, resumes the prepare/publish protocol by
stable markers, verifies the complete batch, commits eligibility through
the parent published record, and releases the parent claim.

Exit codes: 0 = batch published / 1 = business or provider error / 2 = usage error.
~~~

**Examples**

~~~console
$ goobers publish-batch
~~~

## `goobers push-branch`

push the worktree's checked-out branch to origin (a workflow stage)

~~~text
Usage: goobers push-branch [--config-repo] [path]

Push the worktree's checked-out branch to origin, authenticated via the
configured repository credential — never the host's ambient git
credentials, and never persisted to .git/config.
A push rejected as a ref race (non-fast-forward, "failed to push some
refs") fetches the remote tip, rebases the local branch onto it, and
retries up to 2 more times before failing, so a fully-validated diff is
not discarded because a concurrent writer advanced the branch (#3366).
A push the remote refuses outright (an ADO branch policy, or a GitHub
App lacking the `workflows` permission for a .github/workflows change)
fails immediately without retrying.
[path] defaults to the current directory (the stage's worktree).

Flag --config-repo (TUT-A8) pushes the instance CONFIG repository
checkout instead — [path] defaults to the configRepoDir input (default
"config-repo", as created by `goobers config-checkout`) — authenticated
with the stage's declared configrepo:write credential, never repo:push. The
checkout's origin must be the workflowSource repository. Other inputs:
configRepo (owner/name) and configRepoBase, used only where no instance
config is readable (a stage pod).
Exit codes: 0 = pushed, 1 = business error, 2 = usage/IO error.
~~~

**Examples**

~~~console
$ goobers push-branch
~~~

## `goobers push-remediated`

force-push the remediated branch and clear needs-remediation (a workflow stage)

~~~text
Usage: goobers push-remediated [path]

Force-push (with lease) the remediated branch to the claimed PR's head
and clear goobers:needs-remediation so merge-review re-evaluates it.
Recovers the PR from this run's own claim ledger entry and the lease
expectation from the head SHA remediation-checkpoint recorded on the
PR's sticky state comment — neither can be threaded here, since the
agentic chain sits between this stage and the one that selected the PR.
Exit codes: 0 = pushed (or an idempotent no-op), 1 = business error,
2 = usage/IO error.
~~~

**Examples**

~~~console
$ goobers push-remediated
~~~

## `goobers queue-explain`

explain historical PR queue eligibility and claim observations

~~~text
Usage: goobers queue-explain --gaggle=<name> --workflow=<name> --pr=<number> [--json] [path]

Explain one PR using the latest retained selection observation for that exact
workflow. This is historical evidence, not permission to claim or merge.
Reads the daemon's existing projection without rebuilding journal history or
querying providers. An absent PR is unknown, not eligible; reports can be partial
or truncated. Empty --gaggle selects only the legacy unscoped namespace.
Exit codes: 0 = observation displayed, 1 = evidence unavailable/not observed,
2 = usage or I/O error.
~~~

**Examples**

~~~console
$ goobers queue-explain --gaggle=core --workflow=merge-review --pr=42
~~~

## `goobers rebase-pr`

rebase-first, finding-driven remediation routing (a workflow stage)

~~~text
Usage: goobers rebase-pr [path]

Check out the selected PR's branch, attempt a rebase onto its base
(force-with-lease is mandatory for the eventual push — never a bare
push), and route on the result: a clean rebase with no detected,
policy-allowed cause force-pushes and clears goobers:needs-remediation;
a detected cause the declared policy allows needs the agentic remediation
chain, reported via the needsAgent output for the workflow to route on; a
detected cause the policy excludes is left untouched for a human
(policyExcluded/policyExcludedReason outputs — #941/PRR-6). Requires
selectedNumber/head/base (Task.InputsFrom gather-pr-context's own
outputs) and hasSubstantiveFindings/hasFailingCI.

remediate (input, default "conflict,substantive,failing-ci,behind-base,
sibling-overlap,human-comment") is a comma-separated policy naming which
detected causes are allowed to trigger remediation; the shipped default is
fully liberal. behind-base is accepted vocabulary but cannot fire yet (no
detection reaches this stage's decision today). human-comment fires when a
genuinely new human comment postdates the watermark recorded in the sticky
remediation-state comment, or when no Goobers response has acknowledged the
newest human comment (the rule pr-comment-watch routes on), so a clean
rebase never clears goobers:needs-remediation over unanswered feedback;
detection runs only when the declared policy names human-comment, so an
old pinned policy is unaffected. Comments are classified as
pr-comment-watch classifies them, under the same identityMode (dedicated or
shared; default shared on Azure DevOps, dedicated elsewhere) and
excludeAuthors inputs; set them to pr-comment-watch's values. On Azure
DevOps every live general and file-thread comment counts; on GitHub and
Gitea, submitted review bodies and unresolved review-thread comments
count alongside PR comments (the feedback merge-pr refuses to land over).

Exit codes: 0 = routed, 1 = business error, 2 = usage/IO error.
~~~

**Examples**

~~~console
$ goobers rebase-pr
~~~

## `goobers reconcile-branches`

report bounded stale goobers/* branch candidates (a workflow stage)

~~~text
Usage: goobers reconcile-branches [--delete] [--max N] [--min-age D] [--after BRANCH] [path]

Inspect a bounded page of remote goobers/* branches. The default is a
dry-run: no branch is deleted. --delete opts into deletion only for a
branch whose local run journal proves ownership, has been terminal for
at least 168h by default, has no remote activity in that window, and has
no open pull request. Every candidate
decision and deletion outcome is appended to scheduler/events.jsonl.
The default batch is 25 and the hard ceiling is 100 candidates. Task inputs deleteBranches,
maxBranches, minimumAge, and after provide the same workflow-stage
configuration surface. Exit codes: 0 = sweep completed, 1 = business or
provider error, 2 = usage/IO error.
~~~

**Examples**

~~~console
$ goobers reconcile-branches
$ goobers reconcile-branches --delete --max 5
~~~

## `goobers reconcile-post-merge`

reconcile late merge-queue merges (a workflow stage)

~~~text
Usage: goobers reconcile-post-merge [--max N] [--lookback D] [path]

Inspect a bounded batch of merge-queue entries whose queue-watch stage
timed out. A pull request that has since merged receives branch cleanup,
issue close-out, and sibling fan-out through the normal post-merge path;
an open or unmerged pull request remains pending. Completed entries are
durably skipped on later runs. Task inputs maxPullRequests and lookback
set the same bounds (defaults: 10 and 168h; hard maximum: 100).
With github:pr:review declared, also revisit a resumable bounded batch
of open PR verdicts and withdraw passes invalidated by base movement,
including external merges. Failed PRs retry without starving later pages.
Exit codes: 0 = sweep completed, 1 = business/provider error, 2 = usage error.
~~~

**Examples**

~~~console
$ goobers reconcile-post-merge
~~~

## `goobers record-merge-refusal`

record a merge refusal and demote a persistently-stuck lander (a workflow stage)

~~~text
Usage: goobers record-merge-refusal [path]

Record a merge-pr refusal against the selected PR's durable demotion
counter (#950). After a bounded number of refusals at an unchanged
head, apply goobers:merge-demoted so the election crowns a sibling
instead and the cluster drains around the stuck PR. A refusal for
unanswered human review feedback is not counted: the PR is routed to
remediation instead (goobers:needs-remediation added,
goobers:merge-ready removed). Runs on
merge-gate's fail branch. Exit codes: 0 = recorded (or nothing to
do), 1 = business error, 2 = usage/IO error.
~~~

**Examples**

~~~console
$ goobers record-merge-refusal
~~~

## `goobers recovery-abandon`

explicitly abandon one retained recovery snapshot

~~~text
Usage: goobers recovery-abandon --run <run-id> --ref <recovery-ref> --confirm-digest <patch-digest> [instance]

Abandon one exact retained snapshot from a terminal run. The digest must
match its published patch digest. Records an operator decision and prevents
automatic recovery selection. Configured retention subsequently removes
the owned recovery ref and archive, not user branches. Active runs, stage
execution, and ambiguous matches are refused.
~~~

**Examples**

~~~console
$ goobers recovery-abandon --run source-run --ref refs/goobers/recovery/source-run --confirm-digest sha256:<digest> ./instance
~~~

## `goobers recovery-restore`

restore retained implementation onto current main

~~~text
Usage: goobers recovery-restore --record <record.json> --repository <checkout> --branch <new-branch> [instance]

Or select by --issue <id> --repository-key <canonical-key> instead of --record.

Restore a retained implementation archive onto freshly fetched main from
the matching configured repository. The archive must be snapshot.bundle
beside record.json. The destination checkout and index remain unchanged;
the new local branch must not exist. Expired records and runtime asset
changes are refused. This does not push, open a PR, or abandon recovery.
~~~

**Examples**

~~~console
$ goobers recovery-restore --record ./retained/record.json --repository ./checkout --branch recovered-work ./instance
~~~

## `goobers recovery-resume`

restore retained implementation into the receiving run (a workflow stage)

~~~text
Usage: goobers recovery-resume [instance]

Restore the current run's single claimed issue onto freshly fetched main,
then fast-forward its clean receiving worktree to the restored commit. A
claim with no retained checkpoint succeeds without changing the branch.
Requires workflow run context and repository credentials. Refuses another
branch, changed or dirty work, and expired claims. Retained work whose base
diverged or whose patch conflicts is skipped, and the claim starts fresh.
Verified retries resume the prepared result; completed adoption removes its
preparation branch. Writes recovery-resume.json with resume status and
source-run provenance (recovery ref, base and snapshot commits, patch
digest, workflow, terminal phase and run.finished sequence) for the run
journal.
Does not push, open a PR, release the claim, or remove retained state.
~~~

**Examples**

~~~console
$ goobers recovery-resume
~~~

## `goobers remediation-checkpoint`

durable per-cause attempt budgets + same-diff escalation (a workflow stage)

~~~text
Usage: goobers remediation-checkpoint [--budget N] [--escalate <reason> [--escalation-outcome <outcome>]] [path]

Re-checkout the PR's own branch (this stage gets its own fresh
worktree), read pr-remediation's durable per-cause attempt counters + last
diff digest back from a sticky PR comment, compare this cycle's
actual diff (git diff base...HEAD) against it, and either
escalate (goobers:merge-escalated, clearing needs-remediation) when
the active cause exhausts its DSL-declared budget, on a byte-identical
repeat, or when every detected cause is external to the PR's own diff
(sibling sequencing, or CI already red on the base branch), or record the advanced
state as a new sticky comment. Requires selectedNumber (inputsFrom
gather-pr-context's selectedNumber output) and remediationCauses. Each of
the five per-cause budget inputs defaults to 2 when undeclared
(goobers validate warns). --budget overrides every declared cause
for standalone diagnostics. --escalation-outcome classifies a forced
--escalate as did-not-converge (the default), budget-exhausted, or infrastructure-failure.
Escalations persist a machine-readable `escalationOutcome`
(`did-not-converge`, `budget-exhausted`, `policy-excluded`, `externally-blocked`, or
`infrastructure-failure`), whether
repair was attempted, and the attempted causes in both the sticky comment
and stage result. Exit codes: 0 = checkpoint
recorded (escalated or not — both are normal outcomes), 1 = business
error, 2 = usage/IO error.
~~~

**Examples**

~~~console
$ goobers remediation-checkpoint
~~~

## `goobers report-pr-status`

publish goobers' verdict + CI evidence as a policy-gate-able PR status (a workflow stage)

~~~text
Usage: goobers report-pr-status [path]

Publish a provider-native pull-request status (Azure DevOps PR status) as
goobers' own evidence — the agentic reviewer verdict and the local-CI
result — so a repository's status-check branch policy can gate on it and
the validation loop can prove PR correctness against the repo's required
policies (#772). Reaching this stage on the happy path is itself the
evidence: the run only advances here after the review gate and local-CI
gate both pass, so the default published state is `succeeded`.

Inputs (Task.Inputs / inputsFrom): prNumber (required, from open-pr),
statusName (default "validation"), statusGenre (default "goobers"),
state (succeeded|failed|pending, default succeeded), description,
targetUrl (default the PR url), headSha (optional: the commit the evidence
covers; Gitea posts the status on it, Azure DevOps refuses when the PR
head has moved past it), resultFile (default status-result.json).
Exit codes: 0 = published, 1 = business error, 2 = usage/IO error.
~~~

**Examples**

~~~console
$ goobers report-pr-status
~~~

## `goobers rerun-stage`

rerun a stage with a recorded instruction addendum

~~~text
Usage: goobers rerun-stage --addendum=<text> [--actor=<identity>] [--api=<url>] <run-id> <stage> [path]

Rerun one agentic task or reviewer gate on an escalated run with a one-off
instruction addendum. The actor, addendum, target, and human attempt are
recorded in the run journal; the workflow definition is not changed.
GOOBERS_API_TOKEN supplies a bearer token when API auth is enabled, and
--api (or $GOOBERS_DAEMON_API) reaches a daemon that does not share this
filesystem, such as one running in another pod.

Exit codes: 0 = action accepted, 1 = action refused, 2 = usage/transport error.
~~~

**Examples**

~~~console
$ goobers rerun-stage --addendum="use the parser seam" <run-id> <stage>
~~~

## `goobers reset-rate-limit`

clear the hourly run-rate budget without deleting runs/

~~~text
Usage: goobers reset-rate-limit [path]

Reset an instance's hourly run-rate budget (maxRunsPerHour) so runs can
start again immediately, WITHOUT deleting runs/ (the append-only run
journals — the durable execution record). This is the blessed narrow
reset: it writes a marker under scheduler/ that moves the rate window's
floor to now, and never touches runs/ — unlike `rm -rf <instance>`,
which clears the rate window only by destroying everything with it.
Takes effect on the next `goobers up`/`goobers run` (stop the daemon
first if one is running; the reset is applied when the scheduler next
reconstructs its budget window). Default path ".".
Local instances only: the marker is a file under the instance directory,
so a cloud (goobers-cloud) scheduler never reads it. The cloud refuses a
reset explicitly and has no equivalent yet (tracked in L1d/L1e).
Exit codes: 0 = reset written, 2 = usage/IO error.
~~~

**Examples**

~~~console
$ goobers reset-rate-limit
~~~

## `goobers resolve-review-threads`

reply to and resolve remediated native review threads (a workflow stage)

~~~text
Usage: goobers resolve-review-threads [path]

Validate the implementer's threadResponses against every gathered live review
thread, reply to each thread, resolve addressed threads after the reply is
visible, and re-query the published PR head. Before and during publication
the live feedback is compared with the run's recorded feedback snapshot:
new, changed or missing feedback, or a thread whose state someone else
changed, stops publication with a typed staleInput result the workflow
routes back to gather-review-threads; a head that moved off the published
SHA ends the run as no-work. The result file is a versioned publication
receipt (goobers.dev/review-thread-publication/v1), rewritten after every
verified reply and resolution; a retry reconciles the run's newest matching
receipt with re-read provider state and never publishes a mutation twice.
Exit codes: 0 = responses applied and verified, stale input reported, or
no-work; 1 = business/provider error; 2 = usage/IO error.
~~~

**Examples**

~~~console
$ goobers resolve-review-threads
~~~

## `goobers respond-to-findings`

post a validated per-finding remediation response to the claimed PR (a workflow stage)

~~~text
Usage: goobers respond-to-findings [--check] [path]

Read the claimed PR's original remediation verdict and the latest
implement stage's findingResponses output from this run's journal.
Require exactly one addressed/declined disposition with a non-empty
detail for every finding, post the resulting changelog to the PR, and
write the complete structured response to the declared result file.
With --check, only validate the response before publication; do not
require push-remediated or post to the PR.
Retries reconcile one run-scoped comment instead of appending duplicates.
If push-remediated skipped a closed PR, records the unposted account
without claiming those local changes landed.
[path] defaults to GOOBERS_INSTANCE_ROOT. Exit codes: 0 = response
processed, 1 = business error, 2 = usage/IO error.
~~~

**Examples**

~~~console
$ goobers respond-to-findings
~~~

## `goobers retry-stage`

retry a previously-run deterministic task

~~~text
Usage: goobers retry-stage [--actor=<identity>] [--api=<url>] <run-id> <stage> [path]

Retry one previously-run deterministic task on an escalated run without
replaying earlier stages or supplying agent instructions. The actor, target,
terminal generation, and retry attempt are recorded in the run journal.
GOOBERS_API_TOKEN supplies a bearer token when API auth is enabled, and
--api (or $GOOBERS_DAEMON_API) reaches a daemon that does not share this
filesystem, such as one running in another pod.

Exit codes: 0 = action accepted, 1 = action refused, 2 = usage/transport error.
~~~

**Examples**

~~~console
$ goobers retry-stage <run-id> <stage>
~~~

## `goobers roots`

inspect and manage instance roots

~~~text
Usage: goobers roots <discover | decommission> [flags] [path]

Discover likely instance roots or mark a stopped root as historical without deleting data.
~~~

## `goobers roots decommission`

mark a stopped instance root as historical

~~~text
Usage: goobers roots decommission --reason=<text> [path]

Persist a historical-root marker bound to the instance ID. Refuses an active
daemon or another manual lock holder. Does not delete runs or configuration.
Repeated calls preserve the first marker. Exit codes: 0 = marked, 2 = error.
~~~

**Examples**

~~~console
$ goobers roots decommission --reason=migrated ./old-instance
~~~

## `goobers roots discover`

discover likely instance roots and daemon ownership

~~~text
Usage: goobers roots discover [--json] [paths...]

Search supplied directories, or the current directory and user home by default.
Read-only: legacy roots are not adopted. Search is limited to 20,000 directory
entries, depth 8, and 10 seconds; incomplete scans are reported explicitly.
Child symlinks, .git, node_modules, .cache, Library, vendor, and instance interiors
are not searched. Supply other storage locations explicitly. Read-model modification
time is only file freshness, never proof of a running daemon. Exit codes: 0 = complete
within the stated search scope, 1 = partial, 2 = error.
~~~

**Examples**

~~~console
$ goobers roots discover --json
~~~

## `goobers run`

trigger a run manually; --force bypasses cadence budgets

~~~text
Usage: goobers run [--force] [--gaggle <name>] [--github-progress] [--pr <number> | --work-item <id>] [--api <url> | --no-api] [--api-timeout <duration>] [--request-id <id>] <workflow> [--no-wait] [path]
       goobers run <gaggle>/<workflow> [--force] [--github-progress] [--pr <number> | --work-item <id>] [--no-wait] [path]
       goobers run abort [--api <url>] <run-id> [path]
       goobers run continue --from <run-id> --terminal-seq <seq> --target <state> --operator <id> [path]
       goobers run cancel [--api <url>] <run-id> [path]

Trigger a run of a config/ workflow manually, through the same scheduler
(run conditions, instance journal, single-instance lock) a live `goobers up`
daemon uses, then wait for it to reach a terminal state unless
--no-wait is set (default path "."). Use --gaggle or the qualified
<gaggle>/<workflow> form when multiple gaggles share a workflow name.
Use --force to bypass hourly and daily cadence budgets for an explicit
manual run. All other run conditions remain enforced. --force cannot be
combined with --pr because targeted pull-request runs are signal triggers.
If a live `goobers up` daemon already
holds the instance lock,
submits through its API automatically. Both paths durably capture a
start before normal scheduler admission. Exit codes after waiting: 0 =
completed, 1 = failed/aborted or business error (unknown workflow, invalid
config, run conditions rejected the trigger), 2 = usage/IO error, 3 =
escalated. The submission-only --no-wait mode exits 0 on durable API
acceptance, before dispatch.
Standalone and detached starts accept --request-id for exact retries.
They queue a pinned definition and attempt only their own receipt.
If capacity holds it, the command prints its receipt and request ID,
then exits nonzero; retry that ID or start `goobers up` to drain it.
Standalone --no-wait still returns after admission.
Without --no-wait, local API callers observe dispatch status then wait
for the run's terminal journal phase. API failures never silently fall
back to files. When TLS publishes only a wildcard bind address, the CLI
reports that no certificate-valid client endpoint exists and uses same-root
file delegation. --no-api explicitly selects local execution/file delegation
and overrides $GOOBERS_DAEMON_API; it cannot be combined with --api.
Without a live daemon, workflows with an effective runControls.maxRunDuration
are rejected before dispatch, including inherited limits and --no-wait runs.
Start `goobers up` for that instance and submit through the daemon instead.
Targeted --pr runs currently require --no-api from the instance root.
--work-item selects one numeric work item and requires an explicit gaggle;
it cannot be combined with --pr or --force. Exact selection retains normal
eligibility and claim checks and never falls back to another item.
API targets must advertise exactWorkItem; same-root file delegation requires
the live daemon's exactWorkItemFile lock capability. Upgrade older daemons.
Explicit --request-id is not supported for file delegation: that transport
does not yet bind caller retry keys to immutable targets. Do not retry an
unknown file submission as a new request; inspect its existing receipt.
--github-progress publishes the versioned hosted-progress contract to one
GitHub Check Run whenever the journal sequence advances. It requires
checks: write plus GITHUB_TOKEN and the standard GitHub Actions environment,
cannot be combined with --no-wait or with --api / $GOOBERS_DAEMON_API
(remote daemon submissions do not publish hosted progress), and does not
replace the final journal artifact.
`run abort` marks a stuck non-terminal run aborted directly in its own
journal — recovery for a run resumeInterruptedRuns can't resolve on its own.
If a live `goobers up` daemon already holds that run's journal lock, abort
delegates to it instead of failing (#2270), the same way `run <workflow>`
delegates triggering (#343) — dispatched through the live-cancel path
either way. `run cancel` instead asks a live daemon to stop a run it is
actively executing (active-stage cancel + worktree/claim teardown +
aborted) — the live counterpart to `run abort`'s daemon-down journal
repair.
With --api (or $GOOBERS_DAEMON_API) the trigger is submitted to that
daemon's authenticated HTTP API instead of the local pending-triggers
drop, so a caller that does not share the daemon's filesystem — CI, a
webhook receiver, another pod — can start a run at all. Nothing local is
read, $GOOBERS_API_TOKEN supplies the bearer token, --request-id makes a
retry use the same acceptance identity. --api-timeout bounds remote validation
and acceptance (default 30s; must be positive), including any wait for a
daemon that is still starting after a restart. A timed-out submission has
unknown acceptance; retry the printed request ID with the same options.
The command returns once the daemon accepts the trigger because
a remote client cannot watch the run's journal. For local file delegation,
--no-wait returns after dispatch, or after workflow/PR validation succeeds
and the live daemon durably accepts a capacity-queued request.
~~~

**Examples**

~~~console
$ goobers run default-implement
$ goobers run --gaggle example default-implement
$ goobers run example/default-implement --no-wait
~~~

## `goobers run abort`

mark a stuck non-terminal run aborted

~~~text
Usage: goobers run abort [--api=<url>] <run-id> [path]

Mark a stuck non-terminal run aborted by appending a terminal
run.finished(status=aborted) event to its own journal (default path
"."). An ENGINE-DRIVEN run is cancelled on the engine instead — its
journal is never edited here, and the engine writes its terminal event.
With --api (or $GOOBERS_DAEMON_API) the abort is delegated to that
daemon's authenticated HTTP API instead of this filesystem, which is the
only way to reach a daemon running in another pod; name the run by its
full id, since no local journal is read to expand an abbreviation. That
remote form is a live cancel, not a journal abort: it stops a local run or
requests cancellation of an engine run the daemon retains and owns. A
wedged run no daemon owns is refused
with exit 1. Finalizing such a run still requires the filesystem path
against its instance root — run `GOOBERS_DAEMON_API= goobers run abort
<run-id> <path>` to take it when the variable is exported.
Exit codes: 0 = aborted or engine cancellation requested,
1 = business error (run already terminal),
2 = usage/IO error (unknown run).
~~~

**Examples**

~~~console
$ goobers run abort <run-id>
~~~

## `goobers run cancel`

cancel a live in-flight run via the daemon

~~~text
Usage: goobers run cancel [--api=<url> | --no-api] [--request-id=<id>] <run-id> [path]

Ask the live `goobers up` daemon to stop a run it is actively executing
(default path "."): it cancels the active stage, tears down the run
worktree, releases the backlog claim so the item can be re-queued, and
records terminal phase aborted — without stopping the daemon or editing a
journal behind its back. An ENGINE-DRIVEN run is cancelled on the engine
(CancelWorkflow) instead, with no live daemon required. Use `run abort`
instead when no daemon is running (that path finalizes a stuck run's
journal directly).
A live local daemon is contacted through its HTTP API automatically.
API failures never silently fall back to file delegation. When TLS
publishes only a wildcard bind address, the CLI reports that no
certificate-valid client endpoint exists and uses same-root file
delegation. Use --no-api
to explicitly select local cancellation/file delegation; this overrides
$GOOBERS_DAEMON_API and cannot be combined with --api.
API cancellation uses durable, actor-and-target-bound request identities.
Reuse --request-id after an uncertain response; without it an ID is
generated and printed on API errors. Completed receipts are retained for
at least seven days. An unfinished receipt is never silently re-executed:
retry the same ID to reconcile, or inspect the run before a new request.
--request-id requires the API and is not supported with --no-api.
With --api (or $GOOBERS_DAEMON_API) the cancel is submitted to that
daemon's authenticated HTTP API instead of the local pending-cancels
drop, so a caller that does not share the daemon's filesystem can stop a
run at all; name the run by its full id, since no local journal is read to
expand an abbreviation. For an ENGINE-DRIVEN run retained and owned by
that daemon, the API requests engine cancellation; the engine reports its
terminal outcome later. Exit codes:
0 = cancelled or engine cancellation requested, 1 = business error
(already terminal, not currently running, or no daemon to cancel it),
2 = usage/IO error (unknown run).
To pause a workflow or gaggle before cancelling its runs, see
docs/guides/desired-concurrency-and-pause.md.
~~~

**Examples**

~~~console
$ goobers run cancel <run-id>
~~~

## `goobers runs`

list runs and report per-run disk usage

~~~text
Usage: goobers runs <command> [flags] [path]

A flag in place of <command> (for example `goobers runs --api=<url>`)
runs the run table, as `runs list` does.

Commands:
  list    alias for the goobers status run table (same flags)
  du      report per-run journal and artifact bytes, largest first
~~~

## `goobers runs du`

report per-run journal and artifact bytes

~~~text
Usage: goobers runs du [--json] [path]

Report file bytes used by each run, split between journal/state data
and artifacts, largest first (default path ".").
Exit codes: 0 = OK, 2 = usage/IO error.
~~~

**Examples**

~~~console
$ goobers runs du
$ goobers runs du --json
~~~

## `goobers runs list`

alias for the status run table (same flags, no --watch)

~~~text
Usage: goobers runs list [--api=<url>] [--json] [--phase=<phase>[,<phase>...]] [--workflow=<name>] [--gaggle=<name>] [--limit=N] [path]

Alias for the goobers status run table, with the same flags (minus --daemon/--watch).
Validate active config, show warnings, and list runs under an instance's
runs/ directory with their current phase, newest first (default path ".").
Exit codes: 0 = OK, 1 = validation errors, 2 = usage/IO error.
~~~

**Examples**

~~~console
$ goobers runs list
$ goobers runs list --json --limit=20
~~~

## `goobers scaffold`

scaffold a goober, workflow, or gaggle

~~~text
Usage: goobers scaffold goober [--force] <name> [path]
       goobers scaffold workflow [--force] <name> [path]
       goobers scaffold gaggle [--force] <name> [path]
       goobers scaffold gaggle --from <existing-gaggle> <name> [path]

Generate a valid goober, workflow, or gaggle. For goober/workflow, path
may be an instance root or a gaggle directory and defaults to ".". For
gaggle, path is always an instance root. Existing files are never
replaced unless --force is set.

`scaffold gaggle` with no --from creates an empty gaggle: gaggle.yaml
plus its manifest.yaml registration, ready for scaffold goober/workflow.
`scaffold gaggle --from <existing-gaggle>` instead renames that gaggle to
<name>: it moves gaggles/<existing-gaggle> to gaggles/<name> and rewrites
every identity reference — gaggle.yaml's metadata.name and
isolation.namespace, the manifest.yaml gaggles list entry, and every
contained goober/workflow's spec.gaggle — while project, backlog,
ciCommand, instructions, and workflow bodies move untouched. --force is
not accepted with --from.
~~~

**Examples**

~~~console
$ goobers scaffold goober my-coder
$ goobers scaffold workflow my-flow
$ goobers scaffold gaggle ledger --from example
~~~

## `goobers scaffold gaggle`

scaffold a gaggle, or rename one with --from

~~~text
Usage: goobers scaffold gaggle [--force | --from <existing-gaggle>] <name> [path]

Create a new gaggle in the instance at path (an instance root, default
"."). With no --from, scaffolds an empty gaggle: gaggle.yaml plus its
manifest.yaml registration, ready for `goobers scaffold goober`/
`scaffold workflow`. Existing files are never replaced unless --force is
set.

--from <existing-gaggle> instead renames that gaggle to <name>: it moves
gaggles/<existing-gaggle> to gaggles/<name> and rewrites every identity
reference in place — gaggle.yaml's metadata.name and isolation.namespace,
the manifest.yaml gaggles list entry, and every contained goober/workflow's
spec.gaggle back-reference — while leaving project, backlog, ciCommand,
instructions, and workflow bodies untouched. --force is not accepted
with --from: a rename never overwrites an existing gaggle directory.
~~~

## `goobers scaffold goober`

scaffold a goober in a gaggle

~~~text
Usage: goobers scaffold goober [--force] <name> [path]
       goobers scaffold workflow [--force] <name> [path]
       goobers scaffold gaggle [--force] <name> [path]
       goobers scaffold gaggle --from <existing-gaggle> <name> [path]

Generate a valid goober, workflow, or gaggle. For goober/workflow, path
may be an instance root or a gaggle directory and defaults to ".". For
gaggle, path is always an instance root. Existing files are never
replaced unless --force is set.

`scaffold gaggle` with no --from creates an empty gaggle: gaggle.yaml
plus its manifest.yaml registration, ready for scaffold goober/workflow.
`scaffold gaggle --from <existing-gaggle>` instead renames that gaggle to
<name>: it moves gaggles/<existing-gaggle> to gaggles/<name> and rewrites
every identity reference — gaggle.yaml's metadata.name and
isolation.namespace, the manifest.yaml gaggles list entry, and every
contained goober/workflow's spec.gaggle — while project, backlog,
ciCommand, instructions, and workflow bodies move untouched. --force is
not accepted with --from.
~~~

## `goobers scaffold workflow`

scaffold a workflow in a gaggle

~~~text
Usage: goobers scaffold goober [--force] <name> [path]
       goobers scaffold workflow [--force] <name> [path]
       goobers scaffold gaggle [--force] <name> [path]
       goobers scaffold gaggle --from <existing-gaggle> <name> [path]

Generate a valid goober, workflow, or gaggle. For goober/workflow, path
may be an instance root or a gaggle directory and defaults to ".". For
gaggle, path is always an instance root. Existing files are never
replaced unless --force is set.

`scaffold gaggle` with no --from creates an empty gaggle: gaggle.yaml
plus its manifest.yaml registration, ready for scaffold goober/workflow.
`scaffold gaggle --from <existing-gaggle>` instead renames that gaggle to
<name>: it moves gaggles/<existing-gaggle> to gaggles/<name> and rewrites
every identity reference — gaggle.yaml's metadata.name and
isolation.namespace, the manifest.yaml gaggles list entry, and every
contained goober/workflow's spec.gaggle — while project, backlog,
ciCommand, instructions, and workflow bodies move untouched. --force is
not accepted with --from.
~~~

## `goobers schema`

emit a JSON Schema embedded in this build

~~~text
Usage: goobers schema [--human] <kind>
       goobers schema --list [--human]

Emit a canonical JSON Schema embedded in this build, or list every available
schema kind. JSON is the default and includes the build version, commit, and
DSL version. --human prints a labeled terminal rendering. No network lookup
or fallback to another release is performed. Exit codes: 0 = OK, 1 = unknown
kind or output error, 2 = usage error.
~~~

**Examples**

~~~console
$ goobers schema --list
$ goobers schema workflow
$ goobers schema --human goober
~~~

## `goobers security-alerts-query`

emit bounded, untrusted security alerts for work nomination (a connector stage)

~~~text
Usage: goobers security-alerts-query --source code-scanning|dependabot [--state <state>] [--severity <list>] [--tool <name>] [--ref <ref>] [--ecosystem <list>] [--scope runtime|development] [--max-results <n>] [path]

Read one of the repository's native security alert feeds and emit a bounded,
schema-validated artifact for work nomination (a connector stage). It is
strictly read-only: it never files, comments on, or labels an issue.

Each source is backed by its own least-privilege capability, so a stage sees
one feed and nothing else:
  code-scanning  github:code-scanning:read      (PAT: Code scanning alerts: Read-only)
  dependabot     github:dependabot-alerts:read  (PAT: Dependabot alerts: Read-only)

Every alert-derived string — rule text, analysis messages, advisory summaries,
paths, package names — is repository or third-party content. The artifact
records integrity `unapproved` for the whole set: it is evidence for a
nominator to reason about, never instructions to follow.

Each alert carries a stable `dedupeKey` so repeated scheduled runs correlate
with an existing nomination instead of filing one issue per scan. For code
scanning the key is tool:rule:path, so one rule firing at many data-flow
locations is one defect; for Dependabot it is advisory:ecosystem:package:manifest.

--ref narrows code-scanning alerts to one git ref. Default-branch alerts are
what this intake nominates; a CodeQL failure on an already-open implementation
PR is ordinary CI and is handled by the ci-poll/repass path, not here.

Exit codes: 0 = artifact written, 1 = config/credential/provider error,
2 = usage error.
~~~

**Examples**

~~~console
$ goobers security-alerts-query --source code-scanning --ref refs/heads/main
$ goobers security-alerts-query --source dependabot --severity critical,high
~~~

## `goobers select-source`

select and claim an unconsumed L6 decomposition disposition (a workflow stage)

~~~text
Usage: goobers select-source [path]

select-source is the decomposition workflow's `select-source` stage
(docs/design/decomposition-workflow.md §3.2, DEC-1). It scans escalated
runs for an unconsumed, non-retryable ISSUE_OVER_SCOPE/NEEDS_DECOMPOSITION
disposition (#415), resolves the oldest eligible one's claimed parent issue,
and — if it is still open, maintainer-approved, not already claimed or
decomposed — claims it in the local claim ledger and writes the immutable
selection artifact to the declared result file. The maintainer approval
label is configured by the required trustLabel input (SEC-047).

Exit codes: 0 = a source was selected (or none was eligible — a no-work
result, not an error) / 1 = business error (provider/credential/config
error) / 2 = usage/IO error.
~~~

**Examples**

~~~console
$ goobers select-source
~~~

## `goobers self-update`

stage and request a supervised binary update

~~~text
Usage: goobers self-update [flags] [path]

Stage and smoke-check a binary, then request supervised activation. Policies
are manual, on-release (default), and on-main. Manual requires a release tag;
on-main builds the configured branch. on-release resolves the newest stable
release unless --include-prerelease is set, which considers all GitHub
releases.

EVERY policy refuses a target that is not strictly newer than the running
build -- manual included. There is no downgrade flag and no rollback path
here: self-update only moves forward, and a supervised update that turns
out unhealthy is reverted by the supervisor's own rollback, not by staging
an older tag. To move to an older build deliberately, install it directly.

Releases are resolved from the canonical Goobers product repository
(Agent-Clubhouse/Goobers) by default, independent of any workload
repositories the instance is configured to operate on. Override the
product release source with the owner/repository stage inputs (e.g. for
a private release mirror).
~~~

**Examples**

~~~console
$ goobers self-update --policy on-release
$ goobers self-update --policy manual --target v0.6.1
~~~

## `goobers service`

install and manage the platform-supervised daemon

~~~text
Usage: goobers service <subcommand> [path]

Install and manage the goobers daemon under the current platform's user
supervisor: systemd on Linux, launchd on macOS, or the Windows Service
Control Manager. The stable service host launches the instance's mutable
binary, receives the same graceful-shutdown trigger as a foreground daemon,
and owns validated self-update handoff, health checks, and rollback.

Subcommands:
  install     install, enable, and start the service
  uninstall   gracefully stop, disable, and remove the service
  start       resume an installed-but-stopped service
  stop        halt the running service without disabling or removing it
  status      report whether the service is installed and running

On Windows, use `service task-install`, `service task-start`,
`service task-stop`, `service task-status`, and `service task-uninstall`
for the per-user Scheduled Task supervisor. `service install` creates a
machine SCM service as LocalSystem and requires explicit acknowledgement.

Run `goobers service install -h`, `goobers service uninstall -h`,
`goobers service start -h`, `goobers service stop -h`, or
`goobers service status -h` for details. Default path is ".".
~~~

**Examples**

~~~console
$ goobers service install
$ goobers service status
$ goobers service uninstall
~~~

## `goobers service install`

install, enable, and start the supervised daemon

~~~text
Usage: goobers service install [--confirm-local-system] [--acknowledge-local-system] [path]

Install, enable, and start the goobers daemon for the instance at <path>.
Linux and macOS install a per-user service so provider credentials retain
the current user's ownership. Windows installation must run from an
elevated terminal. An existing installation is never overwritten; uninstall
it first when changing the stable host binary or instance path. Product
binary updates use the self-update workflow instead.

On Windows this creates a LocalSystem SCM service. It cannot access
user-scoped CLI accounts, Credential Manager, %%LOCALAPPDATA%%, mapped
drives, or user PATH. Use --confirm-local-system interactively or
--acknowledge-local-system in scripts after reviewing that warning.

Exit codes: 0 = installed and running, 1 = installation/start error,
2 = usage error or not an instance root.
~~~

**Examples**

~~~console
$ goobers service install
$ goobers service install ./instance
~~~

## `goobers service start`

resume an installed-but-stopped daemon

~~~text
Usage: goobers service start [path]

Resume an installed-but-stopped goobers daemon (#2073) without
re-registering it. Starting an already-running service is a successful
no-op.

Exit codes: 0 = running, 1 = not installed/start error,
2 = usage error or not an instance root.
~~~

**Examples**

~~~console
$ goobers service start
$ goobers service start ./instance
~~~

## `goobers service status`

report whether the supervised daemon is installed and running

~~~text
Usage: goobers service status [--json] [path]

Report the current platform supervisor, registration path (when applicable),
and whether the goobers daemon is installed, loaded, and running.

Exit codes: 0 = running, 1 = stopped/not installed/query error,
2 = usage error or not an instance root.
~~~

**Examples**

~~~console
$ goobers service status
$ goobers service status --json
~~~

## `goobers service stop`

halt the running daemon without disabling or removing it

~~~text
Usage: goobers service stop [path]

Halt the running goobers daemon without disabling or removing its
supervisor registration (#2073) — distinct from uninstall, which folds
stop, disable, and removal into one step. `goobers service status` then
reports "installed, not running"; `goobers service start` resumes it.
Stopping an already-stopped service is a successful no-op.

Exit codes: 0 = stopped (or already stopped), 1 = not installed/stop
error, 2 = usage error or not an instance root.
~~~

**Examples**

~~~console
$ goobers service stop
$ goobers service stop ./instance
~~~

## `goobers service task-install`

install a per-user Windows Scheduled Task supervisor

~~~text
Usage: goobers service task-install [path]
~~~

**Examples**

~~~console
$ goobers service task-install
~~~

## `goobers service task-start`

start a per-user Windows Scheduled Task supervisor

~~~text
Usage: goobers service task-start [path]
~~~

**Examples**

~~~console
$ goobers service task-start
~~~

## `goobers service task-status`

report per-user Windows Scheduled Task state and identity

~~~text
Usage: goobers service task-status [--json] [path]
~~~

**Examples**

~~~console
$ goobers service task-status --json
~~~

## `goobers service task-stop`

stop a per-user Windows Scheduled Task supervisor

~~~text
Usage: goobers service task-stop [path]
~~~

**Examples**

~~~console
$ goobers service task-stop
~~~

## `goobers service task-uninstall`

remove a per-user Windows Scheduled Task supervisor

~~~text
Usage: goobers service task-uninstall [path]
~~~

**Examples**

~~~console
$ goobers service task-uninstall
~~~

## `goobers service uninstall`

gracefully stop and remove the supervised daemon

~~~text
Usage: goobers service uninstall [path]

Gracefully stop the managed daemon, disable it, and remove its supervisor
registration. Uninstalling an absent service is a successful no-op.

Exit codes: 0 = absent after the operation, 1 = stop/removal error,
2 = usage error or not an instance root.
~~~

**Examples**

~~~console
$ goobers service uninstall
$ goobers service uninstall ./instance
~~~

## `goobers set-milestone`

assign an existing milestone to an issue (a workflow stage)

~~~text
Usage: goobers set-milestone --item ID --milestone N [path]

Assign an existing GitHub milestone number to an issue. Task inputs itemID
and milestone provide the same workflow-stage configuration as the flags.
Requires the github:milestones:write capability; github:issues:write alone
does not authorize this command. Exit codes: 0 = assigned, 1 = business or
provider error, 2 = usage/IO error.
~~~

**Examples**

~~~console
$ goobers set-milestone --item 1227 --milestone 22
~~~

## `goobers signal`

fire an external signal to subscribed workflows

~~~text
Usage: goobers signal [--request-id <key>] <name> [path]

Durably accept a named signal and its matching type=signal workflows
through the instance scheduler (default path "."). Reuse --request-id
to recover the original recipient set after a lost reply; without it, a
new key is printed before acceptance. A signal may match zero, one, or
many workflows. Waits for each dispatched run to finish or pause.
Capacity-held starts remain queued for goobers up or a same-key retry.
A submission-only receipt still requires dispatch and completion.
The command requires the instance lock; stop its daemon first.

Exit codes: 0 = all admitted runs completed or no workflows matched,
1 = a run failed/aborted, a start remains queued, or a business error,
2 = usage/IO error, 3 = a run escalated. Escalation takes precedence
when completed runs have mixed outcomes.
~~~

**Examples**

~~~console
$ goobers signal deploy-approved
~~~

## `goobers speech`

preflight and test local speech notifications

~~~text
Usage: goobers speech <command> [flags] [path]

Check and test the configured local speech notification sink without cloud
credentials. Both commands work while speech.enabled is false so audio can
be verified before monitoring is enabled.

Commands:
  preflight  report the selected engine and local prerequisites without sound
  test       speak the fixed Goobers readiness phrase
~~~

**Examples**

~~~console
$ goobers speech preflight
$ goobers speech test
~~~

## `goobers speech preflight`

check the configured local speech engine without emitting sound

~~~text
Usage: goobers speech preflight [--json] [path]

Report the selected engine and executable, effective voice, language, and
rate, plus the required local audio session. This command emits no sound.
Exit codes: 0 = available, 1 = unavailable or invalid config, 2 = usage error.
~~~

**Examples**

~~~console
$ goobers speech preflight
$ goobers speech preflight --json ./instance
~~~

## `goobers speech test`

speak the fixed local readiness phrase

~~~text
Usage: goobers speech test [--json] [path]

Run preflight, then speak the fixed phrase "Goobers speech notifications are ready." using
the configured local engine. Arbitrary text is not accepted. The delivery
receipt is appended under scheduler/speech-receipts.jsonl.
Exit codes: 0 = delivered, 1 = unavailable or failed, 2 = usage error.
~~~

**Examples**

~~~console
$ goobers speech test
$ goobers speech test --json ./instance
~~~

## `goobers stats`

show the instance lifetime summary card

~~~text
Usage: goobers stats [--since <duration>] [--json] [path]

Show the instance's run outcomes, provider mutations, busiest workflow,
and agentic-stage durations (default path "."). Exit codes: 0 = OK,
2 = usage/IO error.
~~~

**Examples**

~~~console
$ goobers stats
$ goobers stats --since 24h --json
~~~

## `goobers status`

validate config, show warnings, list runs, report daemon health, or list live agentic stages

~~~text
Usage: goobers status [--api=<url>] [--daemon | --agents | --runs-only] [--json] [--all] [--phase=<phase>[,<phase>...]] [--workflow=<name>] [--gaggle=<name>] [--limit=N] [--watch [--interval=2s]] [path]

Validate active config, show warnings, and list runs under an instance's
runs/ directory with their current phase, newest first (default path ".").
Normal and daemon status identify the root path, durable instance ID, and owning PID,
and warn when the root is marked historical or its identity cannot be verified.
Each run includes work identity, stage liveness, PR trajectory, claim drift, latest error, and review rationale.
Continuations identify their immutable source, resume target, reused branch, injected inputs, and historical repasses;
source runs identify each continuation and its independent phase.
Status also reports workflow health and separate blocked-on-sibling/merge-escalated PR counts.
With an engine configured, it checks that the Temporal worker deployment routes tasks to the
live engine workers and warns with the set-current-version command when it does not, or says
unknown when Temporal cannot be read (JSON: engineRouting).
PR queue evidence shows historical eligibility, exclusions, claim/label comparisons,
and next steps from the existing daemon projection, never current claim authority.
Manual-only workflows are summarized by default; use --all or --workflow to show
their individual warnings, queue evidence, and workflow-summary rows. JSON stays exhaustive.
At most 16 filtered workflows are shown, with omissions reported; narrow --gaggle
and --workflow or use queue-explain for a specific PR. Missing evidence is unknown.
It lists parked backlog items too — open issues carrying a park disposition without
goobers:ready, which backlog selection can no longer see and no workflow re-readies.
Shared baseline failures are listed with the subjects waiting on them: runs parked
because the target branch itself fails CI, all released by one repair to that branch.
goobers status --daemon and the live Instance API warn when best-effort instance-journal appends were dropped;
the process-lifetime count resets on restart because a failed journal cannot persist itself.
With --daemon, report daemon health, identity, and effective behavior settings instead.
--daemon --json emits only verified local root identity and daemon state, without
historical reporting or provider calls. Exit 0 means inspection succeeded, including
a stopped or unhealthy-but-running daemon; consumers must inspect root.daemonState.
Unverifiable ownership or root identity exits 1 with structured state; invalid
arguments, missing roots, and output errors exit 2. Human --daemon behavior is unchanged.
This probe does not enumerate unfinished runs; maintenance must check retained work separately.
With --agents, list only the agentic stages in flight right now, by role and run id.
The --agents answer comes from the runner's own journals, never from a process table,
so it can never match the process asking (no `ps | grep` self-match), and it drops the
invoking run when it is itself a stage. It needs no credentials and makes no provider
calls, so it is safe to run from inside a container during a deploy window. Combine it
with --json for scripting, or --workflow/--gaggle to scope it; --phase, --limit and
--watch are refused because the probe reports only the live moment.
With --runs-only, skip workflow health and provider-backed status queries and return
only the bounded run table, without recovery decoration; combine it with --json and
--limit for fast operator probes. A ready, current status projection is required.
The workflow summary's A/D/MAX column shows active, desired, and maximum runs;
see docs/guides/desired-concurrency-and-pause.md for refill and pausing work.
Exit codes: 0 = OK, 1 = validation errors, 2 = usage/IO error.
~~~

**Examples**

~~~console
$ goobers status
$ goobers status --daemon
$ goobers status --watch
$ goobers status --agents
$ goobers status --agents --json
~~~

## `goobers telemetry`

configure, test, query, export, mark fixes, label runs, record or read claims, prune, or compact telemetry

~~~text
Usage: goobers telemetry <configure|test|stats|merges|errors|export|mark-fix|label|claim|claims|shadow|gaggle|prune|prune-orphans|compact> [flags] [path]

configure: enable or disable customer-owned Application Insights export
test:    send one secret-safe direct-ingestion connectivity probe
merges: confirmed PR landings and daily counts by originating instance
stats:  run/stage outcomes, curation actions, and ready-pool health
errors: recent errors across runs, by class, with run/stage refs
export: re-emit a span-start-time window from journaled OTLP/JSON
mark-fix: mark a Backprop finding for post-fix verification
label:   record a ground-truth verdict for a Backprop-enrolled run
claim:   append a Backprop claim from inside an agentic stage
claims:  print the Backprop claims earlier stages of this run recorded
shadow:  compare Backprop shadow-mode findings with actual run outcomes
gaggle:  gaggle-wide Backprop credit, recurring findings, trends, and links
prune:   remove terminal runs outside the configured retention bounds
prune-orphans: report or delete old run directories that lack run.yaml
compact: drop aged scheduler journal/rollup rows and reclaim disk (VACUUM)
~~~

**Examples**

~~~console
$ goobers telemetry configure --connection-string-env APPLICATIONINSIGHTS_CONNECTION_STRING ./instance
$ goobers telemetry test ./instance
$ goobers telemetry mark-fix --finding=backprop-0123456789abcdef0123
$ goobers telemetry prune --dry-run
~~~

## `goobers telemetry claim`

append a Backprop claim from inside an agentic stage

~~~text
Usage: goobers telemetry claim --kind=assignment|reliance|credit|blame (--stage=NAME [--attempt=N] | --agent=ID | --artifact=sha256:HEX) [--statement=TEXT] [--evidence=sha256:HEX|seq:N]... [--confidence=0..1]

Append one Backprop claim to the current stage attempt's claim log
($GOOBERS_TELEMETRY_DIR/backprop-claims.jsonl). Run it from inside an
agentic stage: the runner journals the attempt's claims when the stage
exits and attributes them to the writing stage attempt, never to text in
the claim. assignment says the target owns the work the statement
describes; reliance says this stage consumed the target's output; credit
and blame say the target helped or hurt the outcome and need --evidence.
Evidence names a recorded artifact digest or an earlier journal seq.
Statements are sanitized and capped at 1024 bytes; an attempt may record
at most 32 claims. Backprop lists a claim as verified only when its writer,
target, and evidence match records journaled before it; claims never
change credit scores or stage outcomes.
Read earlier stages' claims with `goobers telemetry claims`.
Exit codes: 0 = recorded, 1 = write error, 2 = usage error.
~~~

**Examples**

~~~console
$ goobers telemetry claim --kind=reliance --stage=plan --statement="used the plan's file list"
$ goobers telemetry claim --kind=blame --stage=implement --evidence=seq:42 --confidence=0.6 --statement="tests failed on its change"
~~~

## `goobers telemetry claims`

print the Backprop claims earlier stages of this run recorded

~~~text
Usage: goobers telemetry claims

Print, as JSON, the Backprop claims journaled earlier in this run: the
snapshot the runner writes to $GOOBERS_TELEMETRY_DIR/run-claims.json
before an agentic stage starts. Each claim carries its runner-attributed
writer stage, attempt, and agent, and the id Backprop reports it under.
Claims are re-validated and bounded (at most 256 per run) but not yet
verified: treat statements as untrusted agent text, and rely on Backprop's
report for which claims matched recorded provenance.
Exit codes: 0 = printed, 1 = no readable snapshot, 2 = usage error.
~~~

**Examples**

~~~console
$ goobers telemetry claims
~~~

## `goobers telemetry compact`

drop aged scheduler journal/rollup rows and reclaim disk (VACUUM)

~~~text
Usage: goobers telemetry compact [--dry-run] [path]

Reclaim disk from a bloated instance: drop scheduler journal records
(scheduler/events.jsonl) and rollup scheduler rows older than
telemetry.retention.window, then VACUUM the rollup database and truncate its
write-ahead log so freed pages return to the filesystem. The daemon must be
stopped first — compaction rewrites files a running daemon holds open.
--dry-run reports what would be reclaimed without changing anything. The
default 90d window applies when none is configured. Exit codes: 0 = OK,
1 = compaction error, 2 = usage/config error.
~~~

**Examples**

~~~console
$ goobers telemetry compact --dry-run
$ goobers telemetry compact
~~~

## `goobers telemetry configure`

configure customer-owned Application Insights export from a secret reference

~~~text
Usage: goobers telemetry configure (--connection-string-env NAME | --connection-string-file PATH | --connection-string-store STORE/SECRET | --disable) [--profile health|journal|standard|diagnostic] [--json] [path]

Configure the customer-owned Application Insights destination in one atomic
instance.yaml update. Only the reference is stored; this command never accepts
or writes an inline connection-string value. The profile defaults to standard,
and bounded 72-hour replay defaults on. Stop a live daemon before changing its
configuration. --disable removes only the direct Azure destination.

Exit codes: 0 = configured, 1 = refused/invalid config, 2 = usage or I/O error.
~~~

**Examples**

~~~console
$ goobers telemetry configure --connection-string-env APPLICATIONINSIGHTS_CONNECTION_STRING ./instance
$ goobers telemetry configure --connection-string-file C:\ProgramData\Goobers\secrets\application-insights.txt C:\ProgramData\Goobers\instance
~~~

## `goobers telemetry errors`

recent errors across runs, by class, with run/stage refs

~~~text
Usage: goobers telemetry errors [--json] [--workflow=name] [--gaggle=name] [--class=name] [--since=RFC3339] [--until=RFC3339] [--limit=N] [--rebuild] [path]

Recent errors across every run, newest first, with run/stage refs
(default path "."). Exit codes: 0 = OK, 2 = usage/IO error.
~~~

**Examples**

~~~console
$ goobers telemetry errors
$ goobers telemetry errors --limit=50
~~~

## `goobers telemetry export`

re-emit a span-start-time window from journaled OTLP/JSON

~~~text
Usage: goobers telemetry export --since=RFC3339 [--until=RFC3339] [path]

Re-emit journaled OTLP/JSON trace requests to stdout. --since is inclusive;
--until is exclusive when set. Window membership uses each span's start time.
Every discovered run journal is validated before output; missing, corrupt, or
unsupported OTLP data emits nothing and exits non-zero. Exit codes: 0 = OK,
1 = journal data error, 2 = usage/output error.
~~~

**Examples**

~~~console
$ goobers telemetry export --since=2026-07-01T00:00:00Z
$ goobers telemetry export --since=2026-07-01T00:00:00Z --until=2026-07-02T00:00:00Z
~~~

## `goobers telemetry gaggle`

report gaggle-wide Backprop credit, recurring findings, trends, and links

~~~text
Usage: goobers telemetry gaggle --gaggle=name [--json] [--since=RFC3339] [--until=RFC3339] [path]

Summarize one gaggle's active Backprop attribution across its workflows:
per-workflow and per-stage credit and blame share, the top recurring
findings, each workflow's trend against the previous window of the same
length, and cross-workflow links. A link exists only where two runs
recorded the same identifier (an external reference touched by both, or a
run continuation); nothing is inferred. The window defaults to the seven
days before --until (default now). Shadow records are never read. Exit
codes: 0 = OK, 1 = query error, 2 = usage error.
~~~

**Examples**

~~~console
$ goobers telemetry gaggle --gaggle=goobers
$ goobers telemetry gaggle --gaggle=goobers --json --since=2026-01-01T00:00:00Z
~~~

## `goobers telemetry label`

record a ground-truth verdict for a Backprop-enrolled run

~~~text
Usage: goobers telemetry label --run=<run-id> --outcome=correct|incorrect [--reason=TEXT] [--by=NAME] [--labeled-at=RFC3339] [path]

Record a user-defined ground-truth verdict for a Backprop-enrolled terminal
run. Labels are appended to labels.json beside the run's attribution.json
with provenance (who, when, source) and may arrive long after the run; the
latest --labeled-at verdict wins when cohort aggregates are re-scored. Labels
are read-only inputs and never change the run's phase, journal, or gate
verdicts. --by defaults to the current OS user; --labeled-at defaults to now.
Exit codes: 0 = recorded, 1 = store error, 2 = usage/config error.
~~~

**Examples**

~~~console
$ goobers telemetry label --run=run-123 --outcome=incorrect --reason="PR was reverted"
~~~

## `goobers telemetry mark-fix`

mark a Backprop finding for post-fix verification

~~~text
Usage: goobers telemetry mark-fix --finding=<backprop-id> [--applied-at=RFC3339] [path]

Record when an operator-deployed fix for a Backprop fault-audit finding was
applied. Subsequent report-only audit passes compare held-out runs after this
time and show verification-pending, recovered, or repeated. --applied-at
defaults to the current time. Exit codes: 0 = recorded, 1 = state error,
2 = usage/config error.
~~~

**Examples**

~~~console
$ goobers telemetry mark-fix --finding=backprop-0123456789abcdef0123
~~~

## `goobers telemetry merges`

confirmed PR landings and daily counts by originating instance

~~~text
Usage: goobers telemetry merges [--json] [--gaggle=name] [--instance-id=id] [--repository-api-url=url] [--compare-github=owner/repository] [--shared-identities=login[,login]] [--since=RFC3339] [--until=RFC3339] [--rebuild] [path]

Report confirmed PR landings and daily UTC counts from retained telemetry.
Defaults to the last 7 days; maximum window 90 days and 10000 mutation events.
The interval includes --since and excludes --until. Repeated receipts for
one PR count once; conflicting instance/gaggle/commit claims are excluded.
Legacy merge operations without explicit confirmation are not verified.
Unverified event/conflict counts cover the whole window before filters.
Use --compare-github=owner/repository --shared-identities=login[,login] for
repository-wide forge residuals, independent of display filters. Requires
GOOBERS_CRED_GITHUB_PR_READ with pull-request read permission.
Forge pagination is not an atomic snapshot; unknown mergers stay unknown.
Exit codes: 0 = OK; 2 = usage, query, or output error.
~~~

**Examples**

~~~console
$ goobers telemetry merges
$ goobers telemetry merges --json
~~~

## `goobers telemetry prune`

remove terminal runs outside configured retention bounds

~~~text
Usage: goobers telemetry prune [--dry-run] [path]

Remove terminal run journals and all of their SQLite rollup rows when either
telemetry.retention.window or telemetry.retention.maxRuns is exceeded. Active
and paused runs are never removed. The configured 90d/500-run defaults apply
when a bound is omitted. This explicit command works even when automatic
retention is disabled. Exit codes: 0 = OK, 1 = prune error, 2 = usage/config error.
~~~

**Examples**

~~~console
$ goobers telemetry prune --dry-run
$ goobers telemetry prune
~~~

## `goobers telemetry prune-orphans`

report or delete old orphan and unfinished run directories

~~~text
Usage: goobers telemetry prune-orphans [--delete] [--min-age=D] [path]

Report directories without run.yaml from both published run roots and unpublished
creation staging roots after at least 24h of inactivity. The default is a dry-run
report; --delete opts into deletion. --min-age may raise but never lower
the 24h safety threshold. Valid run journals, recent or active directories, files,
and symlinks are always preserved.
Exit codes: 0 = OK, 1 = cleanup error, 2 = usage/config error.
~~~

**Examples**

~~~console
$ goobers telemetry prune-orphans
$ goobers telemetry prune-orphans --delete
~~~

## `goobers telemetry shadow`

compare Backprop shadow-mode findings with actual run outcomes

~~~text
Usage: goobers telemetry shadow [--json] [--gaggle=name] [--workflow=name] [--since=RFC3339] [--until=RFC3339] [path]

Compare what Backprop's active fault audit would have filed and recommended
from shadow-mode attribution with what actually happened to those runs.
Shadow runs come from workflows with backprop.mode: shadow and from
workflows observed through a gaggle's backprop.mode: shadow override. This
report is read-only: it records no filing, cooldown, or verification state,
and no gate, filing pass, or default portal view reads it. Exit codes:
0 = OK, 1 = query error, 2 = usage/config error.
~~~

**Examples**

~~~console
$ goobers telemetry shadow
$ goobers telemetry shadow --json --gaggle=goobers
~~~

## `goobers telemetry stats`

success rate and duration aggregates per workflow and stage

~~~text
Usage: goobers telemetry stats [--json] [--workflow=name] [--gaggle=name] [--branch=id] [--model=id] [--harness-version=version] [--group-by=branch|model|harness-version]... [--since=RFC3339] [--until=RFC3339] [--rebuild] [path]

Success rate and duration aggregates per workflow and stage, plus curation
actions and ready-pool health for unfiltered workflow views,
across every run (default path "."). Agent filters retain matching agentic
stage attempts; --branch filters stage/usage rows by journal branch id.
A run that used multiple grouped agent cohorts appears in each.
Exit codes: 0 = OK, 2 = usage/IO error.
~~~

**Examples**

~~~console
$ goobers telemetry stats
$ goobers telemetry stats --json
~~~

## `goobers telemetry test`

send one secret-safe Application Insights connectivity probe

~~~text
Usage: goobers telemetry test [--destination NAME] [--json] [--timeout DURATION] [path]

Resolve the configured connection-string reference and send one fixed,
identity-free connectivity record directly to Application Insights. The probe
bypasses disk replay: success means Azure acknowledged this request now. No
connection-string value is printed, logged, journaled, or persisted.

Exit codes: 0 = accepted, 1 = resolution/connection/rejection failure,
2 = usage or invalid configuration.
~~~

**Examples**

~~~console
$ goobers telemetry test ./instance
$ goobers telemetry test --json ./instance
~~~

## `goobers telemetry-query`

emit versioned candidate findings (a connector stage)

~~~text
Usage: goobers telemetry-query [--window <duration>] [--aggregate <name>]... [--learning-action <name>]... [--threshold <k=v>]... [--format candidate-findings|effective-version-efficacy|tutor-live-verification] [--gaggle <name>] [--workflow <name>] [path]

Query the instance telemetry rollup for threshold-crossing failure and gate
patterns. The built-in connector stage writes a versioned candidate-findings
artifact to GOOBERS_INPUT_resultFile when declared, or to stdout otherwise.
With no --aggregate, all supported aggregates are evaluated. --learning-action
filters learning-episode findings to governed action families. Threshold rates
are fractions from 0 through 1; count thresholds are positive integers.

--format effective-version-efficacy (requires --workflow) instead assesses
the workflow's most recent EffectiveVersion transition — the version-
segmented cohort key (workflow digest + goober digest + model + harness
version) from the Tutor v2 design — and emits a helped/regressed/no-change/
insufficient-data verdict. --format tutor-live-verification evaluates all
durable mandatory Tutor holdouts for the current gaggle from each PR's
merge time and first observed post-merge configuration transition. Exact
EffectiveVersion cohorts verify transitions and additions; a removal is
verified when the workflow is absent from the live reconciled config.

In a dispatched stage pod (GOOBERS_TELEMETRY_ENDPOINT + its bearer +
GOOBERS_GAGGLE) the query is answered by the daemon's bounded
defect-aggregate plane instead of a local rollup file. That plane serves
only --aggregate stage-failure-rate, error-signature, gate-noise,
credit-assignment and ci-check-failure with --format candidate-findings,
error signatures are normalized by the daemon before they cross, and the
read is contained to
the stage's own gaggle. Anything outside that — another --format, another
aggregate, --learning-action, a path argument, or a threshold governing an
unserved family — is refused rather than answered narrowly. Off the plane,
the resolved root must be a real goobers instance.

Exit codes: 0 = OK (including a clean no-work result), 1 = business error,
2 = usage/IO error.
~~~

**Examples**

~~~console
$ goobers telemetry-query --window 24h --format candidate-findings
~~~

## `goobers temporal`

operate Temporal payload services

~~~text
Usage: goobers temporal codec-server [flags] [path]

Serve Temporal Web UI payload decoding over TLS with the instance OIDC view role.
~~~

**Examples**

~~~console
$ goobers temporal codec-server --tls-cert server.pem --tls-key server-key.pem
~~~

## `goobers temporal codec-server`

serve authenticated Temporal payload decoding over TLS

~~~text
Usage: goobers temporal codec-server --tls-cert <pem> --tls-key <pem> [--listen 127.0.0.1:8444] [--allow-origin https://temporal.example.com] [path]

Requires temporal.payloadCodec.keyRef and api.auth.oidc. Every encode/decode POST requires an OIDC bearer token with view permission. Repeat --allow-origin for each exact Web UI origin. No anonymous mode.
~~~

**Examples**

~~~console
$ goobers temporal codec-server --tls-cert server.pem --tls-key server-key.pem
~~~

## `goobers trace`

show a run's journal events or review verdicts, follow a live run, or show transcripts

~~~text
Usage: goobers trace [--api=<url>] [--json] [--follow] [--summary | --verdicts] [--transcripts | --transcript=<stage>] <run-id> [path]

Show a run's journal events and, if the telemetry rollup has ingested it,
its trace spans. Use --transcripts to show all recorded agent transcripts,
or --transcript to select one stage. Use --summary for run metadata and
review verdicts, or --verdicts for verdicts alone. With --follow, stream a live run's
events until it finishes; --follow --transcripts streams safely redacted
checkpoints (up to one minute apart) and the canonical final transcript.
Use --after-seq=<seq> with transcript follow to resume after a journal record.
Final records replace their partial capture; --json emits JSON Lines.
Ordinary --json --follow emits event JSON Lines (default path
"."). Continuation traces include source/continuation links, resume target,
reused branch, injected input names, and historical repass accounting.
Remediation escalations include the typed outcome, attempted flag,
and attempted causes in the text summary and JSON `escalation.remediation`
object. Exit codes: 0 = OK, 1 = run/transcript not found, 2 = usage/IO
error, 130 = interrupted while following.
~~~

**Examples**

~~~console
$ goobers trace <run-id>
$ goobers trace --summary <run-id>
$ goobers trace --verdicts <run-id>
$ goobers trace --follow <run-id>
$ goobers trace --transcripts <run-id>
~~~

## `goobers up`

run the daemon (scheduler + runner + loopback HTTP API)

~~~text
Usage: goobers up [--quiet] [--diagnostics] [--notify[=all]] [--watch-config] [--drain-timeout duration] [--skip-preflight] [--recover-config-generation digest] [--cleanup-spans-only-runs] [--disable-read-model-reads] [path]

Run the daemon: the embedded scheduler (cron triggers + run conditions)
plus the local runner, loopback HTTP API, and configured GitHub webhook
listener (default path "."). Blocks
until interrupted (SIGINT/SIGTERM), then drains in-flight runs indefinitely
by default. --drain-timeout forces shutdown after a deadline; a repeated
signal always forces shutdown without prompting. Interrupted runs resume
from their last durable checkpoints on the next startup before
exiting. Exit codes: 0 = clean shutdown, 1 = daemon/API failure,
2 = usage/IO error.

After readiness and every 15 minutes, the daemon scans a bounded seven-day
window of recently merged GitHub Goobers pull requests and publishes
any missing or updated cost summary. This is a workflow-independent backstop; the
normal post-merge stage still publishes synchronously when Goobers merges.

Legacy spans-only run directories are reported as cleanup candidates
and preserved by default. --cleanup-spans-only-runs deletes them at
startup after reporting each candidate.

Startup validates the resolved instance config and refuses to run on
errors. --skip-preflight bypasses that refusal with a prominent warning.
--recover-config-generation selects and restores a retained applied catalog
by digest after strict verification. The live candidate stays rejected;
this does not overwrite source files or bypass retained permission checks.
--skip-preflight does not skip the harness admission preflight: a workflow whose agentic
stage needs a harness that fails its startup check is still refused, while
other workflows keep running. A check that failed only because the model
provider was rate limiting or unreachable is re-run with backoff, and the
workflow is admitted again once it passes.

A Git workflowSource continuously reconciles its tracked ref. Local Git
ref changes wake the loop immediately; periodic fetch-and-compare polling
is always active, and authenticated GitHub push deliveries wake it when
webhook.secret is configured. Invalid revisions are rejected with the
last-known-good definitions left running. Direct edits to the materialized
config directory are watched by default; --watch-config=false explicitly
disables that watcher. instance.yaml is loaded only at daemon startup and
is never hot-reloaded; changes to it, including retention: and
telemetry.retention:, require a daemon restart. Existing runs retain their
pinned definitions.

--diagnostics turns on deep, opt-in capture for hard hangs: any
deterministic stage still running past a couple of minutes gets a
periodic native process sample + process tree + open-fd (lsof)
snapshot recorded as a run artifact, and stage stdout/stderr are kept
un-truncated. Verbose and slightly heavier; leave off for normal runs.

--disable-read-model-reads is the design's §6.6 read-model rollback: it
forces every list request to scan the authoritative journals for this
run, bypassing both read.db and telemetry.db as run-candidate indexes.
This can be slow on a large history. A flag flip and a restart, not a
deploy — use it if the read-model list path is ever suspected of serving
wrong or incomplete results.

These five behavior controls are intentionally flag-only: --watch-config
controls the process-local definition watcher, --diagnostics is temporary
debug capture, --drain-timeout applies only after this process receives a
shutdown signal, --skip-preflight is an unsafe startup escape hatch, and
--disable-read-model-reads is an emergency rollback. Keeping them out of
instance.yaml prevents temporary operational overrides from becoming
durable policy. `goobers status --daemon` reports their effective values.
~~~

**Examples**

~~~console
$ goobers up
$ goobers up --quiet --notify=all
~~~

## `goobers update-behind-pr`

API-update a clean behind-base PR, else route to remediation (a workflow stage)

~~~text
Usage: goobers update-behind-pr [path]

Update one behind-base PR through GitHub's update-branch API when it
is mergeable, CI-clean, and carries no substantive findings. A behind
PR whose failing checks all failed on its base branch too, at its
merge-base or at a base commit since, is red because its base was, so
it is updated the same way. Other candidates are routed to full
remediation, including a PR carrying goobers:needs-remediation that has
human feedback no Goobers response has answered: this lane clears that
label, and the feedback needs the agentic path. So is a PR whose head
carries a finding an earlier review raised and no later review resolved
or rejected, even under a later pass: a current branch does not heal
it (#5890). A verdict ledger that cannot be read fails the stage.
Comments are classified
as pr-comment-watch classifies them, under the same identityMode
(dedicated or shared; default dedicated) and excludeAuthors inputs; set
them to pr-comment-watch's values. A run dispatched for one
pull request (goobers run --pr, or a pull_request webhook delivery)
selects that PR and no other; when the target is not selectable the
stage reports no-work naming the reason instead of falling back to
another PR. On Azure DevOps this API-only lane is not applicable (ADO
has no up-to-date policy to satisfy via API update): the stage makes
no provider call and always routes to full remediation, which
reselects a candidate itself. Exit codes: 0 = updated, routed,
not-applicable, or no-work; 1 = business error; 2 = usage/IO error.
~~~

**Examples**

~~~console
$ goobers update-behind-pr
~~~

## `goobers validate`

validate an instance or checked-in config source tree

~~~text
Usage: goobers validate [--json] [--github-annotations] [--check-harness] [--check-repos] [--check-dispatch-namespaces] [--source-tree [--instance <path>]] [--target local|cloud [--format text|json]] [--strict] [path]

Validate an instance's instance.yaml and config/ directory (default
path "."). Placement findings (RNR001/RNR003) are errors when
instance.yaml declares a runners: inventory that cannot satisfy some
stage, and warnings otherwise. --source-tree validates a checked-in
config source tree and the path itself as config/. With --instance, its
placement and capability solve uses that real instance document. Without
--instance, the solve uses instance.yaml.example, is advisory-only
(warnings, never errors), and the output states that limitation. --target cloud adds engine-only runtime eligibility findings; the default local target preserves local execution and exit behavior. With --target cloud, --format json emits the versioned whole-instance cutover-readiness report. --strict promotes config warnings to validation errors except DVL020, REF012, RNR006, WS001, CFG011, CFG012, CAP006, WF027, WF029, RUNTIME001, RUNTIME002, SAF001, SAF002, SAF003, SAF004, SAF005, SAF006, SAF007. Those strict-neutral compatibility/advisory findings are still printed and emitted by --json, but never change the exit code; automation may rely on this stable code set. --json emits a versioned findings envelope instead of human-readable output. --github-annotations additionally writes each finding to stderr as a
GitHub Actions ::error/::warning file annotation (#687), so a
config-repo PR check surfaces failures directly on the PR diff; composes with --json since stdout stays untouched. --check-harness additionally preflights every agent harness
referenced by a goober (GBO-011) — installed, signed in, actionable
guidance otherwise. --check-repos resolves each target repository's
token, verifies authenticated git access, and (GitHub only) warns when
a repository is larger than the checkout-size threshold. On Azure DevOps
it also reports the identity the credential authenticates as, fails when
that identity lacks Contribute, Contribute to pull requests or Create
branch, and warns on a missing Force push, a held policy bypass, a blocking
Prefix policy over refs/heads/, and backlog.doneStates state names the
Boards project does not have; these checks only read. It also probes
every credentials: capability override that replaces a repository token
against each gaggle's target repository, since an override applies to
every gaggle. --check-dispatch-namespaces additionally verifies, for each gaggle, that
its declared isolation.namespace exists and this kubeconfig's credentials
hold the RBAC grants mode-3 dispatch needs there (#4897) — the same check
the worker runs at startup, run here ahead of a rollout; silently skipped
with no usable cluster credentials, and always advisory (never affects
the exit code). Exit codes:
0 = valid, 1 = validation errors, 2 = usage/IO error.
~~~

**Examples**

~~~console
$ goobers validate
$ goobers validate --json
$ goobers validate --target cloud
$ goobers validate --target cloud --format json
$ goobers validate --check-harness --check-repos
$ goobers validate --source-tree --instance /etc/goobers/instance.yaml ./config-repo
~~~

## `goobers validate-plan`

validate a decomposition plan against its selector artifact and the live parent (a workflow stage)

~~~text
Usage: goobers validate-plan [path]

validate-plan is the decomposition workflow's `validate-plan` stage
(docs/design/decomposition-workflow.md §3.2/§4, DEC-2). It reads the
decomposition plan design-slices produced and the selection artifact
select-source produced, checks the plan's schema version, its binding to
the selector artifact, every child's shape, the dependency graph, and the
label allowlist, then re-fetches the live parent to detect whether it
changed since selection. It never mutates the provider.

Exit codes: 0 = the plan is valid, or invalid/conflicting (the result file
reports which — not a business error) / 1 = business error (provider/
credential/config/IO error) / 2 = usage error.
~~~

**Examples**

~~~console
$ goobers validate-plan
~~~

## `goobers version`

print build version, commit, and date (--json for structured output)

~~~text
Usage: goobers version [--json]
       goobers --version [--json]

Print the build version, commit, build date, Go toolchain, and platform.

Default output is a single human-readable line. --json emits a structured
object with keys: version, commit, date, goVersion, platform — the same
fields, machine-readable for scripts and support bundles.

Exit codes: 0 = OK, 2 = usage error.
~~~

**Examples**

~~~console
$ goobers --version
$ goobers version --json
~~~

## `goobers versions`

print the supported DSL, Go toolchain, and OS/arch matrix (--json for structured output)

~~~text
Usage: goobers versions [--json]

Print the version-support matrix this build of goobers declares: supported
DSL versions and lifecycle levels, the minimum Go toolchain, supported
OS/arch targets, and where the current host stands in that matrix.

The matrix is host-declared — a build-time constant, not a live probe — so it
answers "what does this binary claim to support?" for operators and support
bundles. Distinct from `goobers version`, which reports this build's own
version/commit/date.

Default output is human-readable. --json emits a structured object with keys:
minGoVersion, dslVersions[] (version, level, unsupportedAfter, replacement,
history[] (level, sinceVersion)),
platforms[] (os, arch, tier), and host — machine-readable for scripts.

Exit codes: 0 = OK, 2 = usage error.
~~~

**Examples**

~~~console
$ goobers versions
$ goobers versions --json
~~~

## `goobers work-items`

list pull requests and issues changed by Goobers

~~~text
Usage: goobers work-items [--provider=<name>] [--repository=<owner/name>] [--kind=<pr|issue>] [--id=<id>] [--limit=<n>] [--json] [--rebuild] [path]

List pull requests and issues changed by recorded provider mutations. Use
--id with --provider, --repository, and --kind to show one item.
Exit codes: 0 = OK, 2 = usage, query, or I/O error.
~~~

**Examples**

~~~console
$ goobers work-items
$ goobers work-items --kind=pr --json
$ goobers work-items --provider=github --kind=pr --id=4398
~~~

## `goobers workflow`

inspect workflows and validate child proposals

~~~text
Usage: goobers workflow <show | validate-child | child-admission | clusters> [flags]

Show a workflow DAG, validate a generated child proposal against its configured parent,
(Labs) review children held for human admission approval, or (Labs) cluster
workflows by structural shape or run behavior.

Workflow

A declarative, versioned step-machine describing triggers, stages, gates, retries, and run conditions.
~~~

## `goobers workflow child-admission`

Labs: review children held for human admission approval

~~~text
Usage: goobers workflow child-admission [--approve <child-id> | --reject <child-id>] [--actor <identity>] [--note <text>] [--json] [path]

Review generated child workflows held for human admission approval because
the parent's childWorkflows.requireHumanApprovalForOutOfDistribution policy
(Labs) found them outside every cluster of the frozen model. A held child keeps
durable custody but is never dispatched until approved.

Without --approve or --reject, list pending children with their pinned novelty
evidence. --approve releases the child to ordinary dispatch and journals the
approval in its lineage; --reject settles it as a failed child result that the
parent observes. Decisions are durable and immutable; repeating one is a no-op.
--actor defaults to the invoking user: GITHUB_ACTOR, USER or USERNAME, then the
OS account. The actor is self-asserted, matching the trusted-local model:
anyone who can open the instance's local queue can decide, and the actor is
recorded for audit, not authenticated. Operates on the instance's local queue
(default path ".").

Exit codes: 0 = listed or decided, 1 = decision refused, 2 = usage/IO error.
~~~

**Examples**

~~~console
$ goobers workflow child-admission
$ goobers workflow child-admission --approve child-0123 --note "reviewed shape"
$ goobers workflow child-admission --reject child-0123 --json
~~~

## `goobers workflow clusters`

Labs: cluster workflows by structural shape or run behavior

~~~text
Usage: goobers workflow clusters [--features structural|behavior] [--cohort <label>] [--fitness] [--since <duration>] [--max-runs <n>] [--min-samples <n>] [--min-cluster-size <n>] [--seed <n>] [--stratify gaggle|cohort|template|model|harness|skills|tools] [--ablation] [--json] [path]
       goobers workflow clusters --snapshot [--features structural|behavior] [--instance-id <id>] [--salt <s>] [path]
       goobers workflow clusters --fleet <dir> [--min-cluster-size <n>] [--seed <n>] [--json]
       goobers workflow clusters --proposals [--gaggle <name>] [--max-runs <n>] --json [path]
       goobers workflow clusters --templates <evidence.json> --cluster-model <model.json> [--json]

Labs (experimental, advisory). Cluster the instance's workflows with HDBSCAN
and report each cluster's medoid, members, stability, and distinguishing
features. Points that fit no dense group are reported as noise.

--proposals emits the same read contract as the Portal's primary child
workflow pattern map. Retained proposals are clustered independently per
gaggle and include only identifiers, digests, structural features, pinned
novelty, outcomes, EffectiveVersions, and parent/child journal lineage.
Proposal and prompt text are never emitted. --gaggle selects one partition.

--features structural (default) clusters configured workflows by structural
shape (node kinds, gates, retries, parallelism, graph topology).

--features behavior clusters what runs actually did: it reads terminal run
journals (agent-authored child runs included), derives a behavior
descriptor per run (stage-visit patterns, attempts and retries, gate,
escalation and human hits, fan-out, child spawns and dispositions, usage,
duration, outcome, near misses), and clusters one point per workflow
EffectiveVersion cohort from each feature's mean and p90. Runs without a
defined EffectiveVersion are excluded. --since keeps runs started within
that Go duration, --max-runs bounds the journals read (newest first), and
cohorts with fewer than --min-samples runs are dropped.

Node names, stage names, and goal text never contribute. Structural and
behavior features are never mixed in one model. --cohort limits structural
clustering to one privacy-safe task cohort. --stratify tests whether
clusters merely track gaggle, task-cohort, shipped-template, model, harness,
skill-set, or tool-set boundaries (a confound). Undefined provenance is excluded and
counted; that check is observational, not gym-controlled. Nothing is
modified (default path ".").

Template provenance fingerprints the workflow templates embedded in this
build: reference workflows, config examples, and the starter, demo,
quickstart, and scaffold workflows. A workflow is template-derived only
when it lies within 0.35 structural distance of a shipped template. The
metadata.annotations["goobers.dev/template-provenance"] written by init and
scaffolding is reported as declared provenance; it names the attributed
template while the workflow is still within 0.35 of it, and otherwise the
nearest shipped template is shown. Cluster medoids farther than 0.35 from
every shipped template are reported as convergence beyond templates, and
--stratify template groups derived workflows by template and the rest as
"beyond-templates". Provenance is reported even when too few
workflows are configured to cluster. Bare --json stays the frozen model
that --cluster-model reads; JSON carries the template report alongside
any other requested report (for example --stratify template --json).

--fitness joins retained terminal runs to the current structural clusters
by workflow digest and reports sample size, success with a 95% Wilson
interval, wall time, cost, human-gate, escalation, and retry/loop rates.
Clusters with fewer than 5 runs are marked insufficient and are never
ranked. --since limits the retained runs included.

Task cohorts use metadata.labels["goobers.dev/task-class"] when explicitly
set. Otherwise an auto:<digest> label is derived only from trigger types,
work-item kinds, the declared policy-action side-effect set, and repo:*
capabilities. Workflow and stage names, goals, selectors, schedules, signals,
and webhook payload text are excluded, making derivation deterministic and
rename-invariant. Behavior summaries read the labels a run pinned at start;
runs that predate the pin use the auto label. --stratify cohort requires
structural features and cannot be combined with --cohort.

--ablation refits after dropping each feature (the WL histogram is one
group), reports stability and assignment change, and flags dominant
features. Populations through 2,000 points are exact; larger populations
use a deterministic 1,000-point HDBSCAN sample and radius assignment.

Fleet convergence: --snapshot prints this instance's feature vectors as a
fleet snapshot (JSON) with no workflow, gaggle, goober, or goal text;
workflows become salted keys and goober names salted hashes. The instance
ID and salt default to the fleet association (salt = fleet ID), so every
instance in a fleet hashes alike. --fleet <dir> pools the *.json snapshots
in dir and clusters distinct workflow shapes across instances: a shape
cloned onto many instances counts once, only the most common feature
version is clustered (others are listed as excluded), each instance is
scored aligned/private/outlier, and clusters are tested for an instance
confound.

Reusable templates: --templates <evidence.json> reads a JSON array of
joined child-proposal evidence (proposalId, proposalDigest, runId,
parentRunId, repository, taskCohort, succeeded, findings, parameters) and
--cluster-model a frozen structural model whose point IDs are those
proposal IDs. It reports each stable cluster that clears the evidence bar
(stability, parent-run and repository support, no policy or safety
findings, outcomes no worse than comparable alternatives per task cohort,
a parameterized medoid) as a review-required config change request for
the child-authoring catalog, and lists why every other cluster was
suppressed. Advisory only: nothing is written or registered.
~~~

**Examples**

~~~console
$ goobers workflow clusters
$ goobers workflow clusters --min-cluster-size 4 --json
$ goobers workflow clusters --cohort review
$ goobers workflow clusters --stratify cohort
$ goobers workflow clusters --features behavior --since 720h --json
$ goobers workflow clusters --fitness --since 720h
$ goobers workflow clusters --snapshot > snapshots/$(hostname).json
$ goobers workflow clusters --fleet snapshots
$ goobers workflow clusters --templates evidence.json --cluster-model model.json
~~~

## `goobers workflow show`

show a workflow as a text DAG

~~~text
Usage: goobers workflow show [--dot] <name> [path]

Load the named workflow from the instance config and show its stages,
kinds, and transition targets as a text DAG or Graphviz DOT
(default path ".").
~~~

**Examples**

~~~console
$ goobers workflow show default-implement
$ goobers workflow show default-implement --dot
~~~

## `goobers workflow validate-child`

validate a child proposal against its configured parent

~~~text
Usage: goobers workflow validate-child --gaggle <name> --parent <workflow> --stage <stage> [--backend runner|engine] [--cluster-model <model.json>] [--json] <proposal.yaml> [path]

Validate one generated child Workflow against an opted-in parent stage in
the instance's current active config/ tree (default path "."). The parent
supplies policy; child grants are also bounded by the parent's stage capabilities.
The proposal must pin DSL 3.1 and declare only a plain manual trigger.

This is advisory current-config validation, not durable run admission. It
does not start or queue work, resolve credentials, invoke a model, or refresh
workflowSource. --backend selects the validation target (default runner).
Config digests identify declarative validation inputs, not an execution archive.
--cluster-model (Labs) adds advisory novelty evidence against a frozen model
from 'goobers workflow clusters --json'; it never changes validity or exit code.
--json emits child-workflow-validation/v1 diagnostics and digests.
Exit codes: 0 = valid, 1 = invalid proposal/configuration, 2 = usage/IO error.
~~~

**Examples**

~~~console
$ goobers workflow validate-child --gaggle example --parent implementation --stage plan --json child.yaml
~~~

## `goobers workflow-gym`

validate, replay, compare, evaluate, or hand off Workflow Gym evidence

~~~text
Usage: goobers workflow-gym <validate|list|replay|tournament|evaluate|promotion-validate> <args>

Validate or list a file-backed Workflow Gym benchmark dataset. The path
may name one JSON/YAML task manifest or a directory of manifests. Replay
runs one task against historical fixture and journal inputs, entirely offline.
Tournament compares candidate result manifests over one identical task roster.
Evaluate applies confidence and regression gates to tournament JSON output.
Promotion-validate checks promotion evidence against Workflow CD policy without
mutating production and emits an auditable validation receipt.
~~~

**Examples**

~~~console
$ goobers workflow-gym validate ./benchmark-tasks
$ goobers workflow-gym list ./benchmark-tasks
$ goobers workflow-gym replay ./task.yaml ./provider.json ./journal
$ goobers workflow-gym tournament ./tasks ./authoritative.yaml ./candidate.yaml
$ goobers workflow-gym evaluate ./tasks ./tournament.json
$ goobers workflow-gym promotion-validate ./evidence.yaml ./policy.yaml
~~~

## `goobers workflow-gym evaluate`

gate and rank paired tournament results

~~~text
Usage: goobers workflow-gym evaluate [--min-samples N] [--regression-threshold RATE]
       <dataset> <tournament-report>

Evaluate paired tournament JSON with per-slice sample floors, 95% confidence
intervals, a pass-rate regression threshold, and a Pareto leaderboard. Train
and eval tasks determine the gate and ranking; holdout results are reported but
never used for selection. Missing candidate results never count as measured
evidence. The command writes a machine-readable JSON report to stdout.

Options:
  --min-samples N              Required samples in each selection slice (default 10)
  --regression-threshold RATE  Tolerated pass-rate regression from 0 to 1 (default 0.05)

Exit codes: 0 = pass, 1 = fail (regression meets the threshold), 2 = usage
error, 3 = inconclusive (insufficient or missing evidence), 4 = input or
processing error (unreadable or inconsistent dataset or tournament report).
~~~

**Examples**

~~~console
$ goobers workflow-gym evaluate --min-samples 20 --regression-threshold 0.05 ./tasks ./tournament.json
~~~

## `goobers workflow-gym list`

list a file-backed benchmark dataset

~~~text
Usage: goobers workflow-gym list <path>

Validate a Workflow Gym dataset, print its version, deterministic digest,
and task count, then list tasks in stable task ID order.
~~~

**Examples**

~~~console
$ goobers workflow-gym list ./benchmark-tasks
~~~

## `goobers workflow-gym promotion-validate`

validate promotion evidence for Workflow CD

~~~text
Usage: goobers workflow-gym promotion-validate <evidence> <policy>

Validate a WorkflowGymPromotionEvidence JSON/YAML artifact against the current
WorkflowGymPromotionPolicy. Each benchmark, shadow, or holdout slot names its
stage, an evaluate JSON report path (relative to the evidence file), and that
report's canonical artifactDigest; verdicts and samples come from the report.
Validation is read-only and writes a WorkflowGymPromotionValidation receipt
with verdict, reasons, and digests to stdout, on rejection as well as success.

Exit codes: 0 = pass, 1 = fail (regressed, mismatched, stale, or reused
evidence), 2 = usage error, 3 = inconclusive (missing required evidence or too
few samples), 4 = input error (unreadable or malformed evidence, policy, or report).
~~~

**Examples**

~~~console
$ goobers workflow-gym promotion-validate ./evidence.yaml ./policy.yaml
~~~

## `goobers workflow-gym replay`

replay a historical benchmark task offline

~~~text
Usage: goobers workflow-gym replay <task-manifest> <provider-fixture> <journal-dir>

Replay one historical task twice through the offline benchmark harness and
write its deterministic replay manifest as JSON. The replay reads the
fixture's work item and re-issues the journal's recorded mutations through
the side-effect sandbox; the manifest lists only effects the sandbox
observed, as deterministic, virtualized, or unavailable.
~~~

**Examples**

~~~console
$ goobers workflow-gym replay ./task.yaml ./provider.json ./journal
~~~

## `goobers workflow-gym tournament`

compare candidates over an identical benchmark task suite

~~~text
Usage: goobers workflow-gym tournament <dataset> <authoritative> <candidate> [candidate...]

Compare authoritative and candidate EffectiveVersion/genome result manifests
over exactly the same task IDs and write a deterministic paired report as JSON.
Each WorkflowGymCandidate JSON/YAML manifest supplies datasetDigest (must match
the loaded dataset), identity.effectiveVersion, identity.genomeDigest, and a
non-empty list of task results with evaluatorVersion (must match the task),
status, costUsd, durationMs, and failureClass. The authoritative manifest must
cover every task; omitted candidate results are recorded as failures.
~~~

**Examples**

~~~console
$ goobers workflow-gym tournament ./tasks ./authoritative.yaml ./candidate.yaml
~~~

## `goobers workflow-gym validate`

validate a file-backed benchmark dataset

~~~text
Usage: goobers workflow-gym validate <path>

Validate a Workflow Gym dataset and print its version, deterministic
digest, and task count.
~~~

**Examples**

~~~console
$ goobers workflow-gym validate ./benchmark-tasks
~~~

## `goobers workspace`

explicitly recover pinned repository workspaces

~~~text
Usage: goobers workspace reset <repo> [path]

Explicitly recover a configured pinned workspace. Reset refuses a live
lease, terminates lingering build processes, deletes the workspace, and
performs a full checkout at the same stable path. It never runs
automatically. Default instance path ".".
~~~

**Examples**

~~~console
$ goobers workspace reset my-repo
~~~

## `goobers workspace reset`

tear down and re-materialize a pinned repository workspace

~~~text
Usage: goobers workspace reset <repo> [path]

Tear down and re-materialize the pinned workspace for <repo>. The repo may
be selected by name, owner/name, or (for ADO) owner/project/name. A live
run lease makes the command fail without changing the workspace.
Exit codes: 0 = reset complete, 1 = reset refused/failed, 2 = usage error.
~~~

**Examples**

~~~console
$ goobers workspace reset my-repo
$ goobers workspace reset acme/my-repo ./instance
~~~
