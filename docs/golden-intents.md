# Golden intent-to-artifact mappings

These mappings give agents canonical bundle targets for common intents.

## Intent: "Review open PRs for a repo and optionally post review drafts"

Use:

- `examples/pr-review-latest-gh-cli/`

Expected structure:

- `blueprint.mw.json`
- `factory.mw.json`
- `providers/*.provider.mw.json`
- `providers/*.sh`
- `skills/*.md`
- `input.sample.json`

## Intent: "Process a collection with retries and read-only safety"

Use:

- `examples/for-each-retry-read-only/`

Expected behavior:

- `for_each` + `do` structure
- retries on flaky external capabilities
- `spec.policy.read_only=true`

## Intent: "Run local dogfood factory bundles"

Use:

- `/workspace/.millwright/pr-review-sweep/`
- `/workspace/.millwright/sentry-critical-to-pr/`

These are operational bundles and should remain conservative by default (dry/run-safe settings unless explicitly enabled).
