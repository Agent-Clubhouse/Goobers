# Slim Goobers

Version 1 is an experimental Goobers runner. One Go executable can validate a factory, run it locally, or coordinate pull workers. It reuses the versioned Goobers workflow compiler, branch resolution, expected-output rules, selection and roster validators, canonical JSON, platform locks and atomic file replacement. Existing instances and the original commands stay in place.

## Try it

From a checkout with Git and the Go version in [go.mod](../go.mod), build locally and run the offline demo.

```sh
go build -o bin/slim ./slim/cmd
bin/slim demo
```

The demo creates two commits in a disposable repository. A maker, reader and checker exchange the same verified Git archive. A recording provider stores a synthetic draft PR for issue 7 and drops the reply. The controller reopens its journal and recovers PR 31 by lookup. The only simulated product writes are the push and draft. There is no real forge, model call or cloud account.

For a real **process** test, run `python3 slim/demo.py` after the build. It starts an authenticated loopback controller and two distinct worker processes. One runs the first Git command. The driver kills its own controller, reopens it, replays the request and starts a second worker for the last command. It checks the receipt, both worker names and a single completion. A second run loses a confirmed worker, waits for the original deadline and verifies a replay-safe retry and a refused stale result. The Python standard library is only needed for the drivers.

### Use a Goobers definition

```sh
store=$(mktemp -d)
bin/slim plan slim/examples/probe.yaml
bin/slim run slim/examples/probe.yaml "$store" k1
bin/slim status "$store" k1
```

Repeat the same run command to inspect or resume the original request. A new key admits a new run. Store one factory per private directory. Keep the directory outside any source checkout. A local run can also pick up earlier work from that factory. `status` and `decide` open the store exclusively. Use the authenticated API while a server owns it.

The bundled probe is a Goobers manual workflow. The standalone reader covers deterministic scratch argv, result files, timeouts, expected outputs and status-equals gates. Only `["git","--version"]` is approved by default. Set `SLIM_COMMANDS` to a JSON array of exact trusted argv arrays to replace that list. The executable runs in a temporary directory with an empty environment except for the requested result-file path. It has the worker's OS privileges. Approval of an interpreter or script requires trusting the executable, script and host. Run broader workflows and manage existing instances with the original `goobers` CLI.

### Use an Open Factory

```sh
bin/slim plan slim/examples/paper/factory.yaml
```

