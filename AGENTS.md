# AGENTS.md

This repository is intentionally designed to be easy for coding agents to read, understand, modify, and extend.

## Project purpose

`millwright` is a protocol and bootstrapper for autonomous agent software factories.

A software factory executes a portable blueprint using real providers, tools, secrets, policies, and runtime targets. Factories combine deterministic automation with bounded agent subtasks.

## Core concepts

- **Blueprint**: portable workflow specification
- **Factory**: configured/deployable component that executes a blueprint
- **Run**: one concrete execution instance
- **Capability**: abstract operation requested by a blueprint
- **Provider**: concrete implementation of a capability
- **Artifact**: typed input/output of a step or run
- **Runtime**: executor that validates, schedules, runs, observes, and persists state
- **Bootstrapper**: generates deployable factory assets for a target environment

## Repository orientation

Key directories:

- `protocol/schemas/`: canonical language-neutral schemas (cross-SDK contract)
- `sdk/go/`: Go SDK — load, validate, normalize, inspect
- `sdk/go/execution/`: Go shared execution/reference semantics and provider helpers
- `sdk/go/adapters/temporal/`: Go Temporal runtime adapter
- `cmd/mw/`: reference Go CLI (one consumer of `sdk/go`)
- `examples/`: executable example bundles

Start with these files:

1. `README.md`
2. `docs/quickstart.md`
3. `docs/agent-playbook.md`
4. `docs/vision.md`
5. `docs/glossary.md`
6. `docs/decisions.md`
7. `docs/blueprints.md`
8. `docs/factories.md`
9. `examples/hello-shell/blueprint.mw.json`
10. `examples/pr-review-latest-gh-cli/README.md`

## Design tone

The protocol should be understandable to both humans and agents. Favor:

- clear names over clever abstractions
- flatter structure over deeply nested indirection
- explicit protocol objects over implicit magic
- canonical JSON-compatible data models
- schemas and validation errors that agents can act on
- examples close to the docs they illustrate
- small files with focused responsibilities
- durable decision records

## Current status

This is an active protocol + reference implementation workspace. Temporal is the default local runtime; shared Go execution helpers and SDK surfaces can still evolve.
