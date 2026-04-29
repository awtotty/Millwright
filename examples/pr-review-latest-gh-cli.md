# PR review latest gh-cli dogfood example

This is a provider-based variant of the local PR review dogfood factory.

It uses providers for candidate selection and review drafting:

```text
github.pr.review_candidate -> gh-cli
agent.review               -> claude-cli
github.pr.review.create    -> gh-cli, gated by post_review
shell.exec                 -> final structured output materialization
```

The domain-specific `github.pr.review_candidate` capability keeps common GitHub branching out of generic workflow control flow. It returns a stable shape whether a review candidate is found or not.

## Files

```text
examples/pr-review-latest-gh-cli.orc.json
examples/pr-review-latest-gh-cli.factory.orc.json
examples/skills/pr-review-draft.md
```

## Behavior

- if there are no open PRs, `candidate.found` is false and the run output reports `status: "no_open_prs"`
- if the latest PR already has reviews, `candidate.found` is false and the run output reports `status: "already_reviewed"`
- if the latest PR has no reviews, `candidate.found` is true, `agent.review` drafts a review, and `github.pr.review.create` posts only when `post_review` is true

The `agent.review` step receives `enabled: ${steps.candidate.outputs.found}`. When disabled, the `claude-cli` provider returns a skipped result without invoking Claude. This keeps the workflow simple without encoding all PR-review branching in generic control flow.

The final shell step is `finalize_output`; it only materializes consistent structured output from the candidate, draft, and post steps.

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
cat "$run/steps/candidate/output.json"
cat "$run/steps/draft_review/output.json"
cat "$run/steps/post_review/output.json"
cat "$run/steps/finalize_output/output.json"
cat "$run/steps/finalize_output/logs.txt"
```

If `candidate.found` is false, `draft_review` will complete with a skipped provider result and Claude will not be invoked.

## Skill file

The `agent.review` step references the local skill file directly:

```json
"skills": [
  { "file": "./examples/skills/pr-review-draft.md" }
]
```

This is a prototype skill-resolution convention for the `claude-cli` provider. Future providers may resolve portable skill refs through factory skill bindings or provider-native skill systems.

## Post the review

Only the `github.pr.review.create` provider step posts, and only when `post_review` is true. The default factory keeps it false.

```json
"vars": {
  "post_review": "true"
}
```

The `agent.review` provider should only write the review body to stdout/outputs. It should not post/comment/approve/request changes directly.
