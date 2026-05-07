# millwright protocol

`millwright` is a protocol and bootstrapper for **software factories**: portable, deployable components that execute hybrid workflows made of deterministic automation and bounded agent subtasks.

This repository is the design and implementation workspace for `millwright`.

## Working thesis

Software teams will not rely on one monolithic agent. They will run many small, specialized software factories. Each factory needs portable contracts, typed step behavior, observable execution, and interchangeable tool/agent providers. `mw` defines that layer.

The key product claim is **portability across runtime adapters**. Temporal is the first local default adapter, not the destination architecture.

## Two core value pillars

1. **Portable factory abstraction**: Blueprint/Factory contracts define intent once and map into multiple runtime adapters/hosts.
2. **Typed step contracts**: steps exchange structured, machine-checkable inputs/outputs/artifacts so agent/provider behavior is more reliable, testable, and repairable.

## Core model

```text
Blueprint      = portable workflow specification
Factory        = configured/deployed component that can execute a blueprint
Factory Run    = one execution instance of a factory
Capability     = abstract operation required by a blueprint
Provider       = concrete implementation of a capability
Invocation    = request to start a factory run
Input         = structured payload supplied by an invocation
Output        = structured payload returned by a successful run
Artifact      = durable file/resource produced or consumed by steps and runs
```

## Repository map

- [`protocol/schemas/`](protocol/schemas/) — canonical language-neutral JSON Schemas (cross-SDK contract)
- [`sdk/go/`](sdk/go/) — Go SDK: load, validate, normalize, inspect
- [`sdk/go/execution/`](sdk/go/execution/) — temporary Go shared execution/reference helpers used by the Temporal adapter and conformance tests
- [`sdk/go/adapters/temporal/`](sdk/go/adapters/temporal/) — Go Temporal runtime adapter
- [`cmd/mw/`](cmd/mw/) — reference Go CLI consuming `sdk/go` and the Temporal adapter
- [`docs/vision.md`](docs/vision.md) — product/protocol vision
- [`docs/quickstart.md`](docs/quickstart.md) — fastest path to validate, inspect, normalize, and run examples
- [`docs/roadmap.md`](docs/roadmap.md) — lightweight direction and sequencing (source of truth for current milestone order)
- [`docs/cli.md`](docs/cli.md) — current CLI command reference
- [`docs/agent-playbook.md`](docs/agent-playbook.md) — practical guide for coding agents working here
- [`docs/glossary.md`](docs/glossary.md) — core terms
- [`docs/design-principles.md`](docs/design-principles.md) — design constraints and principles
- [`docs/agent-usability.md`](docs/agent-usability.md) — designing the protocol/repo/runtime for agent use
- [`docs/decisions.md`](docs/decisions.md) — accepted design decisions
- [`docs/architecture.md`](docs/architecture.md) — system architecture sketch
- [`docs/protocol-objects.md`](docs/protocol-objects.md) — shared artifact envelope and canonical object conventions
- [`docs/schemas.md`](docs/schemas.md) — JSON Schema validation design
- [`docs/blueprints.md`](docs/blueprints.md) — blueprint protocol design
- [`docs/factories.md`](docs/factories.md) — factory/component design
- [`docs/future-examples.md`](docs/future-examples.md) — non-executable examples that pressure-test future protocol features
- [`docs/invocations.md`](docs/invocations.md) — run invocation model without a built-in messaging system
- [`docs/not-an-actor-system.md`](docs/not-an-actor-system.md) — guardrails against becoming a distributed actor system
- [`docs/workpools.md`](docs/workpools.md) — workpools as runtime/deployment concerns
- [`docs/capabilities.md`](docs/capabilities.md) — capabilities/providers model
- [`docs/capability-catalog.md`](docs/capability-catalog.md) — candidate GitHub and agent capability contracts
- [`docs/conditionals.md`](docs/conditionals.md) — minimal step-level conditional execution
- [`docs/providers.md`](docs/providers.md) — provider contracts, naming, safety boundaries, and implementation guidance
- [`docs/skills.md`](docs/skills.md) — skill references for agent capabilities and future skill artifacts
- [`docs/runtime.md`](docs/runtime.md) — Temporal-backed local runtime model and scope boundary
- [`docs/bootstrap.md`](docs/bootstrap.md) — bootstrapping factories onto existing workflow systems
- [`docs/implementation.md`](docs/implementation.md) — initial Go implementation direction while preserving language-neutral protocol
- [`docs/sdk-go.md`](docs/sdk-go.md) — Go SDK embedding and provider examples
- [`docs/runs.md`](docs/runs.md) — runtime-generated run records and state
- [`docs/security.md`](docs/security.md) — permissions, isolation, trust
- [`examples/README.md`](examples/README.md) — example index and bundle conventions
- [`examples/hello-shell/factory.mw.json`](examples/hello-shell/factory.mw.json) — executable local shell factory
- [`examples/hello-shell/blueprint.mw.json`](examples/hello-shell/blueprint.mw.json) — minimal executable shell blueprint
- [`examples/github-pr-latest-gh-cli/blueprint.mw.json`](examples/github-pr-latest-gh-cli/blueprint.mw.json) — read-only GitHub PR blueprint using command-provider capabilities
- [`examples/github-pr-latest-gh-cli/factory.mw.json`](examples/github-pr-latest-gh-cli/factory.mw.json) — local factory binding GitHub PR capabilities to a factory-local command provider
- [`examples/hello-input/blueprint.mw.json`](examples/hello-input/blueprint.mw.json) — executable shell blueprint with input interpolation
- [`examples/hello-output/blueprint.mw.json`](examples/hello-output/blueprint.mw.json) — executable shell blueprint with run output materialization
- [`examples/conditionals/blueprint.mw.json`](examples/conditionals/blueprint.mw.json) — executable shell blueprint with step-level `if` conditionals
- [`examples/shell-output-file/blueprint.mw.json`](examples/shell-output-file/blueprint.mw.json) — executable shell blueprint with structured `output_file` step output
- [`examples/pr-review-latest-gh-cli/blueprint.mw.json`](examples/pr-review-latest-gh-cli/blueprint.mw.json) — executable provider-based PR review blueprint using factory-local GitHub and Claude command providers
- [`examples/pr-review-latest-gh-cli/factory.mw.json`](examples/pr-review-latest-gh-cli/factory.mw.json) — local factory for provider-based PR review dogfood
- [`examples/pr-review-latest-gh-cli/README.md`](examples/pr-review-latest-gh-cli/README.md) — provider-based PR review setup instructions and limitations
- [`examples/command-provider-echo/providers/echo.provider.mw.json`](examples/command-provider-echo/providers/echo.provider.mw.json) — CLI-loadable command provider example
- [`examples/command-provider-echo/factory.mw.json`](examples/command-provider-echo/factory.mw.json) — factory-local command provider bundle example

