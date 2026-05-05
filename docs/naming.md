# Naming: millwright / mw

The rename from `orc` to **millwright** is complete.

## Canonical names

| Concept | Name |
|---|---|
| Protocol | `millwright` |
| CLI | `mw` |
| Go module | `github.com/millwright-run/millwright` |
| Go SDK package | `sdk/go/` (`import millwright "github.com/millwright-run/millwright/sdk/go"`) |
| Go execution helpers | currently `sdk/go/execution/`; planned `sdk/go/execution/` |
| Go Temporal adapter | currently `sdk/go/adapters/temporal/`; planned `sdk/go/adapters/temporal/` |
| Schema base URL | `https://millwright.run/schemas/v0.1/...` |
| Artifact examples | `*.mw.json`, `*.mw.yaml` |
| Protocol version field | `"millwright": "0.1"` |

## Conventions

- Use **`millwright`** in prose, docs, and protocol references.
- Use **`mw`** for command-line usage and short examples.
- Runtime output is stored under `.millwright/runs/...`.
- Local shell provider exports `MW_RUN_DIR`, `MW_STEP_DIR`, and `MW_VAR_*`.

## Rationale

- `millwright` matches the protocol purpose: defining and operating software factories.
- `mw` keeps CLI usage short and ergonomic.
- The split mirrors common tool naming patterns: formal name + compact command alias.
