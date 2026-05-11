# linear-planned-to-pr

Factory bundle to:

1. pick top `Planned` Linear ticket in `ENG`
2. select top planned ticket and use attachment text if available, otherwise issue description as implementation plan
3. mark ticket `In Progress`
4. implement + review loop until review starts with `PASS`
5. draft PR title/body
6. optionally commit + push branch and open PR (`dry_run=false`)
7. mark ticket `In Review` and comment PR URL

## Auth

Linear auth is env-only at runtime:

```bash
export LINEAR_API_KEY=lin_api_xxx
```

No API key is written to artifact files by this bundle.

## Run

```bash
mw run ./examples/linear-planned-to-pr
```

Or explicit input:

```bash
mw run --input '{"team_key":"ENG","planned_state":"Planned","in_progress_state":"In Progress","in_review_state":"In Review","base_branch":"main","dry_run":true}' ./examples/linear-planned-to-pr/factory.mw.json
```

## Bundle scenario tests

This bundle includes deterministic scenario fixtures under `tests/` for `mw test-bundle`:

- `dry-run-success.json`
- `review-contract-failure.json`

Run:

```bash
mw test-bundle --json ./examples/linear-planned-to-pr
```

## Provider contracts

`linear.ticket.pick_planned` outputs:

- `ticket_id`
- `ticket_identifier`
- `ticket_title`
- `ticket_url`
- `plan_doc`
- `branch_name`
- `repo_path` (parsed from plan markdown line `repo_path: /workspace/your-repo`)

`linear.ticket.claim` / `linear.ticket.mark_in_review` outputs:

- `updated` (bool)
- `ticket_id`
- `ticket_identifier`

`linear.ticket.comment_pr` outputs:

- `commented` (bool)
- `pr_url`
- `comment_id`

## Notes

This bundle now includes typed step output contracts (`step.contract.output.schema`) on key workflow steps to reduce agent/provider output drift.

This is hardened but still depends on your Linear workspace attachment field shape. If your workspace differs, adjust `providers/linear-graphql-provider.sh` query blocks.

Implementation plan markdown must include:

```md
repo_path: /workspace/your-repo
```
