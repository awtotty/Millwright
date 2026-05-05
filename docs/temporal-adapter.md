# Temporal adapter plan

This document plans a Temporal-backed runtime adapter for Millwright factories. It is the planned v0.6 milestone.

## Goal

Run local Millwright workflows defined as portable `Blueprint` + `Factory` artifacts on Temporal, while keeping the built-in local runner small and keeping protocol semantics runner-agnostic.

Primary near-term use case:

```bash
mw temporal run /workspace/.millwright/bundles/local-feature-fix-loop \
  --input '{"repo_path":"/workspace/fml","request":"..."}'
```

Temporal should provide orchestration, retries, visibility, cancellation, and workflow history. Millwright should provide artifact validation, scheduling semantics, capability/provider bindings, input/output materialization, and run artifact conventions.

## Non-goals

- Do not make Temporal the protocol source of truth.
- Do not require users to write Temporal workflow code for each Blueprint.
- Do not generate custom Temporal workflows in the first version.
- Do not add production-hosting abstractions to the core local runner.
- Do not implement all Temporal features as protocol concepts.

## Proposed architecture

Start with a generic Temporal adapter runtime:

```text
Factory/Blueprint artifacts
  -> Go SDK load/normalize/validate
  -> generic Temporal workflow: RunFactoryWorkflow
  -> per-step Temporal activities: InvokeProviderActivity
  -> Millwright-compatible run directory + Temporal history
```

### Components

```text
cmd/mw/                       integrated CLI surface (`mw temporal ...`)
sdk/go/temporaladapter/       reusable adapter package
```

Decision: implement integrated CLI commands from the start while keeping Temporal-specific logic isolated in `sdk/go/temporaladapter/`.

## Implementation decisions for first build

These decisions are settled for the initial implementation:

1. Implement integrated CLI commands under `mw temporal ...`; do not create a separate `mw-temporal` binary.
2. Use `temporal server start-dev` as the only supported local Temporal setup for v0.6.
3. `mw temporal run` loads, resolves, normalizes, and validates artifacts before starting the workflow.
4. Temporal workflow receives normalized Factory/Blueprint JSON plus run input; it does not read artifact files from disk.
5. Temporal workflows orchestrate deterministic state only; filesystem writes and provider invocation happen in activities.
6. Large logs/artifacts stay in `.millwright/runs/...`; Temporal history stores small payloads, summaries, paths, and Millwright error metadata.
7. Temporal is an optimistic candidate for the future default local runtime, pending dogfood.
8. `mw run` dispatches to Temporal when `Factory.spec.runtime.target == "temporal"`; otherwise it uses the local Go runner fallback for now.

## Commands

Initial CLI surface:

```bash
mw temporal worker [--address localhost:7233] [--namespace default] [--task-queue millwright-local]
mw temporal run <factory-or-dir> [--input '<json>'] [--address localhost:7233] [--namespace default] [--task-queue millwright-local]
```

Flag defaults:

- `--address`: `localhost:7233`
- `--namespace`: `default`
- `--task-queue`: `millwright-local`
- `--input`: same default-input behavior as `mw run` (`input.json`, then `input.sample.json` next to the target artifact)

`mw temporal run` should print at least:

```text
started temporal workflow: <workflow-id>
run dir: .millwright/runs/<run-id>
```

When completed synchronously in v1, it may also print final phase/output like `mw run`.

Decision: no separate `mw-temporal` binary for the first implementation.

## Local Temporal setup

Expected local bootstrap:

```bash
temporal server start-dev
mw temporal worker --task-queue millwright-local
mw temporal run /workspace/.millwright/bundles/local-feature-fix-loop \
  --input '{"repo_path":"/workspace/fml","request":"..."}'
```

Temporal UI is available from the dev server and should be the primary live visibility surface. Millwright run directories remain the portable local artifact surface.

## Semantic mapping

| Millwright | Temporal |
|---|---|
| Blueprint workflow | Generic workflow interpreter |
| Step | Activity invocation |
| `needs` | Workflow scheduling/dependency ordering |
| `if` | Workflow branch before activity scheduling |
| `retry.max_attempts` | Activity retry policy maximum attempts |
| `retry.delay_ms` | Activity retry initial interval |
| provider timeout | Activity start-to-close timeout |
| Factory provider binding | Activity provider config |
| provider invocation | Activity implementation |
| `for_each` | Sequential activity loop initially |
| run record | Millwright run dir + Temporal workflow history |
| step output | Activity result persisted into workflow state |
| step logs | Activity logs + Millwright step files |
| cancellation | Temporal workflow cancellation |

## Factory runtime config

Temporal-specific runtime config lives in `Factory.spec.runtime`:

```json
{
  "runtime": {
    "target": "temporal",
    "address": "localhost:7233",
    "namespace": "default",
    "task_queue": "millwright-local"
  }
}
```