## Early CLI shape

Implemented prototype commands:

```bash
go run ./cmd/mw validate ./examples/hello-shell/blueprint.mw.json
go run ./cmd/mw validate --json ./examples/hello-shell/blueprint.mw.json
go run ./cmd/mw normalize ./examples/hello-shell/blueprint.mw.json
go run ./cmd/mw normalize --check --json ./examples/hello-shell/blueprint.mw.json
go run ./cmd/mw normalize --write ./examples/hello-shell/blueprint.mw.json
go run ./cmd/mw inspect ./examples/hello-shell/factory.mw.json
go run ./cmd/mw inspect --json ./examples/hello-output/blueprint.mw.json
go run ./cmd/mw run ./examples/hello-shell/blueprint.mw.json
go run ./cmd/mw run ./examples/hello-shell/factory.mw.json
go run ./cmd/mw run --input '{"repository":"OWNER/REPO"}' ./examples/github-pr-latest-gh-cli/factory.mw.json
go run ./cmd/mw run --input '{"repository":"OWNER/REPO"}' ./examples/pr-review-latest-gh-cli/factory.mw.json
go run ./cmd/mw run ./examples/command-provider-echo/factory.mw.json
go run ./cmd/mw run --input '{"name":"millwright"}' ./examples/hello-input/blueprint.mw.json
go run ./cmd/mw run ./examples/hello-output/blueprint.mw.json
go run ./cmd/mw run --input '{"run_extra":false}' ./examples/conditionals/blueprint.mw.json
go run ./cmd/mw run ./examples/shell-output-file/blueprint.mw.json
go run ./cmd/mw schema Blueprint
go run ./cmd/mw schema Provider
```

Planned commands:

```bash
mw init
mw run ./mw.blueprint.json --input issue_url=...
mw bootstrap local ./mw.factory.json
mw bootstrap github-actions ./mw.factory.json
mw capabilities
mw doctor
```

## Install locally

Install or update the `millwright` command (with `mw` alias) from this checkout:

```bash
./install.sh
mw validate ./examples/hello-shell/blueprint.mw.json
```

Because Temporal is the default runtime for `mw run`, the installer also installs the Temporal CLI runtime dependency when `temporal` is not already on PATH. Skip that with `--no-temporal`:

```bash
./install.sh --no-temporal
```

By default this installs Millwright to `$HOME/.local/bin/millwright` and creates `$HOME/.local/bin/mw` as an alias. Override with an argument or `MW_INSTALL_DIR`:

```bash
./install.sh /usr/local/bin
MW_INSTALL_DIR=/usr/local/bin ./install.sh
```

Uninstall removes both installed binaries (`millwright` and `mw` alias). It does not remove Temporal by default because Temporal may be shared with other tools:

```bash
./uninstall.sh
```

Remove the user-local Temporal CLI install too with:

```bash
./uninstall.sh --temporal
```

To update, pull a newer checkout and run install again:

```bash
git pull --ff-only
./install.sh
```

## Build without installing

```bash
go build -o ./bin/mw ./cmd/mw
./bin/mw validate ./examples/hello-shell/blueprint.mw.json
```

## Test

```bash
go test ./...
```

## Status

Prototype phase with a schema-first protocol, an initial Go SDK, a thin CLI, a Temporal-backed local runtime adapter, and working provider-based dogfood factories.

What is proven today: protocol artifacts, conformance discipline, local dogfooding viability.

What remains to prove: second runtime/host adapter portability (for example GitHub Actions) before broad SDK-surface expansion.
