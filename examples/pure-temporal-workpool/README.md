# pure-temporal-workpool

End-to-end **pure Temporal** local workpool demo for the Linear → implement/review → PR flow.

This is intentionally outside Millwright artifacts so you can compare a direct Temporal approach.

## Prereqs

- Temporal CLI (`temporal`)
- `claude` CLI on PATH
- `gh` CLI on PATH (for non-dry-run PR creation)
- `LINEAR_API_KEY` in env

```bash
export LINEAR_API_KEY=lin_api_xxx
```

## One-command full mode (recommended)

Starts Temporal dev server (if needed), worker, an immediate run, and continuous poller with `dry-run=false`:

```bash
LINEAR_API_KEY=lin_api_xxx ./examples/pure-temporal-workpool/start-full.sh
```

Optional overrides:

```bash
TASK_QUEUE=factory-linear-planned-to-pr \
FACTORY_NAME=linear-planned-to-pr \
TEAM_KEY=ENG \
INTERVAL=90s \
BASE_BRANCH=main \
MODEL=sonnet \
LINEAR_API_KEY=lin_api_xxx \
./examples/pure-temporal-workpool/start-full.sh
```

## Start Temporal

```bash
temporal server start-dev
```

## Start worker (terminal A)

```bash
go run ./examples/pure-temporal-workpool worker \
  --task-queue factory-linear-planned-to-pr
```

## Run once (terminal B)

Dry-run (default):

```bash
go run ./examples/pure-temporal-workpool run \
  --task-queue factory-linear-planned-to-pr \
  --factory linear-planned-to-pr \
  --team ENG \
  --planned-state Planned \
  --in-progress-state "In Progress" \
  --in-review-state "In Review" \
  --base-branch main \
  --dry-run=true
```

Specific ticket:

```bash
go run ./examples/pure-temporal-workpool run \
  --task-queue factory-linear-planned-to-pr \
  --ticket ENG-695
```

Non-dry-run (opens PR and updates Linear to In Review):

```bash
go run ./examples/pure-temporal-workpool run \
  --task-queue factory-linear-planned-to-pr \
  --dry-run=false
```

## Always-on poller (terminal B)

```bash
go run ./examples/pure-temporal-workpool poller \
  --task-queue factory-linear-planned-to-pr \
  --factory linear-planned-to-pr \
  --team ENG \
  --interval 90s \
  --dry-run=true
```

## Plan doc requirements

The selected Linear issue must resolve to plan text from either:

1. first attachment URL content, or
2. first markdown link in description, or
3. description text directly.

The plan text must include one line with repo location:

- `repo_path: /workspace/...` or
- `repo: /workspace/...` or
- `repository: /workspace/...`

## Notes

- Review loop is bounded to 3 iterations.
- Review step requires first non-empty line `PASS` or `FAIL`.
- Implementation/review steps run in a dedicated git worktree (not your main checkout) to avoid stray local changes affecting runs.
- Worker/poller are long-running process examples, not production hardening.
