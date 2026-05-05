# Quickstart

This guide helps humans and agents start using the current `mw` prototype.

## 0. Install `mw`

Install from this checkout:

```bash
./install.sh
mw validate examples/hello-shell/blueprint.mw.json
```

Update after pulling changes:

```bash
git pull --ff-only
./install.sh
```

Uninstall:

```bash
./uninstall.sh
```

## 1. Validate artifacts

```bash
go run ./cmd/mw validate examples/hello-shell/blueprint.mw.json
go run ./cmd/mw validate examples/hello-shell/factory.mw.json
```

Machine-readable validation:

```bash
go run ./cmd/mw validate --json examples/hello-shell/blueprint.mw.json
```

## 2. Inspect artifacts

```bash
go run ./cmd/mw inspect examples/hello-shell/factory.mw.json
go run ./cmd/mw inspect --json examples/hello-output/blueprint.mw.json
```

## 3. Normalize artifacts

Print canonical JSON:

```bash
go run ./cmd/mw normalize examples/hello-shell/blueprint.mw.json
```

Check canonical formatting:

```bash
go run ./cmd/mw normalize --check --json examples/hello-shell/blueprint.mw.json
```

Rewrite a JSON artifact in place:

```bash
go run ./cmd/mw normalize --write examples/hello-shell/blueprint.mw.json
```

`--write` only supports `.json` files because canonical artifacts are JSON.

## 4. Run a minimal blueprint

```bash
go run ./cmd/mw run examples/hello-shell/blueprint.mw.json
# or, for bundle-style examples:
go run ./cmd/mw run examples/hello-shell
```

Inspect latest run:

```bash
run=$(find .millwright/runs -mindepth 1 -maxdepth 1 -type d | sort | tail -1)
cat "$run/run.json"
cat "$run/events.jsonl"
cat "$run/steps/hello/logs.txt"
```

## 5. Run with input

```bash
go run ./cmd/mw run \
  --input '{"name":"millwright"}' \
  examples/hello-input/blueprint.mw.json
```

## 6. Run through a factory

```bash
go run ./cmd/mw run examples/hello-shell/factory.mw.json
```

Factories bind blueprint capabilities to concrete providers.

## 7. Dogfood PR review example

See [`../examples/pr-review-latest-gh-cli/README.md`](../examples/pr-review-latest-gh-cli/README.md).

Dry run:

```bash
go run ./cmd/mw run \
  --input '{"repository":"OWNER/REPO"}' \
  examples/pr-review-latest-gh-cli/factory.mw.json
```

## 8. Package agent assets (optional)

Bundle schemas, conformance fixtures, contracts, key docs, and examples for offline/embedded agent use:

```bash
./scripts/package-agent-assets.sh
# custom output directory:
./scripts/package-agent-assets.sh ./dist/my-agent-assets
```

Verify package shape:

```bash
./scripts/check-agent-assets-package.sh
```

## Current limitations

The Go implementation uses Temporal as the default local runtime for trusted machines. `install.sh` installs the Temporal CLI dependency by default, and for local addresses `mw run` auto-starts the Temporal dev server and worker when needed.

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
- basic `for_each` + `do` sequential expansion
- basic step retry (`retry.max_attempts`, `retry.delay_ms`)
- basic read-only gating (`spec.policy.read_only`)
- run records/events/logs

Not implemented yet:

- production cron scheduling
- durable retries/resume execution
- parallel `for_each` execution
- SDK-native GitHub/pi/Claude providers
- Convex/GitHub Actions bootstrap targets
