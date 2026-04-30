# orc protocol

`orc` is a protocol and bootstrapper for **software factories**: portable, deployable components that execute hybrid workflows made of deterministic automation and bounded agent subtasks.

This repository is the design workspace for the new `orc` vision. The old project currently lives at `/workspace/orc/`; this one is intentionally separate as `/workspace/orc-protocol/` until naming is finalized.

## Working thesis

Software teams will not rely on one monolithic agent. They will run many small, specialized software factories. Each factory needs a portable blueprint, bounded capabilities, observable execution, and interchangeable tool/agent providers. `orc` defines that layer.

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

- [`docs/vision.md`](docs/vision.md) — product/protocol vision
- [`docs/quickstart.md`](docs/quickstart.md) — fastest path to validate, inspect, normalize, and run examples
- [`docs/roadmap.md`](docs/roadmap.md) — lightweight direction and sequencing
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
- [`docs/runtime.md`](docs/runtime.md) — reference local runner model and scope boundary
- [`docs/bootstrap.md`](docs/bootstrap.md) — bootstrapping factories onto existing workflow systems
- [`docs/implementation.md`](docs/implementation.md) — initial Go implementation direction while preserving language-neutral protocol
- [`docs/sdk-go.md`](docs/sdk-go.md) — Go SDK embedding and provider examples
- [`docs/runs.md`](docs/runs.md) — runtime-generated run records and state
- [`docs/security.md`](docs/security.md) — permissions, isolation, trust
- [`examples/issue-to-pr.orc.json`](examples/issue-to-pr.orc.json) — canonical example blueprint
- [`examples/issue-fixer.factory.orc.json`](examples/issue-fixer.factory.orc.json) — canonical example factory
- [`examples/hello-shell.factory.orc.json`](examples/hello-shell.factory.orc.json) — executable local shell factory
- [`examples/hello-shell.orc.json`](examples/hello-shell.orc.json) — minimal executable shell blueprint
- [`examples/github-pr-latest-gh-cli.orc.json`](examples/github-pr-latest-gh-cli.orc.json) — read-only GitHub PR blueprint using command-provider capabilities
- [`examples/github-pr-latest-gh-cli.factory.orc.json`](examples/github-pr-latest-gh-cli.factory.orc.json) — local factory binding GitHub PR capabilities to an example command provider
- [`examples/hello-input.orc.json`](examples/hello-input.orc.json) — executable shell blueprint with input interpolation
- [`examples/hello-output.orc.json`](examples/hello-output.orc.json) — executable shell blueprint with run output materialization
- [`examples/empty-input-output.orc.json`](examples/empty-input-output.orc.json) — empty input/output blueprint example
- [`examples/dependencies.orc.json`](examples/dependencies.orc.json) — explicit step dependency ordering example
- [`examples/conditionals.orc.json`](examples/conditionals.orc.json) — executable shell blueprint with step-level `if` conditionals
- [`examples/shell-output-file.orc.json`](examples/shell-output-file.orc.json) — executable shell blueprint with structured `output_file` step output
- [`examples/run-record.orc.json`](examples/run-record.orc.json) — example runtime-generated run record
- [`examples/pr-review-latest-shell.orc.json`](examples/pr-review-latest-shell.orc.json) — executable local shell dogfood PR review blueprint
- [`examples/pr-review-latest-shell.factory.orc.json`](examples/pr-review-latest-shell.factory.orc.json) — executable local shell dogfood PR review factory
- [`examples/pr-review-latest-shell.md`](examples/pr-review-latest-shell.md) — shell-only dogfood setup instructions
- [`examples/pr-review-latest-gh-cli.orc.json`](examples/pr-review-latest-gh-cli.orc.json) — executable provider-based PR review blueprint using example GitHub and Claude command providers
- [`examples/pr-review-latest-gh-cli.factory.orc.json`](examples/pr-review-latest-gh-cli.factory.orc.json) — local factory for provider-based PR review dogfood
- [`examples/pr-review-latest-gh-cli.md`](examples/pr-review-latest-gh-cli.md) — provider-based PR review setup instructions and limitations
- [`examples/skills/pr-review-draft.md`](examples/skills/pr-review-draft.md) — local markdown skill used by the dogfood PR review factory
- [`examples/providers/echo.provider.orc.json`](examples/providers/echo.provider.orc.json) — CLI-loadable command provider example
- [`examples/providers/echo.factory.orc.json`](examples/providers/echo.factory.orc.json) — factory using the example command provider
- [`examples/pr-review-cron.orc.json`](examples/pr-review-cron.orc.json) — future protocol-native PR review factory blueprint
- [`examples/pr-review-cron.factory.orc.json`](examples/pr-review-cron.factory.orc.json) — future protocol-native PR review factory binding
- [`examples/issue-to-pr.orc.yaml`](examples/issue-to-pr.orc.yaml) — optional YAML projection example

## Early CLI shape

Implemented prototype commands:

```bash
go run ./cmd/orc validate ./examples/issue-to-pr.orc.json
go run ./cmd/orc validate --json ./examples/issue-to-pr.orc.json
go run ./cmd/orc normalize ./examples/issue-to-pr.orc.yaml
go run ./cmd/orc normalize --check --json ./examples/issue-to-pr.orc.json
go run ./cmd/orc normalize --write ./examples/issue-to-pr.orc.json
go run ./cmd/orc inspect ./examples/hello-shell.factory.orc.json
go run ./cmd/orc inspect --json ./examples/hello-output.orc.json
go run ./cmd/orc run ./examples/hello-shell.orc.json
go run ./cmd/orc run ./examples/hello-shell.factory.orc.json
go run ./cmd/orc run --input '{"repository":"OWNER/REPO"}' ./examples/github-pr-latest-gh-cli.factory.orc.json
go run ./cmd/orc run --input '{"repository":"OWNER/REPO"}' ./examples/pr-review-latest-gh-cli.factory.orc.json
go run ./cmd/orc run --provider ./examples/providers/echo.provider.orc.json ./examples/providers/echo.factory.orc.json
go run ./cmd/orc run --input '{"name":"orc"}' ./examples/hello-input.orc.json
go run ./cmd/orc run ./examples/hello-output.orc.json
go run ./cmd/orc run ./examples/dependencies.orc.json
go run ./cmd/orc run --input '{"run_extra":false}' ./examples/conditionals.orc.json
go run ./cmd/orc run ./examples/shell-output-file.orc.json
go run ./cmd/orc run ./examples/empty-input-output.orc.json
go run ./cmd/orc schema Blueprint
go run ./cmd/orc schema Provider
```

Planned commands:

```bash
orc init
orc run ./orc.blueprint.json --input issue_url=...
orc bootstrap local ./orc.factory.json
orc bootstrap github-actions ./orc.factory.json
orc capabilities
orc doctor
```

## Build

```bash
go build -o ./bin/orc ./cmd/orc
./bin/orc validate ./examples/issue-to-pr.orc.json
```

## Test

```bash
go test ./...
```

## Status

Prototype phase with a schema-first protocol, an initial Go SDK, a thin CLI/local runner, and a working provider-based PR review dogfood factory.
