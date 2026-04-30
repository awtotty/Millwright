# Implementation

The initial `mw` Go SDK and CLI/local runner are implemented in Go.

The protocol remains language-neutral and schema-first. JSON Schema and protocol documentation define canonical behavior; the Go implementation is a reference implementation, not the protocol itself.

The local runner is a viable standalone runtime for factories on a developer machine or trusted workstation. It is intentionally not a distributed production workflow platform. Hosted scheduling, durable retries, queues, multi-tenant isolation, and production observability should be delegated to host workflow systems where possible.

## Why Go initially

Go is a good fit for `mw` because it supports:

- portable single-binary distribution
- straightforward CLI implementation
- local runtimes and worker processes
- future daemon/workpool services
- process execution and filesystem operations
- CI/cloud deployment
- readable code that humans and agents can modify effectively

## Language-neutral protocol

The protocol is defined by:

```text
docs/
schemas/
examples/
```

Not by Go structs alone.

Future SDKs/ports may include:

```text
Go
TypeScript
Python
Rust
```

SDKs should operate on canonical artifacts:

```text
Blueprint
Factory
Invocation
Run
Capability
Provider
```

They should generate, validate, normalize, or execute the shared protocol model rather than redefining incompatible variants.

## Initial Go layout

The Go implementation is structured as a reusable SDK plus a thin CLI wrapper:

```text
go.mod
millwright/           public Go SDK package
cmd/mw/main.go       CLI wrapper around the SDK
```

The CLI should handle argument parsing, stdout/stderr, and exit codes. Protocol loading, validation, normalization, inspection, provider interfaces, and local run behavior should live in the Go SDK package.

The initial local execution API is:

```go
runner := millwright.NewLocalRunner()
runner.RegisterProvider(myProvider)
result, err := runner.RunFile("factory.mw.json", millwright.RunOptions{
    InputJSON: `{"repository":"OWNER/REPO"}`,
})
```

`CreateRun` remains available as a convenience wrapper around the default local runner, but embedders should prefer `NewLocalRunner().RunFile(...)` when they need custom providers.

This can split into deeper packages later if necessary.

## Scope boundary

The Go implementation may provide:

- validation
- normalization
- inspection
- lightweight local runs
- provider adapter experiments
- bootstrap generation for host systems

It should avoid becoming responsible for:

- durable retries
- production cron scheduling
- distributed queues
- long-running worker orchestration
- complex production workflow semantics
- full observability infrastructure

## Initial CLI commands

```bash
go run ./cmd/mw validate ./examples/hello-shell/hello-shell.mw.json
go run ./cmd/mw normalize ./examples/hello-shell/hello-shell.mw.json
go run ./cmd/mw run ./examples/hello-shell/hello-shell.mw.json
go run ./cmd/mw run --input '{"name":"millwright"}' ./examples/hello-input/hello-input.mw.json
go run ./cmd/mw run ./examples/command-provider-echo/echo.factory.mw.json
go run ./cmd/mw schema Blueprint
go run ./cmd/mw schema Factory
go run ./cmd/mw schema Run
```

Build a local binary:

```bash
go build -o ./bin/mw ./cmd/mw
./bin/mw validate ./examples/hello-shell/hello-shell.mw.json
```

## Implementation principles

- Keep JSON Schema as the validation source of truth.
- Use canonical JSON-compatible data internally at first.
- Avoid prematurely freezing protocol structs while the protocol is still evolving.
- Produce machine-readable errors where practical.
- Keep CLI output useful to both humans and agents.
- Preserve language-neutral terminology in code and docs.

## Provider interface

The initial runtime has a minimal provider interface in `millwright/provider.go`.

Current built-in provider:

```text
local-shell -> shell.exec
```

Provider resolution behavior:

- direct blueprint runs may use implicit local defaults such as `shell.exec -> local-shell`
- factory runs must bind capabilities explicitly in `Factory.spec.providers`
- unsupported providers/capabilities fail with machine-readable error codes in run status

Factory vars from `Factory.spec.vars` are passed to `shell.exec` providers as environment variables prefixed with `MW_VAR_`, e.g. `review_command` becomes `MW_VAR_REVIEW_COMMAND`.

This is the seam for local dogfooding with command providers or SDK providers for tools such as `gh`, `pi`, `claude`, and other harnesses.
