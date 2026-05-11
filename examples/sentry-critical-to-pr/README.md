# sentry-critical-to-pr (dry)

Dry local planning factory for production critical Sentry issues.

Auth: uses your existing `sentry` CLI authentication/session by default. `SENTRY_AUTH_TOKEN` env is optional.

- Uses `targets` mapping (`repo` + `project`) to tie issues to repos.
- Fetches critical+production issues.
- Runs per-issue dry plans with Claude (Haiku).
- Never pushes branches or opens PRs.

## Run

```bash
mw doctor ./examples/sentry-critical-to-pr
mw run --input '{"organization":"fml-inc","max_issues":10,"open_pr":false,"targets":[{"repo":"fml-inc/fml","project":"fml"},{"repo":"fml-inc/panopticon","project":"panopticon"},{"repo":"fml-inc/observe","project":"observe"}]}' ./examples/sentry-critical-to-pr/factory.mw.json
```
