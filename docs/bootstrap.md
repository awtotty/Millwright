# Bootstrap targets

`orc` should bootstrap software factories onto existing execution systems without replacing the standalone local runner.

The local runner is a viable way to run factories on a developer machine or trusted workstation. For product, hosted, or production workloads, factories should often run on systems teams already use.

## Purpose

A bootstrap target turns `orc` protocol artifacts into runnable assets for a host system. SDK adapters may also embed the same protocol behavior directly into an application or workflow runtime.

Examples:

```bash
orc bootstrap github-actions ./orc.factory.json
orc bootstrap convex ./orc.factory.json
orc bootstrap docker ./orc.factory.json
orc bootstrap local ./orc.factory.json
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
orc artifacts -> CLI local runner -> local factory execution
orc artifacts -> Go/TS/etc. SDK -> embedded factory execution
orc artifacts -> bootstrap target -> generated host-system assets
```

The CLI remains the preferred standalone local interface. SDKs and bootstrap targets are the preferred integration path for existing applications, hosted systems, and workflow platforms.

## Division of responsibility

`orc` provides:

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

## Initial bootstrap idea

For a shell-based factory, `orc bootstrap github-actions` could generate:

```text
.github/workflows/<factory-name>.yml
```

For a Convex-backed factory, `orc bootstrap convex` could generate or scaffold:

```text
convex/orc/<factory-name>.ts
```

These targets should preserve the protocol model while using the host system's native workflow primitives.

## Open questions

- Which bootstrap target should come first?
- Should bootstrap output be generated files, patches, or instructions?
- How much host-specific provider code should `orc` generate?
- How should generated assets stay linked to source `Factory` artifacts?
