# PR review latest gh-cli dogfood example

This is a provider-based variant of the local PR review dogfood factory.

It uses providers for GitHub reads and review drafting:

```text
github.pr.list          -> gh-cli
github.pr.reviews.list  -> gh-cli
github.pr.diff          -> gh-cli
agent.review            -> claude-cli
```

Then it uses one small `shell.exec` step to summarize structured output and optionally post the review while `github.pr.review.create` is not implemented yet.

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

The older all-shell example handles the no-open-PR case inside shell. This provider-based example demonstrates the direction for declarative provider steps while documenting the missing conditional/skip primitive.

Existing reviews are handled by the final shell step: if the latest PR already has reviews, it writes structured output with `status: "already_reviewed"` and exits successfully. Because there are no conditionals yet, `agent.review` still runs before that final skip decision.

## Requirements

Installed locally:

```bash
gh
jq
claude
```

Authenticated GitHub CLI:

```bash
gh auth status
```

Authenticated/local Claude CLI configured for:

```bash
claude -p "Say hello"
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
cat "$run/steps/draft_review/output.json"
cat "$run/steps/review_latest_pr/output.json"
cat "$run/steps/review_latest_pr/logs.txt"
```

## Skill file

The `agent.review` step references the local skill file directly:

```json
"skills": [
  { "file": "./examples/skills/pr-review-draft.md" }
]
```

This is a prototype skill-resolution convention for the `claude-cli` provider. Future providers may resolve portable skill refs through factory skill bindings or provider-native skill systems.

## Post the review

Only the final shell step posts, and only when `post_review` is true.

```json
"vars": {
  "post_review": "true"
}
```

The `agent.review` provider should only write the review body to stdout/outputs. It should not post/comment/approve/request changes directly.
