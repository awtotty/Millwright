# Temporal adapter

Temporal is the default local runtime for `mw run`. This adapter lets Millwright stay protocol-first while delegating orchestration mechanics to Temporal.

## Goals

- Run portable Blueprint + Factory artifacts on Temporal.
- Keep Millwright as the source of truth for artifact semantics, provider/capability bindings, policy checks, expression behavior, and run artifact conventions.
- Use Temporal for workflow/activity execution, retries, cancellation, history, and local UI visibility.
- Avoid growing Millwright into a custom workflow engine.

## Current behavior

Normal local execution uses:

```bash
mw run <blueprint-or-factory-or-dir>
```

For local Temporal addresses, `mw run` auto-starts:

```bash
temporal server start-dev
```

and an in-process Millwright worker when needed. Advanced users can still run a worker explicitly:

```bash
mw temporal worker --task-queue millwright-local
mw temporal run <factory-or-dir> --task-queue millwright-local
```

## Factory runtime config

Factories can provide Temporal defaults in `spec.runtime`:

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

Blueprint-only runs use the same local defaults.

## Implementation shape

Current Go implementation:

```text
cmd/mw
  -> sdk/go artifact loading/normalization/validation
  -> sdk/go/adapters/temporal workflow/client/worker
  -> sdk/go/execution shared execution/reference helpers
```

Planned package restructure:

```text
sdk/go/execution/           shared Go execution semantics and provider helpers
sdk/go/adapters/temporal/   Go Temporal adapter
```

Each SDK should remain standalone for its ecosystem. TypeScript users should not need Go runtime packages.

## Semantic mapping

| Millwright | Temporal |
|---|---|
| Blueprint workflow | Generic workflow interpreter |
| Step | Activity invocation |
| `needs` | Workflow scheduling/dependency ordering |
| `if` | Workflow branch before activity scheduling |
| `retry.max_attempts` | Activity retry policy maximum attempts |
| `retry.delay_ms` | Activity retry initial interval |
| provider timeout | Activity start-to-close timeout/provider timeout config |
| Factory provider binding | Activity provider config |
| provider invocation | Activity implementation |
| `for_each` | Sequential expansion initially |
| run record | Millwright run dir + Temporal workflow history |
| step logs | Millwright step files + Temporal activity history |
| cancellation | Temporal workflow cancellation |

## Determinism and payload rules

- CLI loads, resolves, normalizes, and validates artifacts before starting the workflow.
- Workflow input receives normalized Factory/Blueprint JSON.
- Workflow code should avoid filesystem reads, process environment reads, clocks, or other nondeterministic behavior.
- Filesystem writes and provider invocation happen in activities.
- Large logs/artifacts stay in `.millwright/runs/...`; Temporal history should store small payloads, summaries, paths, and error metadata.

## Run artifacts

Temporal history is not a replacement for Millwright run artifacts. Runs still write:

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

## Retry behavior

Temporal activity retry policy owns step retry for the adapter:

```json
{
  "retry": {
    "max_attempts": 2,
    "delay_ms": 250
  }
}
```

Mapping:

- `MaximumAttempts = max_attempts`
- `InitialInterval = delay_ms`

Provider scripts may still implement provider-specific internal retry, but the adapter should not wrap provider invocation in an additional local retry loop.

## Error model

Preserve Millwright error codes where possible:

- `MISSING_PROVIDER_BINDING`
- `UNSUPPORTED_PROVIDER`
- `READ_ONLY_POLICY_VIOLATION`
- `PROVIDER_INVOCATION_FAILED`
- `SHELL_COMMAND_FAILED`
- `OUTPUT_MATERIALIZATION_FAILED`
- `WORKFLOW_SCHEDULE_FAILED`

Failed workflow/step execution should persist top-level run failure state before completion.

## Conformance and remaining work

Immediate remaining work:

- Move packages to `sdk/go/execution/` and `sdk/go/adapters/temporal/`.
- Add Temporal execution conformance coverage for fixtures under `protocol/conformance/execution/fixtures`.
- Harden cancellation, failure, logging, and payload-size behavior.
- Reduce or unexport old in-process runner entrypoints after Temporal conformance coverage exists.

Design guardrails:

- Temporal adapter must not redefine protocol semantics.
- Protocol artifacts remain portable JSON.
- Temporal-specific config belongs in Factory runtime/config, not Blueprint intent.
- Keep shared Go execution helpers small and focused on protocol semantics.
