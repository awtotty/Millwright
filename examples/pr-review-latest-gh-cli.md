# PR review latest gh-cli dogfood example

This is a provider-based variant of the local PR review dogfood factory.

It uses `gh-cli` provider capabilities for GitHub read operations:

```text
github.pr.list
github.pr.reviews.list
github.pr.diff
```

Then it uses one `shell.exec` step to run the local review command and optionally post the review.

## Files

```text
examples/pr-review-latest-gh-cli.orc.json
examples/pr-review-latest-gh-cli.factory.orc.json
examples/skills/pr-review-draft.md
```

## Current limitation

This example intentionally avoids adding workflow conditionals for now.

It expects the repository to have at least one open PR. If there are no open PRs, the expression below cannot resolve because `pull_requests.0` does not exist:

```text
${steps.latest_pr.outputs.pull_requests.0.number}
```

The older all-shell example handles the no-open-PR case inside shell. This provider-based example demonstrates the direction for declarative GitHub reads while documenting the missing conditional/skip primitive.

Existing reviews are still handled by the final shell step: if the latest PR already has reviews, it writes structured output with `status: "already_reviewed"` and exits successfully.

## Requirements

Installed locally:

```bash
gh
jq
```

Authenticated GitHub CLI:

```bash
gh auth status
```

Optional local review agent:

```bash
claude
```

## Dry run

By default, `post_review` is false, so the factory does not post the generated review.

```bash
go run ./cmd/orc run \
  --input '{"repository":"OWNER/REPO"}' \
  examples/pr-review-latest-gh-cli.factory.orc.json
```

Inspect structured output and logs:

```bash
run=$(find .orc/runs -mindepth 1 -maxdepth 1 -type d | sort | tail -1)
cat "$run/output.json"
cat "$run/steps/latest_pr/output.json"
cat "$run/steps/reviews/output.json"
cat "$run/steps/review_latest_pr/output.json"
cat "$run/steps/review_latest_pr/logs.txt"
```

## Skill file

The factory command reads the local skill file from:

```text
examples/skills/pr-review-draft.md
```

The factory exposes this path as:

```text
ORC_VAR_REVIEW_SKILL_FILE
```

This is a prototype skill-resolution convention for shell-based examples. Future `agent.review` providers may resolve `with.skills` directly.

## Post the review

Only the final shell step posts, and only when `post_review` is true.

```json
"vars": {
  "post_review": "true"
}
```

The review command itself should only write the review body to stdout. It should not post/comment/approve/request changes directly.
