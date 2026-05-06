# Runtime model

Millwright is protocol-first. Runtime implementations execute portable Blueprint + Factory artifacts; they do not define protocol semantics.

## Default local runtime: Temporal

Current state: Temporal is the first/default local adapter. Millwright portability is considered fully proven only after the same protocol semantics are exercised through an additional non-Temporal adapter.

`mw run` uses the Temporal adapter for local execution. For local addresses, Millwright auto-starts the local Temporal dev server and an in-process Millwright worker when needed:

```bash
mw run ./factory-bundle
```

A Factory can provide runtime connection defaults:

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

If no Factory is present, `mw run` still uses the Temporal adapter with default local settings.

## What Millwright owns

Millwright owns:

- artifact loading, normalization, and validation
- Blueprint/Factory semantics
- provider/capability binding
- expression resolution
- policy checks
- run artifact layout under `.millwright/runs/`
- conformance fixtures and protocol compatibility

## What Temporal owns

Temporal owns local orchestration mechanics:

- workflow/activity execution
- activity retries
- cancellation
- workflow history
- worker dispatch
- local UI visibility

## Reference execution helpers

The Go SDK still contains shared execution helpers used by the Temporal adapter and conformance tests. These helpers are not intended to become a separate product runtime. They should stay small and focused on protocol semantics.

## Guardrails

Avoid adding these to Millwright's own runtime code:

- distributed queues outside adapter integrations
- production cron scheduling
- durable retry engines independent of host runtimes
- hosted observability stacks
- multi-tenant worker platforms
- broad workflow-engine feature sets

If a feature belongs to orchestration, prefer mapping it to Temporal or another host adapter instead of expanding Millwright's custom execution code.
