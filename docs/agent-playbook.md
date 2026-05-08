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
go run ./cmd/mw validate examples/<file>.mw.json
```

For machine-readable errors:

```bash
go run ./cmd/mw validate --json examples/<file>.mw.json
```

## Bundle hygiene loop (before handing off)

For any new/edited factory bundle, run:

```bash
mw validate <blueprint-or-factory>
mw lint --json <bundle-or-artifact>
mw doctor <factory-or-dir>
mw test-bundle --json <bundle-dir>
mw normalize --check <blueprint-or-factory>
```

If normalize check fails, rewrite canonical JSON:

```bash
mw normalize --write <artifact.json>
```

## Capability intent conventions

- Use `agent.review` for analysis/review output (read-oriented behavior).
- Use `agent.code` for steps that are intended to modify local workspace files.
- If a bundle accepts an input field, reference it in the workflow or output (avoid dead input fields).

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
- Keep custom execution helpers minimal; prefer runtime adapters for orchestration behavior.
- Do not add production workflow-engine features to Millwright core unless explicitly requested.
- Prefer clear names over clever abstractions.
- Add tests for runtime behavior.

## Common tasks

### Add a blueprint example

1. Create `examples/name/blueprint.mw.json`.
2. Validate it:

```bash
go run ./cmd/mw validate examples/name/blueprint.mw.json
```

3. If executable, run it:

```bash
go run ./cmd/mw run examples/name/blueprint.mw.json
```

4. Add docs if it demonstrates new behavior.

### Add a factory example

1. Create `examples/name/factory.mw.json`.
2. Ensure `spec.blueprint.ref` resolves relative to the factory file (usually `./blueprint.mw.json`).
3. Bind all capabilities in `spec.providers`.
4. Validate and run.

### Add provider behavior

For user-defined providers, prefer a CLI-loadable `kind: Provider` artifact plus a command implementation under the example or integration being added. Run it with `mw run --provider <provider-file> ...`.

For built-in/reference providers:

1. Update the Go execution provider helpers (`sdk/go/execution/` today, planned `sdk/go/execution/`) or a new provider file.
2. Register the provider in `NewDefaultProviderRegistry`.
3. Add tests.
4. Update provider/capability docs.

## Fast check loop for agent-authored bundles

```bash
./scripts/check-agent-workflows.sh
# strict lint mode:
MW_STRICT_LINT=true ./scripts/check-agent-workflows.sh
```

You can also pass explicit directories:

```bash
./scripts/check-agent-workflows.sh examples /workspace/.millwright/bundles
```

## Current executable dogfood examples

```bash
go run ./cmd/mw run examples/hello-shell/blueprint.mw.json
go run ./cmd/mw run --input '{"name":"millwright"}' examples/hello-input/blueprint.mw.json
go run ./cmd/mw run examples/hello-output/blueprint.mw.json
go run ./cmd/mw run examples/conditionals/blueprint.mw.json
go run ./cmd/mw run examples/hello-shell/factory.mw.json
```

PR review dogfood:

```bash
go run ./cmd/mw run \
  --input '{"repository":"OWNER/REPO"}' \
  examples/pr-review-latest-gh-cli/factory.mw.json
```
