# Roadmap

This roadmap captures the current direction. It is intentionally lightweight and should change as dogfooding reveals better boundaries.

## Guiding direction

`orc` is a language-neutral protocol for autonomous software factories with two first-class delivery modes:

1. **Standalone local runner** — a useful CLI/local runtime for running factories on a developer machine or trusted workstation.
2. **SDKs and adapters** — embedding and bootstrapping factories into existing tools, applications, and workflow systems.

The local runner should stay small, portable, and useful. `orc` should not become a distributed production workflow platform.

## Current milestone — provider-based local PR review

The current dogfood milestone is working:

```text
candidate    -> github.pr.review_candidate  -> gh-cli-command
review       -> agent.review                -> claude-cli-command
post_review  -> github.pr.review.create     -> gh-cli-command
```

This is the strongest proof point so far. It shows that factories become easier to understand and maintain when shell scripts are factored into capabilities/providers with stable outputs.

Lessons captured:

- Step `if` is the canonical skip/gating mechanism.
- Providers should not grow generic `enabled` flags.
- Domain-specific capabilities are useful when they keep blueprints readable.
- Fallback expressions support optional step outputs without skipped-step defaults.
- Shell remains useful as an escape hatch, but provider capabilities should be preferred when they clarify intent.

## v0.1 — Protocol, Go SDK, and local runner

Focus: make the basic model concrete and dogfoodable.

Status: mostly achieved for the prototype.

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
  - minimal step `if`
  - interpolation and fallback expressions
  - output materialization
- Initial provider interface.
- Built-in/local providers:
  - `local-shell` for `shell.exec`
- CLI-loadable command providers.
- Example command providers:
  - `gh-cli-command` for GitHub PR capabilities
  - `claude-cli-command` for `agent.review`
- Dogfood examples, especially provider-based local PR review.

## v0.2 — Provider/API hardening and CLI-loadable providers

Focus: make providers and local factory runs more reliable and extensible without turning the runner into a platform.

Primary milestone:

- **CLI-loadable command providers**: allow `orc run` to register user-defined providers from provider definition files, without requiring users to modify the SDK or build a custom CLI.

Why this matters:

- Local factories should be able to use team/internal providers from files in a repo.
- Docker/VM/CI factory environments should be able to include provider executables alongside blueprints/factories.
- The CLI should remain a thin wrapper over SDK primitives while staying as extensible as SDK embedding for language-neutral provider implementations.

Expected shape:

```bash
orc run ./factory.orc.json

# Optional explicit overrides/additional providers:
orc run \
  --provider ./providers/acme-review.provider.orc.json \
  --providers-dir ./providers \
  ./factory.orc.json
```

A minimal provider definition should describe a command adapter:

```json
{
  "orc": "0.1",
  "kind": "Provider",
  "metadata": { "name": "acme-review-agent" },
  "spec": {
    "implements": ["agent.review"],
    "command": {
      "command": "./bin/acme-review-agent",
      "args": []
    }
  }
}
```

By default, the runner should discover Provider artifacts in a `providers/` directory next to the artifact being run. The command provider should use JSON stdin/stdout so implementations can be written in any language.

Additional v0.2 work:

- Harden Go provider API.
- Ensure SDK provider extension works without modifying SDK internals.
- Document provider naming and capability conventions.
- Promote selected capability contracts from sketches toward stable docs.
- Improve provider error normalization.
- Continue provider configuration support:
  - working directory
  - model/flags for agent providers
  - environment controls
- Continue timeout/cancellation support beyond command-provider `timeout_seconds`.
- Improve artifact handling from provider results.
- Add more provider experiments if they clarify boundaries:
  - `pi-cli`
  - `gsd`
  - GitHub API provider independent of `gh`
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

## Guardrails

Avoid adding these to the core local runner unless dogfooding proves they are essential:

- distributed queues
- production cron scheduler
- durable retry engine
- multi-tenant worker platform
- hosted observability stack
- full agent methodology or context-engineering framework
- general-purpose workflow-engine feature set
- complex expression/control-flow language
