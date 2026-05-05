# Bootstrap targets

`mw` should bootstrap software factories onto existing execution systems while preserving portable Millwright protocol semantics.

Temporal is the default local runtime for developer machines and trusted workstations. For product, hosted, or production workloads, factories should often run on systems teams already use.

## Purpose

A bootstrap target turns `mw` protocol artifacts into runnable assets for a host system. SDK adapters may also embed the same protocol behavior directly into an application or workflow runtime.

Examples:

```bash
mw bootstrap github-actions ./mw.factory.json
mw bootstrap convex ./mw.factory.json
mw bootstrap docker ./mw.factory.json
mw bootstrap local ./mw.factory.json
```

## Host systems

Potential targets:

- GitHub Actions
- Convex workflow components
- Docker/Compose
- Kubernetes jobs/cronjobs
- Temporal
- Dagster
- Argo Workflows
- cloud worker platforms
- internal CI/orchestrator systems

## Delivery paths

```text
millwright artifacts -> CLI Temporal adapter -> local factory execution
millwright artifacts -> Go/TS/etc. SDK -> embedded factory execution
millwright artifacts -> bootstrap target -> generated host-system assets
```

The CLI remains the preferred standalone local interface. SDKs and bootstrap targets are the preferred integration path for existing applications, hosted systems, and workflow platforms.

## Division of responsibility

`mw` provides:

- blueprint/factory validation
- input/output contracts
- capability/provider bindings
- agent task structure
- artifact/run conventions
- generated glue code/config

Host workflow systems provide:

- scheduling
- durable execution
- retries
- queues
- concurrency
- production observability
- deployment lifecycle

### Semantic mapping guidance

Portable semantics should be defined once in protocol/SDK and mapped into host-native primitives by adapters:

- `for_each`: the Temporal adapter currently preserves sequential semantics; future adapters may map to host fan-out/map primitives when protocol concurrency semantics are explicit.
- `retry.max_attempts` / `retry.delay_ms`: adapters should map to host retry policies.
- `policy.read_only`: shared execution semantics enforce basic write-capability gates; adapters should map to host policy/permission controls where available.

This keeps local dogfooding practical while preserving the SDK-first, adapter-oriented architecture.

## Initial bootstrap idea

For a shell-based factory, `mw bootstrap github-actions` could generate:

```text
.github/workflows/<factory-name>.yml
```

For a Convex-backed factory, `mw bootstrap convex` could generate or scaffold:

```text
convex/millwright/<factory-name>.ts
```

These targets should preserve the protocol model while using the host system's native workflow primitives.

## Open questions

- Which bootstrap target should come first?
- Should bootstrap output be generated files, patches, or instructions?
- How much host-specific provider code should `mw` generate?
- How should generated assets stay linked to source `Factory` artifacts?
