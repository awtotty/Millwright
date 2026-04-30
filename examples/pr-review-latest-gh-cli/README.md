# PR review latest gh-cli dogfood example

This is a provider-based variant of the local PR review dogfood factory.

It uses providers for candidate selection and review drafting:

```text
github.pr.review_candidate -> gh-cli-command
agent.review               -> claude-cli-command
github.pr.review.create    -> gh-cli-command, gated by post_review
```

The domain-specific `github.pr.review_candidate` capability keeps common GitHub branching out of generic workflow control flow. It returns a stable shape whether a review candidate is found or not.

## Files

```text
examples/pr-review-latest-gh-cli/pr-review-latest-gh-cli.orc.json
examples/pr-review-latest-gh-cli/pr-review-latest-gh-cli.factory.orc.json
examples/pr-review-latest-gh-cli/skills/pr-review-draft.md
examples/pr-review-latest-gh-cli/providers/gh-cli.provider.orc.json
examples/pr-review-latest-gh-cli/providers/claude-cli.provider.orc.json
```

## Behavior

- if there are no open PRs, `candidate.found` is false and the run output reports `status: "no_open_prs"`
- if the latest PR already has reviews, `candidate.found` is false and the run output reports `status: "already_reviewed"`
- if the latest PR has no reviews, `candidate.found` is true, `agent.review` drafts a review, and `github.pr.review.create` posts only when `post_review` is true

The `agent.review` and `github.pr.review.create` steps use step-level `if` predicates. If there is no review candidate, Claude is not invoked. If `post_review` is false, GitHub review creation is not invoked.

Run output is materialized directly from the candidate, draft, and post provider steps; there is no final shell output step.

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

The factory configures the Claude provider explicitly:

```json
"agent.review": {
  "provider": "claude-cli-command",
  "config": {
    "command": "claude",
    "args": ["-p"]
  }
}
```

To use a different wrapper command or model, edit this provider config. For example:

```json
"config": {
  "command": "claude",
  "args": ["-p"],
  "model": "claude-sonnet-4"
}
```

## Dry run

By default, `post_review` is false, so the factory does not post the generated review.

```bash
go run ./cmd/orc run \
  --input '{"repository":"OWNER/REPO"}' \
  examples/pr-review-latest-gh-cli/pr-review-latest-gh-cli.factory.orc.json
```

Inspect structured output and logs:

```bash
run=$(find .orc/runs -mindepth 1 -maxdepth 1 -type d | sort | tail -1)
cat "$run/output.json"
cat "$run/steps/candidate/output.json"
cat "$run/steps/draft_review/output.json"
cat "$run/steps/post_review/output.json"
```

If `candidate.found` is false, `draft_review` will be recorded as skipped and Claude will not be invoked. If `post_review` is false, `post_review` will be recorded as skipped and no GitHub review will be posted.

## Skill file

The `agent.review` step references the local skill file directly:

```json
"skills": [
  { "file": "./examples/pr-review-latest-gh-cli/skills/pr-review-draft.md" }
]
```

This is a prototype skill-resolution convention for the `claude-cli-command` provider. Future providers may resolve portable skill refs through factory skill bindings or provider-native skill systems.

## Post the review

Only the `github.pr.review.create` provider step posts, and only when `post_review` is true. The default factory keeps it false.

```json
"vars": {
  "post_review": "true"
}
```

The `agent.review` provider should only write the review body to stdout/outputs. It should not post/comment/approve/request changes directly.