The reader targets the [Open Factory v0.1 specification](https://github.com/warpdotdev/open-factory-spec/blob/a2e08ab586c0c962b19a74cec89781c8bd6f88fa/SPEC.md). This profile accepts flat blueprints, inline or file prompts, worker instructions, model defaults, replacement secret-name lists, ordered worker choices, one unconditional yes/no question per stage, and a two-visit bound. Without a blueprint it exposes sibling spawn permissions and a single filtered automation through the API. A logical inline role carries no persistent model session. There is no general support for nested scopes, runner installation, repository checkout, harness overrides, skills, scoring or benchmarks.

A trusted worker may bind `SLIM_MODEL` to an absolute executable. It receives a JSON `slim.Job` on stdin, including role instructions, stage, inputs, visit and deadline, and emits one JSON `slim.Result`. A semantic routing job supplies ordered `Stage.Choices`. Return the exact selected `When` in `Choice`. Never infer approval from a missing choice. The local CLI supports one secret name per role, resolved by the worker from its explicitly configured `SLIM_BINDINGS` JSON map. Only that value goes to the peer as `SLIM_SECRET`. Use synthetic data for the comparison. The echo check is a guardrail for trusted peers. It cannot prevent exfiltration or transformed secrets.

For a scripted example, the worker can use the included Python peer and an ephemeral synthetic binding. Each of the first two runs stops at a human wait and returns a nonzero exit. Run these commands individually.

```sh
export SLIM_MODEL="$PWD/slim/examples/paper/peer.py"
export SLIM_BINDINGS='{"fixture":"synthetic-only"}'
paper=$(mktemp -d)
bin/slim run slim/examples/paper/factory.yaml "$paper" paper
bin/slim decide "$paper" paper inspect/confirm 1 no
bin/slim run slim/examples/paper/factory.yaml "$paper" paper
bin/slim decide "$paper" paper inspect/confirm 2 yes
bin/slim run slim/examples/paper/factory.yaml "$paper" paper
```

At a wait, the local owner may answer with `bin/slim decide STORE KEY inspect/confirm 1 yes` and repeat `run`. The standalone trust model identifies this owner as the configured reader. In a server, the name comes from the authenticated operator binding. Decisions bind to the visit, so old replies cannot settle a later question.

### Split execution across machines

`bin/slim serve FILE STORE KEY` opens the controller, admits a request and prints its random loopback address. Configure `SLIM_PEERS` with a JSON array of unique names and independently generated tokens. Each entry has `Name`, `Token`, and optionally `Operator` or `View`. Absence of either role gives worker-only access. See [demo.py](demo.py) for ephemeral bindings. Set `SLIM_TOKEN` on a worker and use `bin/slim worker URL` for one poll. A supervisor may repeat polls. The controller never executes a task. The reference command uses one common worker profile. The Go API accepts operator-attested resources per peer.

For a remote pool mount `Controller.Handler` on a TLS server or use an authenticated TLS gateway on the controller host. Only numeric loopback addresses accept cleartext in the client. The library serves one trust domain per handler and store. Operators use POST `/submit`, `/events` (exclusive `After` cursor), `/decide` and `/cancel`. The Goobers HTTP subset supports keyed triggers, receipt status, run status, bounded JSON events, digest reads and conditional discovery. Full Goobers discovery, SSE and administrative APIs remain in the existing product.

## Operational limits

- One controller holds an OS lock. Each transaction verifies the version and checksum, then replaces the state file atomically before acknowledging. Artifacts are written by content digest before the referencing transition. A crash can leave unreferenced files. Restore a quiescent copy with its owner file and digest files. A missing state file, unfinished migration marker, bad checksum, unsupported version or damaged referenced artifact blocks recovery.
- The store rewrites all history on mutations and verifies stored evidence on open. It is suitable for a small factory. It has no compaction, replication, automatic cross-host failover or multi-region lease manager. The controller must reopen the same local volume. Cloud readiness here means an authenticated worker protocol exercised on local services. No service was deployed or tested on a cloud.
- A request binds caller, key and payload to a frozen plan. Dispatch reserves an execution token before a reply. Worker confirmation is separate. A missed deadline permits another attempt only for an explicitly replay-safe stage with attempts left. Other lost attempts enter `uncertain`. Cancellation fences results and future work. It cannot kill an arbitrary remote process. Use side-effect-free workers. A reconnecting peer must retain its own job identity.
- Only an authenticated, trusted adapter should attest remote claims, resource enforcement, independent evidence, Git commits and provider receipts. Use `Publish` to record intent and query an uncertain result. Lost writes stay unresolved until proven. No generic exactly-once guarantee is possible. This branch includes local doubles only. The infrastructure layer supplies network enforcement and isolation for untrusted code. Live GitHub, Azure DevOps, external claim renewal, credential custody and cloud cutover require independent qualification.
- The small Go API exposes additional graph operations, scheduling, claim management and recovery used by the comparison. They require an embedding application to drive them. The CLI does not implement a full unattended scheduler. This adds a second execution path to maintain. The original engine remains necessary for features outside the supported profiles.

## Reproduce the comparison

Run from the repository root. Use a quiet machine for race tests.

```sh
go build -o bin/goobers ./cmd/goobers
python3 -B slim/compare.py > bin/comparison.jsonl
python3 slim/measure.py
```

The adapter runs external-package Go tests against the public runner API and subprocess checks against the retained CLI. The output labels the checks used for each ID. It reports unverified legacy cases separately. The first line identifies the revisions. Each following scenario line contains results and test observations. See [evidence.md](evidence.md) for what was exercised and the limits on interpreting the score.
