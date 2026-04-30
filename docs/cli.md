# CLI

The `orc` CLI is a thin wrapper around the Go SDK. It validates artifacts, runs factories locally, and inspects protocol objects.

Build:

```bash
go build -o ./bin/orc ./cmd/orc
```

## `validate`

Validate an artifact against the appropriate schema. Schemas are embedded in the binary — works from any directory.

```bash
orc validate <artifact>
orc validate --json <artifact>
```

Example:

```bash
orc validate blueprint.orc.json
```

Successful output:

```text
valid Blueprint: blueprint.orc.json
```

Failed output with `--json` includes structured error codes, paths, and suggestions.

## `normalize`

Render canonical JSON from JSON or YAML artifacts.

```bash
orc normalize <artifact>
```

Check whether an artifact is already canonical:

```bash
orc normalize --check <artifact>
orc normalize --check --json <artifact>
```

Rewrite a JSON artifact in place:

```bash
orc normalize --write <artifact.json>
```

`--write` only supports `.json` files.

## `inspect`

Summarize an artifact's kind, name, version, and structure.

```bash
orc inspect <artifact>
orc inspect --json <artifact>
```

## `schema`

Print a JSON Schema. Schemas are embedded in the binary — works from any directory.

```bash
orc schema Blueprint
orc schema Factory
orc schema Provider
orc schema Run
orc schema shared
```

## `run`

Create and execute a local run from a blueprint or factory file.

```bash
orc run [--input '<json>'] [--provider <file>] [--providers-dir <dir>] <blueprint-or-factory>
```

### Input

`--input` provides run input as a JSON object:

```bash
orc run --input '{"name":"orc"}' hello-input.orc.json
```

### Providers

`--provider` registers a command provider from a file:

```bash
orc run --provider ./providers/custom.provider.orc.json factory.orc.json
```

`--providers-dir` registers all provider files in a directory:

```bash
orc run --providers-dir ./providers factory.orc.json
```

Factory-local providers are discovered automatically from a `providers/` directory next to the artifact being run. Explicit flags override auto-discovered providers.

### Step progress

Step progress is printed to stderr during execution:

```text
  RUN   candidate github.pr.review_candidate
  OK    candidate github.pr.review_candidate (1.69s)
  RUN   draft_review agent.review
  OK    draft_review agent.review (45.641s)
  SKIP  post_review github.pr.review.create
```

Steps that fail show the error:

```text
  FAIL  fetch github.pr.list (2.1s): command provider gh-cli for capability github.pr.list timed out after 10s
```

### Run result

The final result is printed to stdout:

```text
run succeeded: .orc/runs/run_20260430_210842_hello-output
  output:
  {
    "message": "hello"
  }
```

Failed runs show the phase and run directory:

```text
run failed: .orc/runs/run_20260430_210842_hello-output
```

With `NoExecute` (SDK only), the run is created but not executed — useful for dry-run inspection.

### Run files

Each run creates a directory:

```text
.orc/runs/<run-id>/
  run.json          run record (spec + status)
  invocation.json   invocation metadata
  output.json       materialized output
  events.jsonl      append-only event log
  steps/<step-id>/
    output.json     step outputs
    logs.txt        provider logs
  artifacts/        run artifacts
```

### Error messages

Common errors and their meaning:

| Error | Meaning |
|---|---|
| `missing provider binding for capability X` | Add a provider binding in your factory for this capability |
| `unsupported capability X` | No provider is registered for this capability — register one or add provider files to `providers/` |
| `input validation failed: required field(s) missing: 'name'` | `--input` is missing a required field |
| `input validation failed: type mismatch at /count: expected integer, but got string` | A field in `--input` has the wrong type |
| `--input must be a JSON object` | `--input` must be a JSON object like `'{"name":"value"}'` |
| `command provider X for capability Y failed before emitting JSON` | The provider script crashed or didn't produce JSON on stdout |

### SDK integration

Use the Go SDK for programmatic runs:

```go
runner := orc.NewLocalRunner()
result, err := runner.RunFile("factory.orc.json", orc.RunOptions{
    InputJSON: `{"repository":"OWNER/REPO"}`,
    StepFunc:  orc.StepLogger(os.Stderr),
})
```

See [sdk-go.md](sdk-go.md) for the full SDK surface.

## Current run support

Supported:

- `shell.exec` through `local-shell`
- factory-local command provider discovery from `providers/`
- CLI-loadable command providers through `--provider` and `--providers-dir`
- factory provider binding enforcement and config
- command provider `cwd`, `env`, `timeout_seconds` from provider artifact or factory config
- expression interpolation for known roots (`input`, `steps`, `vars`)
- fallback expressions (`??`)
- step-level `if` conditionals
- sequential topological step execution with `needs`
- run output materialization
- step progress to stderr, run result to stdout
- embedded schemas for offline validation

Not supported:

- production scheduling
- retries
- parallel step execution
- `for_each`
- long-running provider daemons or plugin registries