CLI flags override factory runtime values. Missing values use CLI defaults.

For the first implementation, `mw temporal run` may run any valid Factory/Blueprint target even if `runtime.target` is `local`. `mw run` dispatches to Temporal when `runtime.target` is `temporal`; otherwise it uses the local Go runner fallback. For local Temporal addresses, `mw run` auto-starts `temporal server start-dev` and an in-process Millwright worker when needed. A future dogfood pass may make Temporal the default when no explicit local target is set.

## Execution model v1

### Workflow: `RunFactoryWorkflow`

Inputs:

```json
{
  "factory": { "...": "normalized Factory artifact JSON" },
  "blueprint": { "...": "normalized Blueprint artifact JSON" },
  "input_json": "{...}",
  "runs_root": "/workspace/.millwright/runs",
  "provider_files": [],
  "provider_dirs": [],
  "workflow_id": "mw-...",
  "task_queue": "millwright-local"
}
```

Workflow inputs must be JSON-serializable and deterministic. Avoid passing open file handles, runtime clocks, process env snapshots, or unbounded logs into workflow state.

Responsibilities:

1. Receive normalized Factory/Blueprint artifacts from the CLI.
2. Validate run input against Blueprint input schema if deterministic; otherwise rely on CLI validation.
3. Schedule steps according to Millwright semantics.
4. Resolve expressions before each activity.
5. Invoke activities for filesystem/run-record creation and provider execution.
6. Store small step outputs in workflow state.
7. Materialize final output through an activity.
8. Return run metadata and final output summary.

Decision: the CLI loads, normalizes, validates, and resolves artifact files before starting the Temporal workflow. The workflow receives normalized artifact JSON rather than reading factory/blueprint files from disk. This keeps workflow execution more deterministic and replay-safe.

### Activity: `InvokeProviderActivity`

Inputs:

```json
{
  "capability": "agent.code",
  "step_id": "implement",
  "run_dir": "...",
  "step_dir": "...",
  "provider_binding": { "provider": "claude-cli-command", "config": {} },
  "factory_vars": {},
  "input": {}
}
```

Responsibilities:

1. Resolve provider using existing provider registry logic.
2. Enforce read-only policy before provider invocation when applicable.
3. Invoke provider.
4. Persist provider output/log artifacts under the Millwright run directory.
5. Return outputs/artifacts/error info to workflow.

Additional activity helpers may be added for run lifecycle work:

- `CreateRunActivity`
- `PersistStepActivity` or step persistence inside `InvokeProviderActivity`
- `MaterializeOutputActivity`

## Reuse from existing implementation

Reuse directly where possible:

- artifact loading/normalization/validation
- schema validation
- expression interpolation/fallbacks
- provider registry
- command provider loading/discovery
- local shell provider
- policy helpers (`read_only`, write/read capability overrides)
- run directory writer conventions

Likely refactor needed:

- extract scheduling/execution planning from `sdk/go/runner/run.go` so Temporal and local runner share semantics without sharing orchestration mechanics.
- separate provider invocation from local runner step loop.
- expose helpers for resolving factory directory targets and default input files if needed.

## Run artifacts and logs

Temporal history is not a replacement for Millwright run artifacts. The adapter should still write:

```text
.millwright/runs/<run-id>/
  run.json
  invocation.json
  output.json
  events.jsonl
  steps/<step-id>/
    input.resolved.json
    output.json
    logs.txt
    trace.log
    attempts/<nn>/...
```

Temporal adds:

- workflow execution id
- activity attempt history
- cancellation/failure visibility
- local UI inspection

The run record should include Temporal metadata, for example:

```json
{
  "status": {
    "runtime": {
      "type": "temporal",
      "workflow_id": "...",
      "run_id": "...",
      "task_queue": "millwright-local"
    }
  }
}
```

## Error model

Preserve Millwright error codes where possible:

- `MISSING_PROVIDER_BINDING`
- `UNSUPPORTED_PROVIDER`
- `READ_ONLY_POLICY_VIOLATION`
- `PROVIDER_INVOCATION_FAILED`
- `SHELL_COMMAND_FAILED`
- `OUTPUT_MATERIALIZATION_FAILED`
- `WORKFLOW_SCHEDULE_FAILED`

Temporal activity failures should carry Millwright error metadata so repair loops do not depend on Temporal-specific messages.

## Retry behavior

Map step retry metadata to Temporal activity retry policy:

```json
{
  "retry": {
    "max_attempts": 2,
    "delay_ms": 250
  }
}
```

Temporal mapping:

- `MaximumAttempts = max_attempts`
- `InitialInterval = delay_ms`
- use no exponential backoff initially unless explicitly added later

Decision: Temporal activity retry policy owns step retry for the adapter. Do not wrap provider invocation in an additional local retry loop inside the activity unless a provider explicitly implements its own internal retry for provider-specific reasons.

