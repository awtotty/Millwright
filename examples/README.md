# Examples

Each example lives in its own directory. Nontrivial examples are self-contained factory bundles: blueprint, factory, provider artifacts, scripts, skills, and local notes live together.

## Executable basics

- [`hello-shell/`](hello-shell/) — minimal `shell.exec` blueprint and factory.
- [`hello-input/`](hello-input/) — input interpolation.
- [`hello-output/`](hello-output/) — run output materialization.
- [`conditionals/`](conditionals/) — step-level `if` conditionals.
- [`shell-output-file/`](shell-output-file/) — structured shell outputs via `with.output_file`.
- [`for-each-retry-read-only/`](for-each-retry-read-only/) — basic `for_each`, retry, and read-only policy override.

## Command provider bundles

- [`command-provider-echo/`](command-provider-echo/) — smallest factory-local command provider example.
- [`github-pr-latest-gh-cli/`](github-pr-latest-gh-cli/) — read-only GitHub PR capabilities through a factory-local `gh` command provider.
- [`pr-review-latest-gh-cli/`](pr-review-latest-gh-cli/) — canonical provider-based PR review dogfood with factory-local GitHub and Claude command providers.

## Convention

Each example bundle uses role-based filenames:

- `blueprint.mw.json`
- `factory.mw.json` (when needed)
- `providers/*.provider.mw.json` (+ optional scripts)
- `skills/` (optional)

Use `providers/` next to a factory for command provider artifacts. `mw run` discovers these automatically when running that factory through the Temporal adapter.

`mw run` also accepts an example directory directly. It resolves `factory.mw.json` first, then `blueprint.mw.json`.
