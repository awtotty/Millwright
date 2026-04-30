# CLI

The current CLI is a prototype/reference local runner.

Use through Go:

```bash
go run ./cmd/orc <command>
```

Or build a binary:

```bash
go build -o ./bin/orc ./cmd/orc
./bin/orc <command>
```

## `validate`

Validate an artifact against the appropriate schema. Schemas are embedded in the binary, so `orc validate` works from any directory.

```bash
orc validate <artifact>
orc validate --json <artifact>
```

Example:

```bash
go run ./cmd/orc validate examples/hello-shell/hello-shell.orc.json
```

## `normalize`

Render canonical JSON.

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

Summarize an artifact.

```bash
orc inspect <artifact>
orc inspect --json <artifact>
```

## `schema`

Print a schema. Schemas are embedded in the binary, so `orc schema` works from any directory.

```bash
orc schema Blueprint
orc schema Factory
orc schema Run
orc schema Provider
orc schema shared
```

## `run`

Create and execute a local run.

```bash
orc run [--input '<json>'] [--provider <file>] [--providers-dir <dir>] <blueprint-or-factory>
```

Examples:

```bash
orc run examples/hello-shell/hello-shell.orc.json

orc run \
  --input '{"name":"orc"}' \
  examples/hello-input/hello-input.orc.json

orc run examples/hello-shell/hello-shell.factory.orc.json

orc run examples/command-provider-echo/echo.factory.orc.json
```

Step progress is printed to stderr during execution:

```text
  RUN   candidate github.pr.review_candidate
  OK    candidate github.pr.review_candidate (1.69s)
  RUN   draft_review agent.review
  OK    draft_review agent.review (45.641s)
  SKIP  post_review github.pr.review.create
```

The final result is printed to stdout:

```text
run succeeded: .orc/runs/run_20260430_210842_hello-output
  output:
  {
    "message": "hello"
  }
```

SDK embedders can use `RunOptions.StepFunc` to receive `StepEvent` callbacks for custom progress handling.

Runs are written to:

```text
.orc/runs/<run-id>/
  invocation.json
  run.json
  output.json
  events.jsonl
  steps/<step-id>/logs.txt
  steps/<step-id>/output.json
  artifacts/
```

## Current run support

Supported:

- `shell.exec` through `local-shell`
- factory-local command provider discovery from `providers/` next to the artifact being run
- CLI-loadable command providers through `--provider` and `--providers-dir`
- factory provider binding enforcement
- expression interpolation for known roots
- sequential topological step execution
- run output materialization

Not supported:

- production scheduling
- retries
- parallelism
- `for_each`
- long-running provider daemons or plugin registries
