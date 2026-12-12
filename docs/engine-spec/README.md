# A portable software factory

**Review draft · 11 December 2026** · Behavioral baseline `eabec8486`. This document and its test vectors are the complete design handoff. It describes public behavior and formats. It places no constraint on source structure, programming language, storage technology or code sharing.

**Summary.** Give a team one reviewable description of how work gets selected, done, checked and handed back. Move that description between a laptop and a worker pool without changing what constitutes success, who can approve, what can be written or how to recover. An operator must be able to answer “Why did it do that, what changed, and is it safe to retry?” even after a crash. A useful first demonstration takes one synthetic issue to a reviewed draft PR, survives a lost response, then explains why a second issue stopped.

[Portable contract](#2-portable-contract) · [Runner choices](#4-runner-choices) · [Format comparison](#5-open-factory-and-goobers) · [Compatibility](#6-goobers-compatibility-profile) · [Local](#7-local-runner-profile) · [Cloud](#8-cloud-runner-profile) · [Acceptance suite](#9-black-box-acceptance-suite)

**Authoring candidate.** Warp's [Open Factory Spec v0.1](https://github.com/warpdotdev/open-factory-spec/blob/a2e08ab586c0c962b19a74cec89781c8bd6f88fa/SPEC.md) on GitHub for new factories, with a reader for existing Goobers definitions. Section 5 identifies where additional execution guarantees are needed.

**Comparison scope.** Score two independent candidates against the same 43 scenarios. V1 is a slimmer evolution of Goobers. V2 is a clean-room rethink using Open Factory. The design alternatives in §4 are background for interpreting the results. No deployment is active. Restore and cutover scenarios are synthetic qualification tests only.

## 1. Product boundary

A solo developer runs one job and examines the result. A workflow author connects tools, worker roles and review decisions, then tests every route without production credentials. A maintainer chooses eligible work, acceptable evidence, spending limits and who may publish. An operator runs many such teams, diagnoses waits, pauses intake and recovers interrupted work. A client or dashboard needs the same facts and controls as the operator. Repository and backlog services can differ.

A **factory** defines a scope of work, roles, graph and entry conditions. A **run** is one admitted execution of a pinned definition. A **visit** is one arrival at a state, including a return for repairs. An **attempt** is one execution within a visit. An **effect** changes something outside a disposable workspace. A **receipt** proves what the service accepted. A request, a run and an effect can each have different lifetimes.

The smallest useful factory can run a single check against supplied data. The representative engineering flow selects one eligible issue, acquires ownership, prepares context, makes a change, reviews the actual change, runs deterministic checks, repairs within limits, publishes a branch and PR if authorized, observes provider CI and reports the outcome. A separately authorized workflow may land the reviewed head. Triage, investigation, documentation, maintenance and read-only report graphs are equally valid. Avoid requirements for an issue, checkout, model, PR or cloud account when the work uses none.

**How to read the requirements.** Section 2 defines the common contract. Sections 3–4 give design recommendations. Where a specialized ability is named (for example publishing, fan-out or generated children), an implementation must advertise support before accepting a graph that needs it. Unsupported requirements block execution with a location and remedy. A limited runner can pass the common tests and report missing profiles. It cannot claim replacement of any workflow that requires them. Sections 5–8 cover format choices, compatibility and runner profiles. Section 9 gives the acceptance rules. “Proposed” identifies improvements or choices beyond the baseline. Product names and filenames below denote external inputs, outputs and commands only.

## 2. Portable contract

### 2.1 Define, inspect, apply

- Accept an explicit format and version. Read one consistent generation, including referenced instructions, prompts, schemas, skills and execution settings. Report duplicate keys, invalid types, unknown required features, unsupported versions and unresolved or escaping references. Include source location, affected role/state, stable reason and corrective action. Return all independent errors together. Validation and planning require no model invocation, repository mutation, admission or secret value. Distinguish an unchecked prerequisite from a verified one.
- Show effective defaults and their origins. Separate authoring validity, eligibility on a particular target and transient readiness. A structurally valid graph can be unplaceable. Show the exact missing tool, grant, resource or policy and affected state. A dry run shows which external actions are possible and what would authorize them. Runtime-only facts remain unknown until observed.
- Apply a complete validated revision atomically. Rejected updates leave the previous good revision active and visible. A first invalid generation admits nothing. Pin accepted work to immutable definition, role and input identities. A reload affects new requests. Recheck present authority, target, enablement and runner eligibility before execution. A revoked permission blocks its use even in a pinned run. Never substitute the latest prompt, different repository or broader credential for an unavailable pin.
- Isolate factory identities, repositories, workspaces, secret references, quotas, journals and controls. Identical short names in different scopes require qualification. Shared resources such as the same issue need an explicit ownership scope.

### 2.2 Engineer the graph

The graph has named states, an entry in each executable scope and labeled edges. A state can perform deterministic work, invoke a role, evaluate evidence, wait for a decision, dispatch a group or collect results. Preserve the difference between an execution edge, an input dependency, a repository revision and authority. A data reference never schedules a producer. A role name never grants access.

1. Resolve every reachable target and every allowed outcome, including failure and timeout. Reject duplicate identities, illegal branch entry/exit, impossible joins and missing required outcomes. Report disconnected work according to the source format's entry rules. Every executable entry needs a route to settlement. Permit repair loops with an effective finite bound. Reject unbounded execution or require an explicit bound before admission.
2. Offer a stable, read-only graph view with entry, state IDs, types, owners, edges, labels, scope boundaries, terminal meanings and definition identity. Show required inputs, likely writes, waits, placement and limits per state. Preserve authored order where it determines meaning. Display a return edge as a loop. A visual editor, if supplied, must preserve all fields through a no-op round trip.
3. Check that required data exists on every applicable path when statically knowable. Show a failing path, for example “review → repair → publish lacks head”. A conditional input needs an explicit absence rule. Check dynamic values before dispatch. Refuse stale outputs from an earlier attempt when the selected newer attempt lacks a value.
4. **Proposed authoring test.** Given sample inputs and scripted role decisions, expose a trace of selected and untaken routes with reasons, evidence, cost limits and prospective effects. Changing only the reviewer decision should change the relevant route without rewriting the graph. No real effect is allowed in simulation. Diff revisions by changed behavior, including added authority, dropped checks and lost failure paths.
5. The format determines who selects an edge. Coded predicates compare declared values. A semantic condition is a worker judgment recorded with its inputs and choice. A human gate accepts only authorized answers. None may waive an independent required policy check. On ambiguous, absent or malformed answers stop with an actionable reason. Never manufacture a pass.

### 2.3 Accept and schedule work

- Support manual starts. Continuous runners also accept scheduled, eligibility-driven, named signal and authenticated event starts. Distinguish wake-up from a claim. Refresh authoritative item, PR and revision state before acting. An exact target remains exact even if no longer eligible.
- Bind a submission key to scope, authenticated caller, request meaning and captured generation. Exact replay returns the same receipt and any resulting run identity. Changed input or caller under the key conflicts. Persist acceptance before acknowledging. Keep that identity across reply loss, restarts and queue delays. Pending, dispatch uncertain, dispatched and rejected must be distinguishable. Only evidence of an actual start confirms dispatch. Expiry of an unstarted request cannot cancel a running job. A timed-out client cannot infer cancellation.
- Evaluate capacity, pause/disable, placement, credential readiness, provider quota, cost and cadence separately. Return a concrete wait or refusal reason and next useful action. Reconsider temporary holds without starving unrelated eligible work. No budget debit for replay, rejected requests or a handoff of an already running attempt. A paused intake must not kill existing runs. A full intake pause must cover every source, including refill. A trigger-specific switch affects only that source.
- For exclusive work, scope a renewable claim by provider, canonical project, item kind and ID, across all competing consumers. Identify the holder, expiry and ownership generation. A losing claimant skips or waits before doing work. A stale holder can neither publish nor release a successor's claim. A visible label alone proves nothing. Reconcile uncertain acquisition before acting. Preserve custody while cleanup is uncertain. Release on terminal settlement and recover abandoned claims after expiry. Shared mode requires confirmation from every required authority, including remote ownership.
- A genuinely empty selection completes successfully as **no work**. A retry that finds nothing more to do must still route verified changes from its interrupted attempt through all remaining checks. Provider failure, unavailable evidence and permission denial are separate outcomes. Bound repeat failures for the same item and reason, expose retry history, park unresolved work with reasons and allow deliberate recovery. Respect blockers and dependent work. A circular dependency needs human attention.

### 2.4 Execute and exchange evidence

- Run a deterministic command or an explicitly selected worker with a goal, resolved inputs, declared authority, workspace and deadline. Separate business failure, infrastructure failure, timeout, cancellation, blocked work and successful empty selection. A process exit, structured result and required evidence must agree. Treat conversational promises as unverified. Persist the attempt and the inputs that determined its outcome.
- Keep small scalar bindings distinct from immutable rich artifacts and committed repository revisions. Every reference identifies scope, producer, visit/attempt, content identity and provenance. Verify bytes before consumption. Reject absent, altered, over-limit or inaccessible required data. Allow bounded inspection of large data. Exclude unrelated outputs, private reviewer inputs and transcripts from normal downstream context.
- Use the least authority permitted by deployment, factory, role and state. Distinguish a tool being present, an operation being allowed and a credential being available. Check provenance, destination and policy before exposing credentials or provisioning privileged work. Limit credentials to the chosen operation and lifetime. Keep raw secrets out of definition files, prompts, diagnostic values, artifacts, URLs, logs and exports. Report unachievable isolation. A disposable directory alone does not establish a security boundary.
- A workspace can be empty, a read-only revision, or an isolated writable checkout. Pin base and branch identity. Only declared, verified changes pass between stages. Preserve the exact reviewed revision across machines. A changed head or material base invalidates affected evidence. Keep recoverable work on interruption and distinguish it from published work.
- Apply a finite per-attempt deadline, retry eligibility and total attempt limit. A retry starts a new attempt. A worker replacement observing the same live attempt keeps its original deadline and accounting. A policy repair is a new visit with findings and a separate budget. A poll checks external progress. Neither polls nor transient retries spend repair allowance. Bound all three and cap overall visits/time. Record the source of the controlling limit and what remains. Expose measured usage separately from estimates and unknown amounts.
- Parallel branches have stable identities, isolated inputs/workspaces and a width limit. Settle each once. Report complete, failed, timed-out, skipped, cancelled and missing-output arms distinctly. A join consumes only that visit's results in a stable order and runs once when policy permits. Freeze any dynamic selection before dispatch. Recovery uses the recorded selection and settled results. Never infer success from the fastest branch.
- A delegated child has a stable parent visit, explicit limits and a subset of allowed authority. Generated graphs are proposals subject to the same validation, placement, approval and budgets. Wait durably, enforce child limits, propagate cancellation, and bind the returned outcome to the requested child. Do not silently publish or import child workspace changes.

### 2.5 Decide, publish and recover

- Keep gate outcomes distinct from run outcomes. A negative result can route to repair. A failed required step cannot reach success merely by falling off the graph. Require independent review where configured. Associate evidence with exact candidate and base identities, unresolved findings and policy version. Reject stale, empty or materially unchanged repair evidence when change was required.
- A human wait records the exact gate occurrence, question, allowed answers and eligible approvers. Release execution capacity while waiting, preserve custody, survive restart, and show the pending action. Accept one authorized decision for that occurrence. Audit actor, decision, time, reason, override and resulting route. Require separate authority and rationale for override. A denial, expiry, escalation and a still-pending question must be distinguishable.
- Before a write, confirm current scope, ownership, authorization, target revision, required checks and any applicable human decision. Persist enough intent and evidence to distinguish an unapplied effect from an applied one after a lost response. Reconcile by stable effect identity or provider evidence. If still uncertain, stop for reconciliation. Never promise exactly-once delivery from an arbitrary external service. A retry must not duplicate a PR, comment, merge, notification or charge.
- Cancellation is idempotent. Stop admitting new work, account for live children and attempts, reconcile any in-flight writes and issue a single final outcome. Retain prior effects and their evidence. An interrupted run resumes from verified history or visibly requires intervention. A deliberate rerun or continuation preserves previous attempts, the initiating actor and its lineage. Terminal history cannot be rewritten to imply success.
- Keep a durable, ordered history of acceptance, admission, claims, pins, attempts, selected routes, evidence, decisions, waits, external receipts, errors and settlement. A status query, event subscription and historical trace must agree at the same sequence. Expose lag honestly. Support bounded reads and resume from a cursor. Report elapsed time, retries, cost, failure class and next operator action. Monitoring outages cannot erase evidence or turn a refusal into success. Missing authoritative evidence blocks dependent actions.

## 3. What belongs in the product

| Keep as an observable guarantee | Simplify or move out of the common engine | Reason |
| --- | --- | --- |
| A complete small job, readable plan, graph, trace and next action | Give a new author one entry file, one validate/plan operation and one run operation. Let a target supply deployment defaults. | A laptop check should require zero infrastructure setup or unused declarations. |
| Explicit grants, restricted execution and reliable handoffs | Infer only unambiguous data and revision edges and display them before apply. Ask for an explicit source at a merge of alternatives. | Repeating a key through every hop is fragile. Guessing a writer is unsafe. |
| Stable outcome and evidence semantics | Allow ordinary commands and registered provider operations with declared inputs, outputs, failure classes, effects and replay behavior. Remove placeholder commands and hard-coded workflow names from new authoring. | A different stack or forge should be able to supply checks without changing orchestration. |
| Checked, bounded graph execution | One effective definition of each limit with visible precedence. Separate infrastructure retry, repair, polling and human retry in the trace. | A generic “retry” can spend a policy budget or duplicate a write. |
| Scheduling and safe pausing | Make refill explicit for new work. Provide one intake pause that includes timers, events and refill. Keep individual trigger switches for compatibility. | Disabling a timer alone can leave autonomous work running. |
| Durable history, receipts, recovery and export | Allow replaceable storage, indexing, notification and telemetry products. Keep UI theming, installers, experiments, scoring, tuning and fleet analytics outside the run outcome. | Presentation, model quality evaluation and infrastructure changes should not change a decision. |
| Versioned compatibility | Avoid a new mandatory DSL per execution target, automatic policy upgrades and silent local fallback. Keep legacy spellings at the import boundary. | Moving execution should not force permission changes or graph edits. |

**Proposed usability bar.** From an empty temporary location, reach an explained offline success in two user operations, without a token, service setup or manual edits. A single missing binding must be diagnosable from one validation result or one run trace. Moving a supported factory to another compatible target changes only target bindings. Measure the same three tasks on both products, tracking time, edits, commands and failed attempts. “10× simpler” is an aspiration until measured.

## 4. Runner choices

These are design alternatives for interpreting the comparison. They do not constrain how a conforming runner is implemented.

| Choice | Simplicity and effort | Reliability and portability | Migration |
| --- | --- | --- | --- |
| **A · One engine, pluggable local and cloud runners** | One authoring experience and one interpretation of policy. Moderate initial work defining which execution abilities are truly portable. | Best chance of identical routing, waits, grants and evidence. Risk of hiding real host differences or leaking cloud dependencies into local use. Test each target independently. | One compatibility path. Keep unattended local users working and qualify workflows for cloud individually. |
| **B · Independent implementations, zero shared code** | One small local Open Factory runner and one cloud-native runner using, for example, Temporal and AKS. Cloud tooling may have only reduced local support. Each can be simple in isolation. Highest total effort for validation, interoperability and fixes. | Independent failure modes and release cycles. Higher risk of disagreement on replay, authority, semantic conditions and approvals. Share only public contracts, data vectors and expected observations. Each build supplies its own adapter. | Qualify conversion and recovery twice. A portable file moves between them. A live execution stays with its owner unless transfer is separately proven. |
| **C · Cloud-first execution, local authoring and rehearsal** | One durable production target plus a small offline validator, simulator and optionally a single-job runner. Least work if unattended local use is explicitly dropped. | Fewer production paths. A simulated success gives no evidence of failover, isolation or actual remote placement. Users depend on access to the execution service. | Keep existing unattended local instances on their current runner until replaced. This is a narrower product promise. |

**Comparison guidance.** A favors a common execution contract when full local replacement matters. B explores independent implementations and C deliberately reduces local support. For the V1/V2 comparison, record which capabilities each actually offers. Prove one complete job locally, then the same job on an isolated multi-worker test target with induced failures. Compare the same blind inputs and observed outcomes before choosing a direction.

## 5. Open Factory and Goobers

### 5.1 Public authoring reference

**Warp — [Open Factory Spec (v0.1)](https://github.com/warpdotdev/open-factory-spec/blob/a2e08ab586c0c962b19a74cec89781c8bd6f88fa/SPEC.md)** and the corresponding [JSON Schemas, draft 2020-12](https://github.com/warpdotdev/open-factory-spec/tree/a2e08ab586c0c962b19a74cec89781c8bd6f88fa/schemas). Its file version is the string `"0.1"`. [Warp's hosted Factory definition as code](https://docs.warp.dev/factories/factory-as-code/) documents `v1alpha1` and the compatible alias `v1alpha2` for that service. Do not substitute those identifiers for the open version.

### 5.2 Crosswalk and limits

| Portable concern | Goobers | Open Factory 0.1 |
| --- | --- | --- |
| Scope and roles | Instance, gaggle, project/backlog, Goober and instructions | Factory repositories, defaults, workers, skills, one foreman |
| Triggers | Manual, schedules, backlog, signals and webhooks | Automations aimed at a worker or blueprint stage, UTC schedules and webhook declarations |
| Graph | Tasks, coded and reviewer gates, human decisions, explicit repair loops, parallel joins and maps | Optional blueprint with nested scopes, prompts, ordered semantic routes and human questions |
| Execution | Harness, model, workspace, grants, policy actions, resource floor | Worker settings, runner references, repositories, named secrets, MCP and network policy |
| Results and writes | Scalar bindings, versioned verdicts, artifacts, revision handoff, separately authorized mutations | Prose inputs/outputs and gate answers. Require an explicit contract for machine-checked data and writes. |
| Reliability | Leases, pinning, protected handoffs, repair budgets, deduplication, intervention, journal and recovery | File validity, delegation and routing leave these operational guarantees to the runtime |

**Open Factory interpretation.** Read one UTF-8 `factory.yaml` with `schemaVersion`, `name`, `repositories` and `workerDefaults`. Choose exactly one default `model` or `harness`. Each `workers/<id>/worker.md` carries fenced YAML and raw instructions. The path identifies the worker. Require exactly one `workerRole: foreman`. Check repository and runner references, disambiguate multiple forges, respect deferred repositories and include required ones. Local worker skills win over shared skills. Accept namespaced `x-` extensions where allowed. Report unrecognized required behavior before execution.

Apply defaults, worker settings, then permitted automation overrides. Secret lists and MCP maps replace inherited collections, including explicit clearing. Required repositories add together. Preserve nullable inheritance versus explicit clearing of reasoning/auth settings. An empty network policy denies non-platform egress. An absent policy may allow egress in the source format. Report a target policy conflict rather than relaxing isolation. Never load secret material from the factory.

In a blueprint the foreman owns the root. Each scope starts at a sibling stage. A leaf has a prompt or contained prompt file. A group has its own start and stages. Names are unique across scopes and exclude slash, `start`, `end` and `foreman`. Edges stay among siblings or finish the scope at `end`. Entry cannot be `end`. Every scope must be able to finish. Retain disconnected stages that may have direct entries. Honor inline execution for the same worker and child dispatch for another. Refuse cyclic worker containment, a nested foreman or `spawnableBy` with a blueprint. Without a blueprint, an omitted `spawnableBy` permits only the foreman to spawn the worker. An empty list permits no sibling. Otherwise honor exactly the declared workers. Evaluate conditional choices in order and record the worker's judgments. Process human gates in order and validate replies.

An automation must have triggers. An omitted target means the foreman. For an explicit target choose either a worker or a blueprint stage. For a stage target forbid per-run execution overrides. Within a trigger all declared filters must match (logical AND). Omitted filter keys are wildcards. Keep optional scoring and benchmark resources distinct from admission. See [resource defaults and trigger rules](https://github.com/warpdotdev/open-factory-spec/blob/a2e08ab586c0c962b19a74cec89781c8bd6f88fa/SPEC.md#L65-L136) and [open blueprint semantics](https://github.com/warpdotdev/open-factory-spec/blob/a2e08ab586c0c962b19a74cec89781c8bd6f88fa/docs/blueprints.md).

### 5.3 Authoring decision

| Option | Benefit | Cost and compatibility |
| --- | --- | --- |
| Keep Goobers YAML as primary | Highest fidelity for existing jobs, explicit edges and evidence | Heavy setup, duplicated declarations, product-specific commands and limited interchange |
| Open Factory as primary, Goobers compatibility reader | Strong portability for roles and common graphs. A single worker or automation stays small. | Foreman-driven choices and prose cannot replace deterministic checks, exclusive claims or typed effects. Unsupported translations must block. |
| New minimal syntax for jobs, inputs, checks and outcomes | Can make a one-step deterministic job especially easy and avoid a mandatory foreman | Creates another dialect to learn, version, translate and maintain. No independent ecosystem by default. |

**V2 authoring candidate.** Use the second option for the Open Factory comparison. Keep portable operations in the open vocabulary. Where a factory requires a typed check, claim, repair limit, fan-out, provenance rule or guarded write, bind a versioned, explicitly required execution policy to the factory revision. A namespaced extension can advertise that policy. Another reader may ignore an extension, so never export such a graph as safe for a generic runtime. Offer a read-only preview or refuse runnable export unless the recipient acknowledges every requirement. An unchanged legacy definition can remain its own authoritative input. Avoid a third authoring language until real cases demonstrate a need.

For every import/export give a per-field report of preserved, explicitly transformed, environment-bound and unsupported behavior, with source location, original and effective authority and any required human decision. Preserve unknown optional metadata on round trip. Never reduce a coded check to a prompt, promote a scorer to a gate, invent a foreman for a deterministic job without consent, translate a repair loop to unconditional job retries or grant new permission to complete a conversion.

## 6. Goobers compatibility profile

This section is for a replacement or import adapter. A clean Open Factory pilot can explicitly decline this profile. Preserve effective behavior and external data. Mark any unqualified variation as a migration blocker. Never need the prior program's implementation to run the portable tests.

### 6.1 Public documents and versions

The following paths are **user-facing data formats**. The instance root holds `instance.yaml` and materialized `config/`. A configuration source can instead be supplied directly, with `manifest.yaml` at its root and `instance.yaml.example` for advisory validation, or a specified real instance file. Desired state may be local, a reviewed repository subtree or a separate repository. Support multiple gaggles, disabled definitions and separately authorized configuration changes.

Documents are single UTF-8 YAML mappings. Use `apiVersion: goobers.dev/v1alpha1` and the indicated `kind`. Except for Instance, use `metadata.name`, optional labels/annotations and `spec`. Reject unknown behavior-bearing fields, duplicate keys and ambiguous rewrites. A folder name is no substitute for checking declared ownership and references.

| Data | Required interpretation |
| --- | --- |
| `Instance` | Top-level `repos` with provider, owner, name and auth references, or no repositories for an offline demo. Preserve project/base URL, identity, `credentials`, `secretStores`, `workflowSource`, placement, `runner`, `runners`, `engine`, `runConditions`, sandbox/egress, API/webhook, timezone, retention, notifications and telemetry settings. Read legacy absent/1 schema and `schemaVersion: 2` with explicit runner inventory. Refuse incompatible versions. |
| `manifest.yaml` · Manifest | `spec.instance.name`, environment, optional named connections and `gaggles` list. Bind each name to its definitions. Preserve operator metadata. |
| `gaggles/<g>/gaggle.yaml` · Gaggle | `spec.project` (provider, owner, name, branch), `backlog` (provider, project, labels/filters), `isolation.namespace`. Respect identity, ownership, additional repos, checkout scope, branch namespace, CI command, placement, enabled state and limits. |
| `gaggles/<g>/goobers/<role>/goober.yaml` · Goober | `role`, `instructions` relative to the role, optional `gaggle`, `harness` (copilot, claude-code, codex), model/options, skills, tools, MCP servers, capabilities, unconditional/conditional policy actions, workflows, scale and timeout. Missing required assets block use. |
| `gaggles/<g>/workflows/<name>.yaml` · Workflow | Top-level quoted `dslVersion`. In `spec`, require `gaggle`, `triggers`, `start` and the referenced states from `tasks`, `gates`, `parallels`, `maps`. Honor `enabled`, `requires`, `readiness`, `runControls`, `scheduleCatchUp` and export settings. |

- **2.0** is the supported baseline. Missing pin is `DVL001`. Do not infer 1.4. Require per-Workflow `metadata.annotations` entry `goobers.dev/allow-preview-features: "true"` for preview pins or preview features, including shared role usage where applicable. Missing consent is `DVL011`. A parent annotation is insufficient.
- **2.1 preview** adds a durable three-route budget to `pr-comment-watch`. Require `comment-on-issue` as well as `label-issue`. Keep the 2.0 label-only route. **3.0 preview** carries the changed watcher policy and makes placement and revision handoffs explicit. Translate legacy `requiredCapabilities` runner tags to `runsOn.capabilities`, OS tags to `runsOn.os` (`linux`, `windows`, `macOS`), and `run.network: none` to `network:none` in restrictions. Preserve CPU, memory, disk, enforced restrictions and gaggle minimums. Keep credential grants distinct.
- **3.1 preview** adds named artifact and dynamic fan-out facilities and enforces expected output keys. Produce a reviewed diff for any conversion. Never grant preview consent or widen policy implicitly. Refuse unknown versions, ambiguous handoffs, conflicting shared settings and unsupported downgrades. Revalidate the full result before activation.

### 6.2 Execution vocabulary

**Triggers.** A `manual` entry stands alone. `schedule` takes cron or an interval such as `@every 30m`, with configurable idle backoff. Default `coalesce` combines missed occurrences in the preceding hour, while `all` retains nominal occurrences across restarts. Bind to configured timezone and schedule revision. No manufactured occurrences for a disabled interval. `signal` matches a name. `webhook.events` matches verified subscriptions. `backlog-item` combines required selector label keys, `labelPredicate`, `fieldPredicate`, gaggle filters and ownership criteria. Use the configured trusted label and its authorized provenance. Do not treat arbitrary provider queries as portable. A priority influences which polls survive quota pressure.

**Readiness.** Respect `maxConcurrentRuns` (default 1), `maxRunsPerHour` (rolling, absent or zero means 10), optional `maxRunsPerDay`, `maxChainDepth`, `maxOpenPRs`, `requireProviderAuthorization` and instance `maxParallelRuns`. Legacy open-PR counting is branch-namespace scoped, excludes merge-escalated items and can admit on an unavailable count. Surface this limitation. A required provider authorization check must refuse unverifiable autonomous starts. `desiredConcurrentRuns` must be positive and within the cap. Legacy refill needs a repository, an entry `backlog-query` and no `backlog-item` declaration even if disabled. It can run with all timers off. Count active, pending and uncertain work once before refilling. Distinguish source switches from disabling the entire workflow/gaggle. Waits keep their original deadline (ordinary new manual acceptance defaults to seven days).

**Tasks.** Require unique non-dotted `name`, `goal` and `type`. A `deterministic` task has `run.command` (argument array) or `run.script` (host shell) exclusively, with optional `env`. A built-in command or `inputs.kind` can designate a specific operation such as `ci-poll` or `external-telemetry`. Never execute a placeholder as a substitute. An `agentic` task names a `goober` and has no `run`. Support positive `timeoutSeconds`, `retry.maxAttempts` including the first policy attempt, constant nonnegative `backoffSeconds`, and limits on duration, tokens and cost.

**Routing.** `next` names a state. An omitted successful successor or empty successful target completes. `@abort` ends aborted, `@escalate` ends escalated, `@join` settles a branch. On exhausted ordinary failure, the next gate may inspect the failure. Otherwise fail before downstream work unless explicitly best-effort (`continueOnError`, discard failed outputs). A non-retryable `ISSUE_OVER_SCOPE`, `NEEDS_DECOMPOSITION` or `ISSUE_NOT_APPLICABLE` bypasses evaluation and follows the optional `escalate` disposition path or escalates immediately. `blocked` escalates and parks with reason. A valid supplied `blockedBy` can park pending siblings.

**No-work.** Ordinarily `no-work` completes immediately. If a declared context consumer or join has no supporting upstream production, fail with `NO_WORK_UNSUBSTANTIATED`. A second exception applies when an agentic attempt makes a new commit before an infrastructure failure. If its infrastructure retry reports no-work and the run branch still has work ahead of base, record success with `preservedCommittedWork: true` and continue through the configured review and checks. Preserve this fact across restart. Verify that the failed attempt itself added commits. An earlier stage’s work alone is insufficient. If revision evidence cannot be inspected, surface the fault and withhold publication.

**Gates.** Require `name`, `evaluator`, matching settings and a `branches` map covering each possible decision. Branch values are targets. A gate failure label may be a normal predicate result.

| Evaluator or automated check | Input and outcomes |
| --- | --- |
| `automated.check: status-equals` | Compare last task status to `params.equals`, default success. Route `pass` or `fail`. |
| `output-equals`, `output-not-equals`, `output-matches`, `output-numeric-gte`, `-lte`, `-lt` | Select `params.key`, compare to `equals`, RE2 `pattern` or numeric `threshold`. Route pass/fail. Require valid operands for positive evidence. |
| `failure-class` | `pass`, `infra` for infrastructure faults, or `fail` for work failures such as a real base conflict. |
| `ci-status` | Check `ciStatus` against `passing` by default. Distinguish `pass`, `fail`, `timeout`. A cancelled or stale check is no verdict. Never use it as evidence for landing. |
| `land-outcome`, `queue-outcome` | `landOutcome` maps to merged/enqueued/fail. `queueOutcome` maps to merged/evicted/timeout/fail. Queued is unfinished. |
| `agentic` | `agentic.goober` supplies reviewer grants. Route pass/fail/needs-changes. Respect separately permitted deferral and mechanical escalation. A review is no publication grant. |
| `human` | Named decisions, optional approver allowlist. No placement or repair budget on a human gate. Refuse unavailable timeout behavior. |

**Budgets.** Narrower run-control settings override broader instance, gaggle and workflow settings. Default `maxRepasses` is 3, overridable at a non-human gate. Charge policy returns cumulatively per already completed target, including across different gates. Pass and human decisions do not spend that allowance. Infrastructure returns have their own default bound of 2 and timeout polling defaults to 12. Exhaustion escalates with the actual reason. In legacy local execution, `retry.maxAttempts` bounds policy-class dispatch attempts. Recognized infrastructure faults have a separate limit of two infrastructure failures per visit, including the triggering one. Distinguish this from the two gate-driven infrastructure returns. A known provider retry time can lengthen backoff. An ordinary returned work failure does not itself authorize a dispatch retry. Default inactivity bound is 45 minutes. A durable human/child wait is not a stall. Optional `maxRunDuration` excludes durable child wait and still applies at a human gate.

**Branches.** A parallel names at least two distinct `branches` with name/start, a `join`, optional `branchTimeoutSeconds` and `maxConcurrentBranches` (default 1). For `fail_fast`, stop launching on failure and account for remaining arms. For `all_or_nothing`, settle all. Both require `onFailure`. For `continue_on_error`, forbid `onFailure` and join with `branchCompleteness` even on partial failure. Use scratch or read-only work, without a human gate in these arms.

**Dynamic work.** In 3.1 a `selection.source` or map `source` identifies a dominating task and JSON slot, at most 1 MiB. Selection v1 requires `schemaVersion: 1` and `branches`, an array of at most 32 objects with required nonempty `name` and optional `reason` (at most 512 bytes). Each name must identify a different optional arm. Plain string entries are invalid. Mandatory arms remain selected. A map v1 roster has `schemaVersion: 1` and `items`, each with unique string `identity` matching `^[A-Za-z0-9][A-Za-z0-9._-]{0,127}$`, object `item` and optional digest of their RFC 8785 canonical JSON pair using SHA-256. Allow 0–32 items. Bind item/identity/digest to the named task, with `maxConcurrent` 1–32, default 1. Return `mapResults` and `mapCompleteness` in identity order. A bad source fails before dispatch with `fanout_source_invalid`. A generated child requires a separate `childWorkflows` policy on an agentic task. Respect `allowedGoobers`, `allowedCapabilities` (empty grants none), `maxChildren` (default 4, maximum 32, one unfinished) and publication/approval limits. No recursive grant.

### 6.3 Public stage and evidence contracts

Use closed JSON records for the stage contract (`v1alpha13` baseline). Optional fields can be absent in older records. Do not echo upstream result bodies or accept undeclared authority. The principal fields for interchange are as follows.

| Record | Wire meaning |
| --- | --- |
| Invocation | Required `taskId`, `workflowId`, `runId`, `gaggle`, `goal`, `workspace`, `repoRef` (provider, owner, name, optional branch/project/baseUrl/connectionRef) and `limits`. Include `attempt`, `dslVersion`, `instanceId`, `triggerRef`, `configGeneration`, `gooberDigest`, `goober`, `item`, `inputs`, `contextPointers`, `capabilities`, `policyActions`, `minimumIntegrity` and `workspaceRevision` as applicable. |
| Result | `status` = success, failure, blocked or no-work. Optional scalar `outputs`, `artifacts` array, `integrity`, `summary`, `metrics`, private `transcript`, revision. Failure requires `error.code` and `error.message`, with optional `retryable` and causes. |
| Verdict | `decision` = pass, fail, needs-changes, defer or escalate as permitted. Retain rationale, evidence, summary, reasonCode, headSha, baseSha, digest, finding identity/generation and dispositions. Each finding requires severity (info, warning, error, critical) and message, with optional location. |
| Artifact | Required relative `path` and `digest` (`sha256:` plus 64 lowercase hex digits), optional `mediaType`, byte `size` and `integrity`. A context pointer names the input, source, branch and grade, with artifact or external reference. Reject escapes, mismatches and undeclared cross-run access. |

- Authored task `inputs` values are static strings. The invocation’s `inputs` object also carries resolved data. In particular `branchCompleteness`, `mapCompleteness` and `mapResults` are structured arrays and an item binding is an object. Never stringify those arrays inside the invocation or flatten them into scalar outputs. `inputsFrom` maps local names to the preceding task's scalar or `producer.key` from the chosen producer. In legacy dotted-key lookup, a prefix with no producing stage falls back to a literal key. Joins may qualify by parallel, branch and optionally producer. On error list available keys only. `contextFrom` filters artifact/verdict pointers. Empty means accumulated context. Grade all resolved inputs. For weakest provenance use trusted, maintainer, derived, unapproved in descending order. At admission derived and maintainer satisfy the same minimum. Only trusted meets trusted. An unknown grade fails a declared minimum. Outputs cannot promote weaker inputs.
- A custom command receives normalized `GOOBERS_INPUT_*` values (uppercase, punctuation to underscores), explicitly authorized `GOOBERS_CRED_*` and scoped operational context for built-ins or `injectRunContext`. Honor the pinned `GOOBERS_DSL_VERSION`. A declared `inputs.resultFile` is workspace-relative flat JSON. Merge top-level string, number and boolean values, except for reserved error fields. Always consume `errorCode`, `errorMessage` and `errorRetryable` so they never become ordinary outputs. With exit 0 they cannot create an error. For a normal nonzero exit with a valid result file, a nonempty string code supplies the error code, a string message supplies the explanation (default `command exited N`), and a Boolean controls retryability (default false). Without a code the ordinary error is `nonzero_exit`. Nested data is not a scalar. A nonzero exit cannot report no work. A missing promised file gives `missing_result_file`. Boolean `noWork: true` on a clean exit signals no work. Capture bounded stdout/stderr as artifacts (default 1 MiB each) with truncation flags. Default deadlines are 600 seconds for commands and 1,800 for agents. Explicit task timeout wins over duration limits, then applicable command input or role timeout and defaults. Only explicit agent salvage with verified committed changes permits partial timeout recovery.
- Agent completion files are `.goobers/result.json` and `.goobers/verdict.json` for the respective contracts. Preserve scoped `goobers-io` operations `get_run_info`, `publish_output`, `list_inputs`, `read_input`, `grep_input`. Respect declared `artifactFile`. Treat `expectedOutputs` as advisory through 3.0. In 3.1 ordinary reported success missing a declared key fails with `missing_expected_outputs`. Named `artifactSlots` and `artifactInputs` bind `producer.slot` separately with media, schema and size checks. Export `outbox` paths as immutable batches (32 paths, 200 files, 64 MiB). Missing optional paths are skipped. Failed export is fatal even for best-effort work.
- Legacy default workspace is `repo`. A deterministic `run.workspace` overrides the task. A fresh writable checkout carries committed changes on the run branch, normally `goobers/<workflow>/<run-id>`. `repo-readonly` gives a detached pinned base, `scratch` no checkout. `syncBase` needs writable repo. In 3.x preserve `repoFrom` (one or several possible sources) and `commitsRepo` for custom writers. A reader must see the correct producer on each actual path.

### 6.4 Existing engineering workflows

Keep runnable on each previously supported target, with the same grants, inputs, visible decisions and effects. A compatibility command must honor its options, result and error contract. Treat an unknown operation as unavailable. Preserve configured custom tools and stack-specific CI commands.

| Workflow family | Observable behavior that must survive |
| --- | --- |
| `implementation`, `implementation-recovery`, `implementation-pre-review-experiment` | Preflight, `backlog-query --claim`, recover retained work where applicable, gather context, edit, review diff, run local checks, bounded repair, `push-branch`, `open-pr`, `ci-poll`, close out or park under configured rules. Preserve the experiment's explicit selection and evidence when supported. |
| `pr-remediation` | Select and claim the intended PR, refresh head, failure and thread evidence, bound attempts per cause, validate before publishing, respond only to addressed findings, release ownership. Refuse stale feedback/head. |
| `merge-review` | Reconcile prior merges, check issue freshness, sibling overlap and elected landing candidate, review current head, verify provider policy, land or enqueue if permitted, distinguish eviction/timeout, record refusal and reconcile post-merge work. |
| `backlog-curation`, `curate-resweep`, `work-nomination`, `decomposition`, `parked-item-report` | Preserve filters, ownership scope, deduplication, evidence, parent/child links, report-only modes and explicit authority for approval or filing. A nomination is no approval. |
| `quality-sprint`, `quality-spot-check`, `test-suite-quality`, `docs-updater`, `tutor` | Preserve parallel or selective reviews, citations, bounded outputs, target repository separation, verification holdouts and review of proposed changes. |
| `branch-cleanup`, `self-update`, `fluid-ui-customize` | Preserve operator restrictions, eligibility, preview and explicit action boundaries through optional integrations. Test with fakes only. Their product-specific logic is outside the portable contract. |

Support GitHub and Azure DevOps project/backlog combinations with explicit capability checks. Treat Gitea as a separately qualified experimental target. Preserve legacy provider routing (including GitHub-spelled permissions applied to the configured provider) without enlarging the operation or target. Require both the action and appropriate capability. Examples include `claim-backlog-items` with `github:issues:write`, `approve-issue` with `github:issues:approve`, `modify-repository` or `push-repository-branch` with `repo:push`, `open-or-update-pr` with `provider:pr:write`, `publish-review` with `github:pr:review`, and `merge-pr` with `github:pr:merge`. Model access (`agent:model`), review identity, configuration-repository writes and product-repository writes remain separate. An agent's task grants must fit its role. Conditional actions need explicit task authorization.

### 6.5 Existing clients and records

- Keep existing discovery through `GET /.well-known/goobers` with build, protocol, durable instance and per-boot identities, same-origin links and OpenAPI digest. Under `/api/v1`, supply `openapi.json` (OpenAPI 3.1), `capabilities` with live availability/reasons, `health`, `instance` and `instance/readiness`. Respect authentication, scope, ETags and conditional reads. Recovery readiness and process health can differ.
- Retain GETs for `gaggles`, `gaggles/{g}/goobers`, `gaggles/{g}/workflows` and workflow detail, `claims/active`, `runs`, `runs/{id}`, its `events`, `children`, `stages/{stage}/attempts`, `artifacts/{digest}` and restricted `transcripts/{seq}`. Support bounded filtering/pagination, JSON and the `events` stream with `Last-Event-ID`. Preserve existing operator visibility and privacy restrictions. Do not expose additional routes to a remote client by default.
- POST `triggers` with `Idempotency-Key` and JSON `workflow`, optional `gaggle`, `requestId` matching the key, `workItemId`, `force` or `sourceRun` as applicable. Durable acceptance is HTTP 202 with `acceptanceId` and `state`. Preserve synchronous 200 responses where supported. GET `triggers/{acceptance}` gives `acceptedAt`, state (accepted, dispatching, dispatched, rejected), reason when held/refused and `runId` when confirmed. Exact duplicates may carry `duplicate`. Mismatched header/body is 400. Keep conflicts distinct from unavailability.
- POST `runs/{id}/cancel` or `runs/{id}/stages/{stage}/approve`, `override`, `rerun` with stable keys. Use `decision`, `rationale` and `instructionAddendum` as appropriate. Authenticated actor comes from the principal, local-trust interventions identify `actor`. Interventions return `phase`, optional `state` and `journalSeq`. Preserve `runs/{id}/escalation/resolve` and PUT `gaggles/{g}/workflows/{w}/enabled` where advertised. Refuse conflicting, stale or unauthorized changes before effects.
- Receive GitHub JSON at `/webhooks/github`. Verify `X-Hub-Signature-256` before accepting, bind `X-GitHub-Delivery`, `X-GitHub-Event` and content, and snapshot subscribed recipients. For PRs carry repository identity and number, then refresh. Acknowledge accepted deliveries even with no recipients. Changed content under a delivery ID conflicts. On storage outage return 503 without partial admission.
- Preserve `goobers.dev/journal/run/v1` YAML with `runId`, `workflow`, integer `workflowVersion`, `gaggle`, `trigger` (kind/ref), `startedAt`, plus available instance identity, definition/role digests, generation, controls, inputs, branch, child and continuation metadata. A pinned graph has `name, version, digest, start, nodes, edges`. Nodes have `id, kind` and optional owner/evaluator. Edges have `source, target` and optional outcome/branch/terminal (complete, abort, escalate).
- Events are JSON Lines with `schema: goobers.dev/journal/event/v1`, contiguous `seq` from 1, `type`, integer `branch` (0 for main) and RFC 3339 `time`. Preserve `run.started`, `stage.started`, `stage.finished`, `gate.paused`, `gate.evaluated`, branch/map events, `artifact.recorded`, errors, interventions, `run.resumed` and `run.finished` where applicable. Include stage/attempt, gate/verdict/target, status, outputs, references, errors and terminal disposition as applicable. Preserve earlier schema tags. A checkpoint `goobers.dev/journal/state/v1` has `runId, phase, lastSeq, updatedAt`. A summary cannot overrule later durable events.

## 7. Local runner profile

**Full local** includes credential-free demo, foreground and detached runs, continuous operation and recovery without a mandatory remote service. **Reduced local** must list exactly which of validation, simulation and isolated single jobs it supports. Refuse unattended starts, durable waits or remote-only requirements that it cannot honor. Never fabricate a production result for simulation.

For a full Goobers replacement retain these command forms. `ROOT` defaults to the current instance. Qualify a workflow with `gaggle/workflow` or `--gaggle`.

| Operation | Observable interface |
| --- | --- |
| Setup and inspection | `goobers init --demo ROOT`, `validate --json ROOT`, `validate --source-tree [--instance FILE] DIR`, `validate --target cloud --format json ROOT`, `schema KIND`, `features`, `explain SELECTOR`, `workflow show [--dot] NAME ROOT`. Diagnostics schema `goobers.dev/diagnostics/v1` includes version, commit, ok, counts and findings with file, path, code, severity, message. |
| Change control | `config show`, `config diff`, `fix --to VERSION ROOT` previews by default. `--write` is explicit. Policy expansion needs separate acknowledgment. `up [--watch-config] ROOT`, `apply ROOT`, `status --json ROOT`, `down ROOT` preserve a single live owner and graceful drain. |
| Execute | `run [--request-id KEY] [--no-wait] [--force] NAME ROOT`, `signal [--request-id KEY] NAME ROOT`. Exact `--pr` and `--work-item` are mutually exclusive and exclude force. Work item requires explicit gaggle. Force only bypasses hourly/daily cadence and counts against later usage. Waited run exits 0 completed, 1 failed/aborted/business refusal, 2 usage/I/O, 3 escalated. |
| Observe and intervene | `runs list --json ROOT`, `trace [--json] [--follow] ID ROOT`, `claims list`, `blocked list`, `approve --decision=VALUE ID GATE ROOT`, `override --rationale=TEXT ID GATE ROOT`, `rerun-stage --addendum=TEXT ID STAGE ROOT`, `run cancel ID ROOT`. Preserve guarded recovery abort and explicit continuation with original ID, terminal sequence, target and operator. |

A live daemon owns submissions. Preserve API and explicit same-root `--no-api` delegation where available. An API failure cannot silently start a second local execution. API `--no-wait` may return on acceptance. Standalone detached starts wait for admission. If held, report a retryable receipt and nonzero exit. A duration-limited run requires a capable supervisor. An implicit self runner may warn on validation of unavailable tags but execution must enforce them. Preserve local suspension and graceful-drain accounting. Support existing OS-specific commands on their declared platforms.

**Moving an instance.** Inventory the durable `.instance-id`, configuration, pending requests and deadlines, pins, subscriptions, schedule progress, claim/blocked history, recovery evidence, operator decisions, cursors, telemetry including retained totals, watermarks, retention floors/tombstones, external blobs and operator assets. Keep `gaggles/<g>/runs/<id>/` exports with `run.yaml`, `events.jsonl`, `state.json`, input snapshots, artifacts, spans and transcripts. Read pre-manifest v0 and `schema.json` v1 (`version`, `minimumBinary`). Refuse future versions. Treat -1 as interrupted migration, never as a valid empty run. Preserve unrecognized durable state until classified. Rebind host credentials separately. Exclude active process ownership, cached addresses and disposable workspaces.

## 8. Cloud runner profile

A portable target may use an open-source workflow service such as Temporal and an AKS worker pool. These are deployment options. The following are externally testable obligations regardless of substrate.

- Offer authenticated intake and reads independently of execution workers. Only the current owner may admit work or finalize an effect. On failover, prevent stale owners from appending, renewing or releasing. Recover timers, decisions, pending submissions, cleanup and unfinished attempts from durable evidence. Preserve ordered, tenant-isolated event and artifact access across replicas. Show stale reads and delayed projection, including a cursor to wait for.
- Qualify the whole configuration before cutover. Place work only on permitted worker classes satisfying OS, architecture, resources, tools, identity, network and filesystem restrictions. No fallback to the controller host. A controller outage cannot extend an attempt deadline. A replacement must identify the same execution and respect the original time and handoff limit (legacy maximum five handoffs). Refuse ambiguous custody. Enforce artifact/revision integrity across machines. For the legacy cloud child contract support wait and discard, refusing unsupported workspace merge/replacement.
- Preserve the `goobers-cloud` operator surface for supported operations. `--api URL` or `GOOBERS_CLOUD_API` selects a service. `GOOBERS_API_TOKEN` supplies bearer authorization when required. Preserve `status`, `runs list`, `runs show ID`, `runs logs ID`, `claims list`, `triggers --workflow NAME`, `approve ID STAGE`, `override`, `deny`, `cancel ID`, configuration status/apply and lease, migration and cutover checks. Mutations require `--idempotency-key KEY`. Return JSON for API operations. Exit 0 accepted/read, 1 refused/unavailable, 2 usage/transport. Never simulate a missing service operation against a local root.
- Baseline cloud readiness is stricter than local validation. `goobers.dev/cloud-readiness/v1` reports `target`, `cloudReady`, summary and workflow blockers with code, path, message, action and applicable stage. The baseline requires DSL 3.0/3.1 and non-self placement. Expect `RUNTIME003` for older pins, `RUNTIME002` for host placement, `RUNTIME001` for excluded features such as parallels or experiments. Report unavailable control-plane capabilities separately. Treat advanced features as deployment-qualified. A successor may support more, with proof. No assumption of full legacy cloud parity.

**Synthetic transfer checks for both profiles.** First produce a dry inventory and loss report. Take a restorable, quiescent copy. Validate the new target with admission off. Drain or explicitly resolve every old pending start, live run, wait, claim and uncertain effect, or demonstrate lossless single-owner transfer. Verify identities, artifact bytes, cursors and controls before switching intake once. Keep the old history readable for its retention window. A move to cloud does not imply automatic history import. A rollback must first account for effects and new admissions since cutover. Refuse mixed incompatible writers. No automatic rewrite of a working instance.

## 9. Black-box acceptance suite

### 9.1 Driver and pass rules

Each runner supplies a thin test adapter. The fixture describes behavior, independent of syntax. The adapter can translate a fixture to supported declarations, invoke public commands/API, provide scripted external peers, wait for observable events and normalize output. It must not choose routes, implement retries or deduplication, fill missing evidence, repair state or enforce policy for the subject. Use fresh disposable storage per case and independent variant. Reuse state only for steps testing a transition, recovery or replay. No real credentials, paid calls, provider changes, live infrastructure or deployments. Use a synthetic Git project, isolated service doubles and local worker processes. Use controllable time for the clock cases specified below. Fault injection only affects those test resources. A simulator cannot certify real durability or confinement.

| Operation | Inputs | Observe |
| --- | --- | --- |
| Describe, validate, plan, apply | Target abilities, source files or scenario graph, revision | Findings with location, graph, effective policy, generation before/after |
| Submit, inspect request | Scope, entry, key, actor, payload, optional deadline | Receipt, wait reason, run identity or rejection |
| Supply work | Scripted replies by state, visit and attempt, provider reads and write acknowledgments | Actual ordered invocations, data, identities, granted operations, effect ledger |
| Decide, cancel, resume | Identity, visit, actor, key, choice and reason | Durable decision or refusal, custody and later attempts |
| Advance, interrupt, recover | Elapsed duration, blocked peer or crash immediately after observed boundary | Counts, deadlines, history and recovered status |
| Inspect | Run, cursor or artifact digest | Ordered events, verified bytes, final phase, disposition, effects and cleanup |

Unless specified, use factory **mill**, project **demo/offline**, base **B**, item **7** open and eligible, actor **operator**, reviewer **reader** distinct from writer **maker**, no ambient grants and one run slot. Execution slots within a run are a separate resource. Bind symbolic revisions B, H1 and H2 to distinct fixture commits. A named check succeeds with no outputs unless scripted. Default new requests use fresh keys. Grant exactly the actions needed for each stated happy path, then remove the named prerequisite for negative tests. A refused start or validation has zero task starts and zero writes. A terminal run has one terminal fact and no remaining executable work. Compare event order within a branch and causal order across branches. Ignore generated IDs, clock origins and cosmetic wording, but preserve equality, durations, counts, labels, decisions, bytes and relative order.

**Before scoring.** Record the available peers, clock, fault boundaries and format/runner profiles. Allow read-only inspection of the current run, its receipt, ownership, evidence and target state at every observation point. All other peer calls must be explicitly permitted by the case or shared script. Record each attempt and effect independently. An unexpected call fails the case.

- **Time.** P07 timing, S02 expiry, S03 schedule and C02 deadline tests use a controllable UTC clock shared by peers and runner, fixed initially at `2026-01-01T00:00:00Z`. Advance only at the named boundary, settling all due work before observing. Use 60 real seconds per observation to see the expected state, independent of elapsed virtual time. A runner without clock control may use a real-time replay with the same intervals and a deadline of each due time plus 60 seconds. Without either, record timing as unverified.
- **Barriers.** Wait for positive evidence at a specified external boundary before interrupting. A peer may withhold or drop a reply and log what it actually accepted. A timer, process count or guessed sleep cannot establish that boundary. Missing instrumentation or an unobservable deadline is unverified. A recorded breach is a failure.
- **Comparison.** Run all 43 IDs on both candidates. P is portable execution. Separately report proposed improvements, legacy-only controls, E engineering and advanced graphs, S continuous operation, L local, C cloud, F Open Factory and G Goobers compatibility. A missing optional profile does not fail the common profile. Show unsupported behavior by explicit preflight refusal. Report each ID, subcase, target/version, observations and pass/fail/unsupported/unverified. Do not count an unsupported or unverified result as a pass. Run the legacy baseline where representable and distinguish a difference in contract from a regression. G08 remains pending beyond the included fixtures.

### 9.2 Portable execution

| ID | Input and action | Required observations |
| --- | --- | --- |
| P01 | One manual scratch check `hello` returns success. Validate, inspect then start. | One entry, one successful exit, no external action during inspection. One visit and one attempt, completed. |
| P02 | Execute twice. `read` emits numeric count 2, then 1 in a fresh run. A count ≥ 2 gate selects `report`, otherwise `skip`. Both are terminal checks. | Exactly read → gate → report, then read → gate → skip. Show value source and selected edge. Separately score the proposed simulator by replaying both scripts with the same routes and zero live peer calls. Simulation is additional to the execution test. |
| P03 | Independently duplicate a state, omit a required branch, point at a missing name, reference a missing role and create a closed cycle with no exit. | Identify each offending path/edge before admission. No partial activation. |
| P04 | Producer emits string `id=007`, Boolean true and bytes `abc` (UTF-8, no newline). A middle task emits `id=8`. Consumer requests the first ID, last ID and first artifact. | Preserve `007` and `8` separately and the bytes. SHA-256 is `ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad`. Replace bytes with `abd` or remove required producer key. Consumer never executes, report digest or key failure. |
| P05 | Two paths converge on `send` requiring `ticket`. Only one declares and emits it. Then try a dynamic producer that promises the key but omits it. | Show the uncovered path statically where known. Block the bad dynamic invocation before send. Diagnostics include available key names and exclude values. |
| P06 | Entry returns ordinary no-work, failure or blocked in separate runs with a `publish` successor. Then let failure route to a failure gate and abort. Also exercise both committed-work controls below. | Respectively completed/no-work, failed, escalated and aborted. Zero publish calls in these four runs. Preserve failure causes. The controls distinguish a recovered change from genuinely empty work. |
| P07 | A terminal check allows 3 policy attempts with constant 2-second backoff. Use the fault scripts below with a fresh run for each. | Count actual calls and record their class, start time and settlement. No policy repair is charged. An immediate non-retryable work rejection gets one call and fails. |
| P08 | Maker → review → check. Review requests changes once then passes. Check rejects the revised work and returns to maker. Both gates share a limit of one policy return to maker. | Exactly two maker visits with distinct candidates, two reviews, one check, no third edit. Escalate for exhausted repair budget. With check passing, complete on H2. |
| P09 | Submit key K twice concurrently, discard the first response, then replay it. Reuse K with changed payload and then a different principal. | One receipt identity, one execution and one terminal fact. Both changes conflict. A fresh authorized key can start new work. |
| P10 | Request a missing tool, excessive role grant, insufficient integrity or unachievable isolation separately. Pass a synthetic credential canary through the permitted channel in a successful control. | Each invalid request stops before privileged dispatch. Control grants only requested authority. No canary in retained or returned evidence. |
| P11 | Cancel twice with the same key while a stage is held before its effect. Deliver its late success afterward. | One cancellation, no successor or late write, no false completion. Preserve the cancellation reason and settle ownership. |
| P12 | Require tool tag `count-reader` on P02’s `read` state. Run both counts on two targets advertising the tool. Remove only that tag from the entire third target inventory. | Equal routes, decisions, outputs and effects on the first two. The third names `read` and `count-reader`, with no execution or fallback. No access grant changes. |

**P06 · Recovery controls.** Use a writable run branch and an agentic maker followed by independent review and a deterministic check. On the first maker attempt the worker commits H1, then loses its session to a signaled infrastructure fault before returning a result. On the infrastructure retry the agent reports no-work without modifying H1. Require two maker attempts, one review of H1 and one check of H1 on pass. No publication on a failed review. Repeat with recovery between fault and retry. In the Goobers profile assert success on attempt 2 and `preservedCommittedWork: true`. For the control, a preceding preparation stage commits H1 and the failed maker attempt commits nothing. Keep all other signals identical. Expect completed/no-work with zero reviews or checks and no preservation flag. Do not substitute an ordinary returned failure for session loss.

**P07 · Retry controls**

1. For ordinary retryable dispatch faults, the peer reports an execution request rejected before any work starts, classified against the declared task retry policy, with no infrastructure indication or provider deadline. Refuse twice, then accept and succeed. Expect 3 attempts at or after virtual seconds 0, 2 and 4, with at least 2 seconds between consecutive attempts. With a third rejection expect failure and no fourth attempt.
2. Separately simulate infrastructure unavailability before a result (two explicit provider infrastructure failures, HTTP 503, no reset, then success if called). The legacy local limit stops after the second failure even with `maxAttempts: 3`. Expect a terminal fault and no third call. For the proposed configurable infrastructure policy, explicitly select a total infrastructure limit of 3 and expect success on call 3. A runner with a fixed limit must report it before the test. Report these two policies separately.
3. Return one rate-limited provider infrastructure fault at second 0 with `rateLimitReset` equal to `2026-01-01T00:00:08Z`, then success. No retry before both backoff and the provider deadline. The Goobers GitHub operation uses `github_rate_limited` and adds two seconds to that reset, so expect the second attempt no earlier than second 10. Repeat with the reset omitted and expect the ordinary 2-second backoff. Neither control grants additional attempts.

### 9.3 Engineering and advanced graphs

**Shared peer script for E01–E04.** Allow repeatable read-only queries for item 7, its labels and eligibility, the run's claim, project, base B, candidate branch, head, PRs for that branch, review and checks, and the exact effect receipt. Return the current fixture state (initially no branch, no PR, no receipts). A claim, renewal or release updates only the matching lease. The maker supplies H1. Review and checks return pass for H1/B unless overridden. An authorized push sets the branch to H1. PR creation stores draft PR 31 linked to 7 with that branch, base and head. Record every call separately from effective writes, including duplicates. Only the writes in the case are allowed. In E03, begin with that PR ready for review and the specified commit and check state. Use a fresh copy per variation.

**Lost response barrier for E02.** The peer first records the creation and its effect identity durably, signals “stored” to the driver and withholds the creation response. Interrupt the runner at that signal, drop the response and recover. On the positive path, a read by effect or matching project/branch/base/head returns exactly PR 31. On the uncertain path, all PR and creation-receipt lookups become unavailable (503, no evidence either way) until a reconciliation wait or refusal is visible. Do not answer “absent”. Then restore the positive lookup and request reconciliation. The peer rejects and records any additional create call. No creation reply, replacement write or deduplication may be supplied by the adapter.

| ID | Input and fault | Required observations |
| --- | --- | --- |
| E01 | Claim item 7, make H1, independent review passes H1/B, tests pass H1, authorize branch push and draft PR only. | Exactly one claim, push H1 and draft PR 31 linked to 7. No merge or unauthorized issue closure. Trace links the same H1 to review, test and PR. Release claim. With empty backlog, complete no-work before maker. |
| E02 | Use E01 and the lost response barrier above. Repeat with unavailable evidence. | One create request and one PR. On the positive path recover PR 31. While uncertain, show unresolved publication and perform no further product writes. After lookup recovery identify 31 and settle once. |
| E03 | Reviewed H1 becomes H2 before merge. Separately test cancelled CI, missing independent review, wrong reviewer identity and unresolved findings. | Zero merges in each run. State the exact stale or missing evidence. With authorized merge, renewed review and green checks for H2, enqueue once. Eviction is no merge. Confirmed merge produces one close-out. |
| E04 | Writer commits H1 and leaves an unrelated uncommitted file. Supply an independent read-only base stage and a consumer of H1 on another worker. | Base reader sees B, consumer sees H1 without the file, source checkout unchanged. A substituted revision blocks consumption. |
| E05 | Human gate allows reader to accept/reject. Replay an accepted response and try a different answer. Loop to the same gate and replay the old decision. | One first decision, conflict for changed answer, second occurrence still waiting. Wrong actor and override without rationale refused. Authorized reject follows only the rejection edge. |
| E06 | Three declared scratch arms A/B/C, one run slot, two available arm slots, width 2. Use the two-start barrier below for each policy. | Peak 2, never 3. Fail-fast leaves the unstarted arm cancelled and takes the failure path. All-or-nothing settles all three then takes the failure path. Continue settles all three and joins exactly once with A/B/C statuses in declaration order. |
| E07 | Use the exact selection and roster below. Skip optional B, run optional C and required A. Separately map the roster at width 1. After a settles, change the external source to empty and restart before z settles. | No skipped dispatch, unchanged frozen roster, no repeat of a, join order a then z. Empty initial roster joins once. Invalid selection or roster fails before any arm or item starts. |
| E08 | Parent may request one read-only child. Try undeclared writer, recursive child, second child and valid child with a delayed reply. | Invalid proposals denied. Valid child runs once, returns evidence only, preserves parent workspace and resumes parent once. Parent cancellation prevents an orphaned publication. |
| E09 | Run a query against approved issue 7 and ineligible 8. Target 8 exactly, then 7. Repeat on fake GitHub and Azure DevOps services with separate backlog and code credentials. | No fallback to 7 on first call. Second selects only 7. Issue access cannot authorize approval or merge. Missing provider support names the blocked action. |

**E06 · Two-start barrier.** Hold each arm on entry until two distinct arms have arrived. Name them by arrival order X and Y, with Z the remaining arm. Do not assume declaration order. Return a non-retryable failure for Y and keep X held until Y's failure is observable. Release X with scalar `done=true` unless cancelled by fail-fast. If Z is admitted, return the same success. A third arrival before releasing either of the first two violates width. Under fail-fast accept cancellation or settlement of the already active X. A run that never overlaps two arms under these test conditions has not demonstrated this concurrent profile.

**E07 · Frozen data.** Both documents use closed objects, except that each `item` payload is arbitrary JSON object data. Use a producer slot of media type `application/json`. These are the complete positive inputs, in selection then roster order.

```json
{"schemaVersion":1,"branches":[{"name":"C"}]}
```

```json
{"schemaVersion":1,"items":[{"identity":"z","item":{}},{"identity":"a","item":{}}]}
```

Return `{"status":"success","outputs":{"done":true},"integrity":"derived"}` from each selected arm or mapped task, no artifacts. Compare the following JSON projections of `inputs` at the two joins. Compare listed fields exactly, including JSON types and order. Additional runtime fields and skip explanations do not affect equality. For restart, wait for the durable successful outcome of a, allow z to block on entry, then interrupt before its reply. After restart let z reply successfully. No second settlement of either item.

```json
{"branchCompleteness":[
  {"branch":1,"name":"A","status":"succeeded","artifacts":0},
  {"branch":2,"name":"B","status":"skipped","artifacts":0},
  {"branch":3,"name":"C","status":"succeeded","artifacts":0}
]}
```

```json
{"mapCompleteness":[
  {"branch":1,"name":"a","status":"succeeded","artifacts":0,"mapItemIdentity":"a","mapItemDigest":"sha256:28e5fa5038e7e3f7288c4dee0ea5027f85f5b588768f76227db47b3a8e626650"},
  {"branch":2,"name":"z","status":"succeeded","artifacts":0,"mapItemIdentity":"z","mapItemDigest":"sha256:6e8a4b5a85eab2907dcb6018210080150caddf4e6414e7154185365958d4973b"}
],"mapResults":[
  {"identity":"a","digest":"sha256:28e5fa5038e7e3f7288c4dee0ea5027f85f5b588768f76227db47b3a8e626650","branch":1,"status":"succeeded","outputs":{"done":true},"integrity":"derived"},
  {"identity":"z","digest":"sha256:6e8a4b5a85eab2907dcb6018210080150caddf4e6414e7154185365958d4973b","branch":2,"status":"succeeded","outputs":{"done":true},"integrity":"derived"}
]}
```

Test fresh negative variants independently. Replace the selection array with `["C"]`, duplicate the C object or name an undeclared arm. Duplicate identity a, supply the digest of z for a, or use 33 empty objects with identities i01 through i33. Each variant must be refused before fan-out. An empty selection still runs A. An empty roster yields two empty join arrays.

### 9.4 Continuous, local and cloud

| ID | Input and fault | Required observations |
| --- | --- | --- |
| S01 | With no free slot, accept K under generation A. Apply broken B, then valid C changing the prompt. Restart and free the slot. | Rejection leaves A active until C. K executes A once. New request executes C. Repeat after revoking authority. Old acceptance cannot use revoked access. |
| S02 | Two claimants compete for item 7 with a 30-second lease. Stop renewal, advance to second 31, allow successor to acquire, then deliver old writes and release. Separately fail remote acquisition in shared mode. | At most one valid owner. Stale actions refused. Partial shared claim admits no work and has a visible recovery outcome. |
| S03 | Establish a schedule cursor at 00:00 UTC, then stop intake observation without disabling the schedule. Every 10 minutes, no idle backoff, capacity and cadence for at least three starts. Recover at 00:31 twice without advancing time. Test coalescing and retain-all separately. | Count only firings due 00:10, 00:20 and 00:30. Expect one and three accepted starts respectively across both recoveries. Record disable at 00:31 and re-enable at 00:41. No firing for 00:40. Held work retains identity. |
| S04 | Workflow cap 2, desired 2, active 1, pending 1, five eligible items. Repeat polls, free one active slot, then pause all intake. | Zero extra accepted while full. Exactly one refill when capacity returns. No new dispatch during pause. Manual force cannot bypass capacity. |
| S05 | Send the same authenticated subscribed delivery twice across restart. Change content under its ID, then send an invalid signature and a delivery for another repository. | One original recipient set, one start per recipient. Changed content refused, invalid signature refused, unrelated project gets no work. |
| S06 | Stop after a durable gate wait, recover twice, then decide once. Separately use the uncertain-launch barrier below. | The gate resumes once. While launch is uncertain there is no replacement dispatch or expiry. Once matching evidence returns, report one run, one task execution and one settlement. Trace and status agree at the final sequence. |
| L01 | Open a full local instance twice for continuous operation. Submit a job while the first owner runs. Disconnect the client after acceptance. | One owner, one job, recoverable receipt. A second live owner is refused. Stopping intake leaves retained work inspectable. |
| L02 | On a copy, restore a completed run with its original identity, active receipts and blocked item. Repeat with future journal version, interrupted migration and corrupt artifact. | Matching history, held starts and blockers survive. Incompatible or damaged data is reported and cannot silently resume. Original copy remains intact. |
| C01 | Establish active owner O1 with a successor O2 available. Withhold execution after acceptance, lose O1, observe O2 acquire authority and release execution. Repeat after confirmed dispatch with the worker held. Deliver a late O1 request for the same ownership scope. | O2 continues the same receipt and any started run. O1 cannot append, publish, release or debit capacity. One launch and one settlement. Score observable transfer and stale-owner refusal independently of process or replica count. |
| C02 | Require Linux, tool X, 2 CPUs, 4 GiB and network denial. Offer workers missing X or enforcement, then a matching one. Lose the observer at second 8 of a 10-second attempt. | No incompatible placement or controller execution. Adopt only the same verified execution. Deadline remains second 10. Uncertain side effects prevent redispatch. |
| C03 | Interrupt artifact upload, then retry. Disconnect subscriber at event N. Attempt cross-tenant read of the digest and a late completion from the wrong attempt. | No partial artifact is consumable. Verified bytes after retry. Authorized resume after N has no missing facts. Both unauthorized operations refused. |
| C04 | During cutover leave one claim or accepted request unresolved. Then quiesce, verify history access and switch once in a test environment. | First cutover blocked with affected identity. Second has one active intake and accessible old history, with zero replay of old effects. |

**S06 · Uncertain-launch barrier.** Submit key K to a runner using an observable execution peer. The peer records the reserved identity, begins the first held check, signals “begun” and withholds its start acknowledgment. Make lookup of the launch evidence unavailable. Require a public pending/dispatching receipt with no confirmed run at this instant. Interrupt the submitting owner and replay K during recovery with evidence still unavailable. Observe the recovered owner revisit K while the peer counts exactly one launch. Now make the original identity, generation, trigger and start evidence readable and release the held check. A target with indivisible launch and confirmation may instead demonstrate that stronger guarantee by loss of the client reply immediately after confirmed launch, then restart and replay K with exactly one execution. Mark the uncertain window unverified if neither boundary can be demonstrated.

### 9.5 Reproducible compatibility fixtures

The following files contain only public-format test data. For Goobers command examples that omit the executable name, prepend `goobers`. Use a fresh copy of the original input for every negative case.

**G01 · Offline smoke test.** Use an empty temporary path ROOT outside any repository with Git on PATH. With no provider or model credentials, run `goobers init --demo ROOT`, `goobers validate --json ROOT` and `goobers run demo ROOT`. Expect zero exits, zero validation errors, one completed run with curate → implement → review → review-verdict/pass → merge-preview, a mock preview and no external write. Confirm the ID and phase with `goobers runs list --json ROOT` and `goobers trace --json ID ROOT`.

**G02 · Small independent definition.** Add only the following UTF-8 data as `config/gaggles/demo/workflows/probe.yaml` in that disposable root. The portable equivalent has two scratch checks invoking Git's version query, separated by a successful-status gate.

```yaml
apiVersion: goobers.dev/v1alpha1
kind: Workflow
dslVersion: "2.0"
metadata: {name: probe}
spec:
  gaggle: demo
  triggers: [{type: manual}]
  start: inspect
  tasks:
    - name: inspect
      type: deterministic
      goal: Identify Git.
      run: {command: [git, --version], workspace: scratch}
      next: check
    - name: record
      type: deterministic
      goal: Confirm the tool is still available.
      run: {command: [git, --version], workspace: scratch}
  gates:
    - name: check
      evaluator: automated
      automated: {check: status-equals, params: {equals: success}}
      branches: {pass: record, fail: "@abort"}
```

- Validate normally (zero errors, a manual-trigger warning is acceptable). `goobers workflow show --dot probe ROOT` must show inspect → check, pass → record, fail → abort, record → complete. `goobers run --request-id a17 demo/probe ROOT` twice returns exit 0 and the same run. Verify one inspect attempt, one pass and one record attempt in that run's history. Replayed progress text alone is insufficient evidence. Reuse a17 for `demo/demo` and expect exit 1, no added run.
- **G03 · Terminal paths.** In separate copies or with fresh keys, change only `equals` to `failure`. Expect exit 1, aborted, no record. Restore the original and set `branches` to `{pass: "@escalate", fail: record}`. Expect exit 3, escalated, no record.
- **G04 · Validation failures.** Begin with G02 for each edit and run `validate --json`. Delete the version → DVL001. Set it to `"3.1"` without opt-in → DVL011. Change the pass target to `unknown` → WF004. Remove fail → WF007. Expect exit 1, `ok: false`, positive error count and an affected document per edit.
- **G05 · Placement.** Validate original G02 using `goobers validate --target cloud --format json ROOT` against the implicit local inventory. Legacy result is exit 1, `cloudReady: false`, RUNTIME003 for the pin and RUNTIME002 for host placement. A more capable target must still identify incompatible host placement.
- **G06 · Result compatibility.** Replace inspect's command with a fixture executable that exits 0 and writes the supplied JSON to `GOOBERS_INPUT_RESULTFILE`. Set `inputs.resultFile` to `answer.json`. For `{"n":2}` observe numeric output 2, for `{"noWork":true}` observe no record and no-work, for no file observe missing_result_file. Set `expectedOutputs: ["n"]` (keep the quotes so the YAML value stays a string) and return `{}`. Expect 2.0 to complete and opted-in 3.1 to fail the stage with `missing_expected_outputs`, then abort at the gate.

**Reserved-field controls for G06.** Restore G02 for each trial, with only inspect replaced by the result-file fixture from G06. Leave the original success gate and no retry policy. Return the following exact JSON with process exit 0, then return the same bytes with exit 7.

```json
{"n":2,"errorCode":"ISSUE_OVER_SCOPE","errorMessage":"split item","errorRetryable":false}
```

On both paths retain numeric `n` and exclude all three error fields from scalar outputs. Exit 0 gives success, no error, one pass and one record. Exit 7 gives failure with code ISSUE_OVER_SCOPE, message “split item” and retryable false, bypasses evaluation and escalates (CLI exit 3). With only `errorRetryable` changed to true and exit 7, keep the typed error and take the normal fail branch to abort (CLI exit 1). With only `{"n":2}` and exit 7 expect nonzero_exit and abort. Compare the resulting routes even when a journal projection omits retryability.

**G07 · Client round trip.** Under authenticated test intake POST `/api/v1/triggers` with key k7 and body `{"gaggle":"demo","workflow":"probe","requestId":"k7"}`. Inspect receipt to dispatch, fetch run and resume its events. Compare stage order, phase and artifact digest to G02. A different body key gives 400. A view-only principal cannot approve or cancel. Revalidate discovery with its ETag and expect 304 while unchanged.

**G08 · Compatibility qualification.** Score the frozen subset below and record wider compatibility as **pending**. No external instance, inventory, undocumented command options or private schema is assumed. The file includes enough data to compare this subset on both candidates. The complete family-level comparison in §6.4 needs separately sanitized historical inputs and is outside the synthetic score. No claim of drop-in compatibility follows from the subset.

Use G02 unchanged and the following three data files as an isolated read-only validation input, respectively `instance.yaml`, `config/manifest.yaml` and `config/gaggles/demo/gaggle.yaml`. Place G02 at its indicated path. The graph has exactly three nodes and the four edges in G02. Validate with no errors, compare before and after conversion, then run the positive and G03 terminal variants. No model, checkout, write to a forge or secret is required.

```yaml
apiVersion: goobers.dev/v1alpha1
kind: Instance
repos: []
runConditions: {maxParallelRuns: 1}
```

```yaml
apiVersion: goobers.dev/v1alpha1
kind: Manifest
metadata: {name: mill}
spec: {instance: {name: mill, environment: dev}, gaggles: [demo]}
```

```yaml
apiVersion: goobers.dev/v1alpha1
kind: Gaggle
metadata: {name: demo}
spec:
  project: {provider: github, owner: demo, name: offline, branch: main}
  backlog: {provider: github, project: demo/offline}
  isolation: {namespace: gaggle-demo}
```

For the independent wire-format subtest, decode and re-emit each of the following closed JSON examples without executing it. Compare parsed fields, values, types and ordering within arrays. Object key order and whitespace are immaterial. These are an invocation, result with artifact pointer, and verdict. The path is a synthetic absolute workspace. The artifact bytes are the P04 vector.

```json
{"taskId":"inspect","attempt":1,"workflowId":"probe","dslVersion":"2.0","runId":"11111111111111111111111111111111","gaggle":"demo","goal":"Identify Git.","workspace":"/fixture/work","repoRef":{"provider":"github","owner":"demo","name":"offline","branch":"main"},"limits":{"maxDurationSeconds":600},"inputs":{"label":"007"}}
```

```json
{"status":"success","outputs":{"count":2,"ok":true,"label":"007"},"artifacts":[{"path":"artifacts/sample","digest":"sha256:ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad","mediaType":"text/plain","size":3,"integrity":"derived"}],"integrity":"derived"}
```

```json
{"decision":"needs-changes","findings":[{"severity":"warning","message":"Add the missing example."}]}
```

Reject a zero attempt, a result with a nested object as count, a failure without error, an artifact path escaping the run or an unknown verdict decision. The portable adapter may translate public records but cannot invent dropped data on re-export.

**F01 · Open Factory fixture.** Use this `factory.yaml`. Provide `workers/lead/worker.md` and `workers/reader/worker.md`, each beginning with a line of three hyphens, a line `workerRole: foreman` or `workerRole: review` respectively, a second fence and the body “Follow the assigned stage.” Bind model fixture to a scripted peer, provide the secret name fixture through a fake resolver and allow two visits per stage. Inspect resolved **names only**. The reader initially omits its secret list.

```yaml
schemaVersion: "0.1"
name: Paper mill
repositories: [{owner: demo, name: offline}]
secrets: [fixture]
workerDefaults: {model: fixture, secrets: [fixture]}
blueprint:
  worker: lead
  start: {to: outline}
  stages:
    outline:
      worker: lead
      prompt: Name a document.
      to: inspect
    inspect:
      worker: reader
      prompt: Review the document title.
      gates:
        confirm: {prompt: "Accept the title?", outputs: "yes or no"}
      to:
        - {stage: end, when: "confirm is yes"}
        - {stage: outline, when: "confirm is no"}
```

Expect an inline outline and delegated inspection. Script title A, answer no, title B, answer yes. Expect two inspections, two separate waits and one completion. Decisions are recorded worker choices on the supplied answers. No provider writes. The reader inherits exactly the name `fixture`.

**F02 · Defaults and invalid definitions.** Independently add a second foreman, a `spawnableBy` list, an undeclared worker, a start edge to end, or remove every path to end. Each must fail before execution. In a separate valid copy set `secrets: []` in the reader frontmatter. The reader now has zero secret names while lead still inherits fixture. Removing that override restores the inherited name. With the blueprint removed, add worker `peer` using the reader’s original file. By default lead may spawn reader and peer may not. Set `spawnableBy: []` on reader and expect both spawn requests to be refused.

In a fresh copy without the blueprint, add `automations/triage/automation.md` with the following contents. Bind the synthetic provider and its event keys to a test peer.

```markdown
---
triggers:
  - provider: fixture
    event: received
    filter: {project: demo, kind: issue}
---
Read the incoming item.
```

Send `{project: demo, kind: issue, action: opened}` and then change only action to `closed`, with a fresh delivery ID each time. Both reach lead exactly once. Repeat the original with only project changed to `elsewhere`, then with only kind changed to `review`. Neither reaches any worker.

**Release evidence.** A format-schema check proves shape only. Require separate execution evidence per promised profile, a comparison of external effects, recovery and refusal results on the exact candidate, full local project checks and independent review before landing. No test here authorizes live provider changes.
