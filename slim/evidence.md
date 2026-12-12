# Version 1 evidence guide

Target [portable factory revision 38d4069c4](https://github.com/Agent-Clubhouse/Goobers/blob/38d4069c4/docs/engine-spec/README.md), baseline `eabec8486`. Reproduce with the [comparison commands](README.md#reproduce-the-comparison). The JSONL report names the exact candidate and distinguishes individual public API checks, retained CLI checks and unverified legacy comparisons. Every reported pass requires all of its listed checks. A skip, timeout or missing check cannot score a pass.

**Infrastructure layer** covers sandboxing, hostile-code isolation and enforcement of network restrictions. The engine checks advertised worker capabilities for placement. No whole scenario in revision 38d4069c4 exclusively tests sandboxing. Mixed P10 and C02 still score their engine obligations and the report labels enforcement separately.

## Size and setup

Measured on darwin/arm64 with Go 1.26.11. `measure.py` counts physical Go source lines (including generated Go, comments and blanks) in the project packages selected by `go list -deps` for each command, excluding tests and external module source. Modules count distinct external module paths in that same build. The two legacy columns overlap.

| Metric | Goobers | Goobers Cloud | Slim |
| --- | ---: | ---: | ---: |
| Project Go lines in command | 547,308 | 389,856 | 52,567 |
| External Go modules | 128 | 138 | 23 |

The slim binary includes 2,853 new Go lines. The rest of its project source comes from reused packages. No module was added or removed from go.mod. The repository grows by the implementation, drivers, tests and examples. The standalone path selects about one tenth the Go source of the existing local CLI, with a smaller feature set. This measures code footprint. User effort, onboarding time, throughput and failure rates have no measured multiplier.

Starting from a checkout with Git and Go, the single-host demo takes two commands including the build. A separate distributed demo takes one more command with Python 3.11+. A pool also needs managed identities, a trusted network endpoint and provisioned workers. Retaining the original CLI for compatibility adds the existing command build. No migration has been attempted.

## What the driver observes

Each ID below maps to an external-package Go test with that suffix, except G01 which runs only the retained executable. The public CLI driver uses fresh temporary instances. The Go harness uses fresh private stores, synthetic Git histories, recording peers, observed event boundaries and a UTC clock initially at 2026-01-01 for clock tests. G07 uses actual wall time because it runs Git through the HTTP worker client. The demos add process-level observations. The harness drives the declared graph and injects peer replies. It does not provide fallback routes or retry failed operations on the controller's behalf.

| Case | Observable evidence or boundary |
| --- | --- |
| P01 | One inspected entry, one dispatch and one completion. |
| P02 | Counts 2 and 1 select report and skip. The proposed separate authoring simulator is unverified. |
| P03 | Duplicate, missing outcome, unresolved edge, undeclared role and closed cycle refuse activation. |
| P04 | Preserve string IDs and Boolean type, verify abc, refuse altered bytes and missing qualified output. |
| P05 | Show the path lacking ticket and report available key names on a dynamic miss. |
| P06 | No-work, failure, blocked and explicit abort prevent publication. Git checkpoints before a signaled session loss survive reopen. A preparation commit is excluded. |
| P07 | Policy attempts at 0, 2 and 4 seconds. Infrastructure caps of 2 and 3, with reset and ordinary backoff controls. |
| P08 | Two distinct candidates, two reviews and one check. A shared visit cap prevents a third edit. |
| P09 | Concurrent keys and replay preserve identity. Actor and payload conflicts fail. |
| P10 | Tool, grant, integrity and placement checks plus synthetic worker-local credential use. Isolation enforcement belongs to the infrastructure layer. |
| P11 | Duplicate cancellation and late completion yield a single cancellation and no successor. |
| P12 | Equal projected routes on two inventories. Removal of count-reader blocks read. |
| E01 | Claim, maker, independent review and test on a pinned head, then push and draft 31. Empty selection stops before maker. |
| E02 | Provider stores the effect before withholding its reply. Close and reopen the owner, query with and without evidence, then recover by lookup. |
| E03 | Refuse stale, cancelled, unapproved, wrong-reviewer or unresolved work. Enqueue once and close only on confirmation. |
| E04 | Git archives of B and H1 exclude uncommitted files. A second worker receives H1 by digest. Substitution is refused. |
| E05 | Occurrence-specific human replies, conflicts, replay and unauthorized decisions. |
| E06 | Two held assignments before a failure. Test all three settlement policies and ordered join. |
| E07 | Selection and roster artifact slots, exact frozen result arrays, restart with z in flight, invalid and empty data. |
| E08 | One trusted read-only callback, no parent token in the child, refusal of recursion and late reply after cancellation. |
| E09 | Exact issue selection on two provider doubles. Capability lists distinguish code from backlog authority. No live credential exchange. |
| S01 | Good pin remains after bad reload. Queued runs use the old prompt and observe current revocation. |
| S02 | Expire a 30-second claim at second 31, fence stale completion and release. Withheld remote proof prevents dispatch. |
| S03 | Coalesced and retained intervals, recovery at 00:31 and exclusion of a disabled interval. |
| S04 | Count active plus pending capacity, refill one, then pause intake. |
| S05 | Signed delivery, replay, conflict, invalid signature and project filter. One subscriber per factory. |
| S06 | Recover a wait twice. Separately inspect unconfirmed dispatch before replay, then confirm the original attempt. |
| L01 | Exclusive local owner, re-openable receipt and retained status after pause. |
| L02 | Restore a copied store. Refuse future version, missing state, interrupted migration marker or corrupt digest. |
| C01 | Two sequential controller handles share one volume. Old-owner operations fail on both sides of dispatch. The process demo separately kills the owner. |
| C02 | Placement refusal, same execution adoption at second 8, unchanged deadline at 10 and no unsafe retry. Network enforcement belongs to the infrastructure layer. |
| C03 | Truncated request, complete retry, wrong identity, stale token, authorized digest and event cursor. |
| C04 | Refuse retirement with a pending key. After drain, retire once and open a separate store with old history readable. Manual switch only. |
| F01 | Scripted title A and B, inline and delegated jobs, inherited secret name, two human waits and recorded semantic choices. |
| F02 | Independent invalid edits, empty override, default and disabled spawning and wildcard automation filters. |
| G01 | Original CLI initializes a disposable demo, validates it and verifies the completed mock preview and trace. |
| G02 | Retained CLI checks DOT and replay. Slim additionally executes the three-node probe. |
| G03 | Retained CLI exits 1 and 3. Both paths check aborted and escalated phases without record. |
| G04 | Original CLI supplies DVL001, DVL011, WF004 and WF007. Slim independently refuses the four invalid definitions. |
| G05 | Original cloud validation supplies RUNTIME003 and RUNTIME002. Slim checks target tools separately. |
| G06 | Compare result-file types, no-work, absent files, expected outputs, reserved errors and nonzero exits. |
| G07 | Loopback authenticated triggers, dispatch receipt, status, resumed events and digest, view restrictions and discovery ETag. |
| G08 | Frozen manifest and probe on the original CLI, converted probe and terminal variants, embedded schema validation and JSON round trips. Broader historical qualification remains pending. |

## Limits on the comparison

- The slim score covers the branch as a whole. G01 depends on the original CLI. G02–G06 and G08 combine retained CLI evidence with checks of the slim path. G07 exercises the new HTTP subset. Neither the legacy binary nor the whole repository shrank.
- The separate stock comparison drives P01–P03, G01–G06 and the frozen G08 CLI fixture. For remaining IDs the report records unverified stock behavior. Existing unrelated unit tests do not establish those black-box results.
- The advanced tests use controlled peers and the embedding API. They demonstrate decisions made from supplied evidence. They do not prove provider truthfulness, high availability, cloud readiness for production or parity with an operational customer instance.
- There is no claim of migration safety, full v0.1 resource support, full Goobers compatibility or deployment qualification. Independent review and further changes would be needed before considering adoption.
