# Roadmap

This roadmap captures the current direction. It is intentionally lightweight and should change as dogfooding reveals better boundaries.

## Guiding direction

`orc` should be a language-neutral protocol for autonomous software factories with two first-class delivery modes:

1. **Standalone local runner** — a useful CLI/local runtime for running factories on a developer machine or trusted workstation.
2. **SDKs and adapters** — embedding and bootstrapping factories into existing tools, applications, and workflow systems.

The local runner should stay small, portable, and useful. `orc` should not become a distributed production workflow platform.

## v0.1 — Protocol, Go SDK, and local runner

Focus: make the basic model concrete and dogfoodable.

- JSON schemas for core artifacts:
  - Blueprint
  - Factory
  - Run
  - shared envelope/types
- Canonical examples in JSON.
- Optional YAML projection examples.
- Go SDK package.
- Thin Go CLI wrapper.
- Standalone local runner:
  - local run directory layout
  - invocation/run/output records
  - events/logs
  - step scheduling with explicit `needs`
  - interpolation
  - output materialization
- Initial provider interface.
- Built-in `local-shell` provider for `shell.exec`.
- Dogfood examples, especially local PR review.

## v0.2 — Provider shape and dogfooding quality

Focus: make providers and local factory runs more useful without turning the runner into a platform.

Potential work:

- Harden Go provider API.
- Document provider naming and capability conventions.
- Draft initial capability catalog for GitHub and agent workflows.
- Add better structured step outputs for CLI-backed providers.
- Improve artifact handling from provider results.
- Add first non-shell provider experiments, likely one of:
  - `gh-cli`
  - `claude-cli`
  - `pi-cli`
  - `gsd`
- Improve PR review dogfood workflow:
  - separate review body from logs
  - expose structured run output
  - keep posting controlled by the outer factory step
- Clarify secret handling responsibilities for local vs hosted usage.

## v0.3 — First host adapter/bootstrap target

Focus: prove that `orc` artifacts can be hosted by an existing execution system.

Candidate targets:

- Convex workflow adapter
- GitHub Actions bootstrap generator
- Docker/Compose local service scaffold

Expected outputs:

- host-specific generated files or adapter code
- documented mapping from orc concepts to host concepts
- clear unsupported-feature behavior
- examples showing the same blueprint/factory intent running outside the local CLI runner

## v0.4 — TypeScript SDK

Focus: validate cross-language SDK direction and improve application integration.

Potential work:

- TypeScript artifact builders.
- Schema validation helpers.
- Provider interface for JS/TS runtimes.
- Adapter helpers for Convex or Node-based services.
- Examples that compile to canonical JSON artifacts.

## Later

Possible future directions:

- Capability artifact schemas.
- Skill references, skill bindings, and possible `kind: Skill` artifacts.
- Provider packages and registries.
- More host adapters.
- Package/distribution format for blueprints/factories.
- Richer artifact stores.
- Policy integration.
- Workpool/runtime hints where they help bootstrap targets.

## Non-roadmap guardrails

Avoid adding these to the core local runner unless dogfooding proves they are essential:

- distributed queues
- production cron scheduler
- durable retry engine
- multi-tenant worker platform
- hosted observability stack
- full agent methodology or context-engineering framework
- general-purpose workflow-engine feature set