## `for_each` behavior

v1 should preserve current local-runner behavior:

- evaluate `for_each` at step execution time
- execute child steps sequentially
- deterministic expanded step ids: `<loop_id>_<index>_<child_id>`

Later:

- optional Temporal child workflows or concurrent activities for fanout
- only after protocol defines concurrency semantics clearly

## Read-only policy

The adapter should enforce Millwright `Factory.spec.policy.read_only` before scheduling a write-capable activity. This should remain a Millwright semantic, not a Temporal concern.

## Provider discovery

Initial behavior should match local runner:

- factory-local `providers/` directory auto-discovery
- explicit provider file/dir flags if exposed
- built-in `local-shell`

## Conformance

The adapter should consume existing conformance fixtures where practical:

- artifact fixtures under `protocol/conformance/artifacts`
- execution fixtures under `protocol/conformance/execution/fixtures`

Initial Temporal execution conformance target:

- `for-each-sequential`
- `for-each-empty`
- `read-only-violation`
- `missing-provider-binding`
- `unsupported-provider`

## Milestones

### T0 — Spike

- Add Temporal SDK dependency.
- Add `mw temporal` command skeleton in `cmd/mw`.
- Connect to local Temporal dev server.
- Start worker and run a hello workflow unrelated to Millwright artifacts.

Definition of done:

- `mw temporal worker` connects to `temporal server start-dev`.
- `mw temporal run --hello` or equivalent test path starts and completes a Temporal workflow.
- No Millwright protocol semantics are changed.

### T1 — Generic factory workflow, sequential only

- Implement `RunFactoryWorkflow`.
- CLI loads/normalizes/validates factory + blueprint and starts workflow with normalized JSON.
- Execute sequential simple workflows via `InvokeProviderActivity`.
- Support `shell.exec` and command providers.
- Write Millwright-compatible run directories.

Definition of done:

- `mw temporal run examples/hello-shell` succeeds.
- `mw temporal run examples/command-provider-echo` succeeds.
- Run directory contains `run.json`, `invocation.json`, `events.jsonl`, per-step `input.resolved.json`, `output.json`, `logs.txt`, and `trace.log`.

### T2 — Millwright semantics parity baseline

- Support `needs`, `if`, output expressions, and output materialization.
- Support step retry mapping to Temporal activity retry policy.
- Support `for_each` sequential expansion.
- Support read-only policy enforcement.
- Pass current execution conformance fixtures.

Definition of done:

- Temporal adapter passes execution fixtures under `protocol/conformance/execution/fixtures`.
- Retry behavior is driven by Temporal activity retry policy, not an inner local retry loop.
- Failed workflow/step execution persists top-level run failure state before completion.
- Millwright error codes are preserved in returned failures and run artifacts.

### T3 — Local dogfood

- Run `/workspace/.millwright/bundles/local-feature-fix-loop` through Temporal.
- Compare observability and failure behavior with built-in local runner.
- Identify which local-runner features can stop evolving.

Definition of done:

- Local feature/fix loop can complete on Temporal using command providers.
- Temporal UI shows useful workflow/activity history.
- Millwright run files remain sufficient for post-run inspection and agent repair loops.

### T4 — CLI integration decision

- Document install/dev setup.
- Add examples.

## Design guardrails

- Temporal adapter must not redefine protocol semantics.
- Protocol artifacts remain portable JSON.
- Temporal-specific configuration should live in Factory runtime/config, not Blueprint intent.
- Keep local runner as small reference runner.
- Use conformance fixtures to prevent divergence.

## Implementation guidance for Codex/GPT agents

Start by implementing T0 and T1 only. Avoid attempting full semantic parity in the first pass.

Recommended order:

1. Add Temporal SDK dependency.
2. Add `sdk/go/temporaladapter` package with minimal worker/client helpers.
3. Add `mw temporal worker` and `mw temporal run` command parsing.
4. Implement hello workflow to prove Temporal connectivity.
5. Implement CLI artifact loading/normalization/validation for `mw temporal run`.
6. Implement sequential workflow execution for simple shell/provider steps.
7. Reuse existing provider registry and command provider loading where possible.
8. Write Millwright-compatible run files through activities.
9. Add tests that do not require a live Temporal server for pure helpers; keep live Temporal tests opt-in.

Do not:

- move protocol semantics into Temporal-specific code unnecessarily.
- read artifact files from inside workflow code.
- put large provider logs into workflow state/history.
- replace `mw run` behavior in the first implementation.

## Remaining open questions

1. How much of `sdk/go/runner/run.go` should be refactored before the adapter, versus copied/adapted during the spike?
2. Should live Temporal integration tests be added behind an env var (for example `MW_TEMPORAL_TEST=1`)?
3. Which run-file writes should be separate activities versus folded into provider invocation activities?
