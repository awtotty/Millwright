# Quickstart

This guide helps humans and agents start using the current `orc` prototype.

## 1. Validate artifacts

```bash
go run ./cmd/orc validate examples/hello-shell/hello-shell.orc.json
go run ./cmd/orc validate examples/hello-shell/hello-shell.factory.orc.json
```

Machine-readable validation:

```bash
go run ./cmd/orc validate --json examples/hello-shell/hello-shell.orc.json
```

## 2. Inspect artifacts

```bash
go run ./cmd/orc inspect examples/hello-shell/hello-shell.factory.orc.json
go run ./cmd/orc inspect --json examples/hello-output/hello-output.orc.json
```

## 3. Normalize artifacts

Print canonical JSON:

```bash
go run ./cmd/orc normalize examples/hello-shell/hello-shell.orc.json
```

Check canonical formatting:

```bash
go run ./cmd/orc normalize --check --json examples/hello-shell/hello-shell.orc.json
```

Rewrite a JSON artifact in place:

```bash
go run ./cmd/orc normalize --write examples/hello-shell/hello-shell.orc.json
```

`--write` only supports `.json` files because canonical artifacts are JSON.

## 4. Run a minimal blueprint

```bash
go run ./cmd/orc run examples/hello-shell/hello-shell.orc.json
```

Inspect latest run:

```bash
run=$(find .orc/runs -mindepth 1 -maxdepth 1 -type d | sort | tail -1)
cat "$run/run.json"
cat "$run/events.jsonl"
cat "$run/steps/hello/logs.txt"
```

## 5. Run with input

```bash
go run ./cmd/orc run \
  --input '{"name":"orc"}' \
  examples/hello-input/hello-input.orc.json
```

## 6. Run through a factory

```bash
go run ./cmd/orc run examples/hello-shell/hello-shell.factory.orc.json
```

Factories bind blueprint capabilities to concrete providers.

## 7. Dogfood PR review example

See [`../examples/pr-review-latest-gh-cli/README.md`](../examples/pr-review-latest-gh-cli/README.md).

Dry run:

```bash
go run ./cmd/orc run \
  --input '{"repository":"OWNER/REPO"}' \
  examples/pr-review-latest-gh-cli/pr-review-latest-gh-cli.factory.orc.json
```

## Current limitations

The Go implementation includes a standalone local runner for trusted machines. It is useful for local factories, but it is not a distributed production workflow platform.

Currently implemented:

- JSON/YAML loading
- validation
- normalization
- inspection
- local runs
- `shell.exec` through `local-shell`
- CLI-loadable command providers discovered from factory-local `providers/` directories
- expression interpolation for known roots
- sequential topological execution
- run records/events/logs

Not implemented yet:

- production cron scheduling
- retries/durable execution
- parallel execution
- `for_each`
- SDK-native GitHub/pi/Claude providers
- Convex/GitHub Actions bootstrap targets
