# Agent playbook

This file is for coding agents working in this repository.

## Start here

Read in order:

1. [`../AGENTS.md`](../AGENTS.md)
2. [`vision.md`](vision.md)
3. [`decisions.md`](decisions.md)
4. [`quickstart.md`](quickstart.md)
5. [`protocol-objects.md`](protocol-objects.md)
6. [`blueprints.md`](blueprints.md)
7. [`factories.md`](factories.md)
8. [`implementation.md`](implementation.md)

## Validate before and after changes

Run:

```bash
go test ./...
```

Validate all examples you touch:

```bash
go run ./cmd/orc validate examples/<file>.orc.json
```

For machine-readable errors:

```bash
go run ./cmd/orc validate --json examples/<file>.orc.json
```

## Artifact conventions

- Canonical protocol artifacts are JSON.
- YAML is a human-friendly projection.
- Prefer singular `spec.input` and `spec.output`.
- Step outputs remain plural as `steps.<step_id>.outputs`.
- Durable files/resources are artifacts, not run output.
- Do not add implicit messaging or actor concepts.

## Implementation conventions

- Keep protocol behavior schema-first and language-neutral.
- Do not make Go structs the protocol source of truth.
- Keep the local runner minimal.
- Do not add production workflow-engine features unless explicitly requested.
- Prefer clear names over clever abstractions.
- Add tests for runtime behavior.

## Common tasks

### Add a blueprint example

1. Create `examples/name/name.orc.json`.
2. Validate it:

```bash
go run ./cmd/orc validate examples/name/name.orc.json
```

3. If executable, run it:

```bash
go run ./cmd/orc run examples/name/name.orc.json
```

4. Add docs if it demonstrates new behavior.

### Add a factory example

1. Create `examples/name/name.factory.orc.json`.
2. Ensure `spec.blueprint.ref` resolves relative to the factory file.
3. Bind all capabilities in `spec.providers`.
4. Validate and run.

### Add provider behavior

For user-defined providers, prefer a CLI-loadable `kind: Provider` artifact plus a command implementation under the example or integration being added. Run it with `orc run --provider <provider-file> ...`.

For built-in/reference providers:

1. Update `orc/provider.go` or a new provider file.
2. Register the provider in `NewDefaultProviderRegistry`.
3. Add tests.
4. Update provider/capability docs.

## Current executable dogfood examples

```bash
go run ./cmd/orc run examples/hello-shell/hello-shell.orc.json
go run ./cmd/orc run --input '{"name":"orc"}' examples/hello-input/hello-input.orc.json
go run ./cmd/orc run examples/hello-output/hello-output.orc.json
go run ./cmd/orc run examples/conditionals/conditionals.orc.json
go run ./cmd/orc run examples/hello-shell/hello-shell.factory.orc.json
```

PR review dogfood:

```bash
go run ./cmd/orc run \
  --input '{"repository":"OWNER/REPO"}' \
  examples/pr-review-latest-gh-cli/pr-review-latest-gh-cli.factory.orc.json
```
