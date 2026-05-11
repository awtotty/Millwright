# Examples

Each example lives in its own directory. Nontrivial examples are self-contained factory bundles: blueprint, factory, provider artifacts, scripts, skills, and local notes live together.

## Recommended dogfood bundles (start here)

- [`local-feature-fix-loop/`](local-feature-fix-loop/) — low-stakes local mission-style execution loop driven by a prewritten plan doc.
- [`linear-planned-to-pr/`](linear-planned-to-pr/) — primary dogfood bundle (Linear planned ticket → implementation → review loop → PR flow).
- [`sentry-critical-to-pr/`](sentry-critical-to-pr/) — dry-run Sentry critical issue planning bundle.

## Executable basics

- [`hello-shell/`](hello-shell/) — minimal `shell.exec` blueprint and factory.
- [`hello-input/`](hello-input/) — input interpolation.
- [`hello-output/`](hello-output/) — run output materialization.
- [`conditionals/`](conditionals/) — step-level `if` conditionals.
- [`shell-output-file/`](shell-output-file/) — structured shell outputs via `with.output_file`.
- [`for-each-retry-read-only/`](for-each-retry-read-only/) — basic `for_each`, retry, and read-only policy override.

## Reference provider bundle

- [`command-provider-echo/`](command-provider-echo/) — smallest factory-local command provider example.


## Convention

Each example bundle uses role-based filenames:

- `blueprint.mw.json`
- `factory.mw.json` (when needed)
- `providers/*.provider.mw.json` (+ optional scripts)
- `skills/` (optional)

Use `providers/` next to a factory for command provider artifacts. `mw run` discovers these automatically when running that factory through the Temporal adapter.

`mw run` also accepts an example directory directly. It resolves `factory.mw.json` first, then `blueprint.mw.json`.
