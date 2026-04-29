# Bootstrap targets

`orc` should bootstrap software factories onto existing execution systems rather than becoming a full production workflow engine itself.

The reference local runner is useful for development and dogfooding, but production factories should often run on systems teams already use.

## Purpose

A bootstrap target turns `orc` protocol artifacts into runnable assets for a host system.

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
