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

Validate an artifact against the appropriate schema.

```bash
orc validate <artifact>
orc validate --json <artifact>
```

Example:

```bash
go run ./cmd/orc validate examples/hello-shell.orc.json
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

Print a schema.

```bash
orc schema Blueprint
orc schema Factory
orc schema Run
orc schema shared
```

## `run`

Create and execute a local run.

```bash
orc run [--input '<json>'] <blueprint-or-factory>
```

Examples:

```bash
go run ./cmd/orc run examples/hello-shell.orc.json

go run ./cmd/orc run \
  --input '{"name":"orc"}' \
  examples/hello-input.orc.json

go run ./cmd/orc run examples/hello-shell.factory.orc.json
```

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
- factory provider binding enforcement
- expression interpolation for known roots
- sequential topological step execution
- run output materialization

Not supported:

- production scheduling
- retries
- parallelism
- `for_each`
- non-shell providers
