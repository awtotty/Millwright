# Implementation

The current `mw` implementation is Go-based, while the protocol remains language-neutral and schema-first.

JSON Schema, protocol docs, and conformance fixtures define canonical behavior. Go is a reference implementation and distribution vehicle, not the protocol itself.

Temporal is the default local runtime for factories on developer machines and trusted workstations. Hosted scheduling, durable retries, queues, multi-tenant isolation, and production observability should be delegated to Temporal or other host workflow systems rather than custom Millwright runtime code.

## Why Go initially

Go is a good fit for the first CLI/runtime adapter because it supports:

- portable single-binary distribution
- straightforward CLI implementation
- process execution and filesystem operations
- Temporal's mature Go SDK
- readable code that humans and agents can modify effectively

## Language-neutral protocol

The protocol is defined by:

```text
protocol/schemas/
protocol/conformance/
docs/
examples/
```

Future SDKs may include:

```text
Go
TypeScript
Python
Rust
```

Each SDK should be self-contained for its ecosystem. TypeScript users should not need Go runtime packages.

## Current Go layout

```text
go.mod                    module path: github.com/millwright-run/millwright
sdk/go/                   Go artifact SDK: load, validate, normalize, inspect
sdk/go/execution/            temporary shared execution/reference helpers
sdk/go/adapters/temporal/   Go Temporal adapter used by mw run
cmd/mw/main.go            Reference CLI
```

Planned layout:

```text
sdk/go/execution/           shared Go execution semantics and provider helpers
sdk/go/adapters/temporal/   Go Temporal adapter
```

The old in-process runner entrypoints are retained only as temporary reference/conformance support while the Temporal adapter is hardened.

## Scope boundary

The Go implementation may provide:

- validation
- normalization
- inspection
- shared execution semantics
- runtime adapters
- provider adapter experiments
- bootstrap generation for host systems

It should avoid becoming responsible for:

- durable retries outside runtime adapters
- production cron scheduling
- distributed queues
- long-running orchestration outside host runtimes
- complex production workflow semantics
- full observability infrastructure

## CLI commands

```bash
go run ./cmd/mw validate ./examples/hello-shell/blueprint.mw.json
go run ./cmd/mw normalize ./examples/hello-shell/blueprint.mw.json
go run ./cmd/mw run ./examples/hello-shell/blueprint.mw.json
go run ./cmd/mw run --input '{"name":"millwright"}' ./examples/hello-input/blueprint.mw.json
go run ./cmd/mw run ./examples/command-provider-echo/factory.mw.json
go run ./cmd/mw schema Blueprint
```

Build a local binary:

```bash
go build -o ./bin/mw ./cmd/mw
./bin/mw validate ./examples/hello-shell/blueprint.mw.json
```

## Implementation principles

- Keep JSON Schema as the validation source of truth.
- Use canonical JSON-compatible data internally at first.
- Avoid prematurely freezing protocol structs while the protocol is still evolving.
- Produce machine-readable errors where practical.
- Keep CLI output useful to both humans and agents.
- Preserve language-neutral terminology in code and docs.

## Provider seam

The shared Go execution helpers include a minimal provider interface and command-provider implementation. Current built-in provider:

```text
local-shell -> shell.exec
```

Provider resolution behavior:

- direct blueprint runs may use implicit local defaults such as `shell.exec -> local-shell`
- factory runs must bind capabilities explicitly in `Factory.spec.providers`
- unsupported providers/capabilities fail with machine-readable error codes in run status

Factory vars from `Factory.spec.vars` are passed to `shell.exec` providers as environment variables prefixed with `MW_VAR_`, e.g. `review_command` becomes `MW_VAR_REVIEW_COMMAND`.
