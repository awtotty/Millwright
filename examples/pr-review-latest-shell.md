# PR review latest shell dogfood example

This is a minimal executable dogfood factory that uses the current local runner and `shell.exec` only.

It checks the latest open PR in a GitHub repository. If that PR has no reviews, it generates a review body locally and optionally posts it as a GitHub PR review comment.

## Files

```text
examples/pr-review-latest-shell.orc.json
examples/pr-review-latest-shell.factory.orc.json
```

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

## Dry run

This will inspect the latest open PR and print a placeholder review body if the PR has no reviews. It will not post anything.

```bash
go run ./cmd/orc run \
  --input '{"repository":"OWNER/REPO"}' \
  examples/pr-review-latest-shell.factory.orc.json
```

Inspect structured output and logs:

```bash
run=$(find .orc/runs -mindepth 1 -maxdepth 1 -type d | sort | tail -1)
cat "$run/output.json"
cat "$run/steps/review_latest_pr/output.json"
cat "$run/steps/review_latest_pr/logs.txt"
```

The shell step writes structured fields through `with.output_file: "output.json"`, while stdout/stderr remain available for logs and summaries.

## Use a local agent command

Set `spec.vars.review_command` in `examples/pr-review-latest-shell.factory.orc.json` to a command that writes the review body to stdout.

The default factory command uses `examples/skills/pr-review-draft.md` as a local markdown skill file. This is a prototype skill-resolution convention for the shell example; future `agent.review` providers may resolve `with.skills` directly.

Important: the review command must only draft text. It must not post to GitHub itself. Posting is controlled separately by `spec.vars.post_review`.

Factory vars are exposed to `shell.exec` as environment variables with an `ORC_VAR_` prefix, so `review_command` becomes `ORC_VAR_REVIEW_COMMAND` and `review_skill_file` becomes `ORC_VAR_REVIEW_SKILL_FILE`.

The review command receives these environment variables. For this prototype, the agent command runs in your normal local environment so it can inspect what it needs. The prompt should clearly instruct the agent to write the review body to stdout only and not post/comment/approve/request changes itself.

The outer `shell.exec` step also receives `ORC_RUN_DIR` and `ORC_STEP_DIR`. The blueprint uses `ORC_STEP_DIR/output.json` to pass structured output back to the runner.

```text
REPOSITORY
PR_NUMBER
PR_URL
PR_TITLE
PR_AUTHOR
PR_DIFF_FILE
```

Simple test command in the factory:

```json
"vars": {
  "post_review": "false",
  "review_skill_file": "./examples/skills/pr-review-draft.md",
  "review_command": "printf 'Automated review for %s\\n\\n' \"$PR_URL\"; head -40 \"$PR_DIFF_FILE\""
}
```

Then run:

```bash
go run ./cmd/orc run \
  --input '{"repository":"OWNER/REPO"}' \
  examples/pr-review-latest-shell.factory.orc.json
```

## Post the review

By default this example is a dry run. Only the shell blueprint should post the review, and only when `post_review` is true. The agent command should never post directly; it should only write the review body to stdout.

To post the review as a GitHub review comment, set this in the factory:

```json
"vars": {
  "post_review": "true"
}
```

Then run the factory again.

## pi/claude integration

Once you know the local command shape for your setup, put it in `spec.vars.review_command`. To reuse the local skill file, read `$ORC_VAR_REVIEW_SKILL_FILE` from the command.

Example placeholders:

```json
{
  "review_command": "pi run --prompt \"Review PR $PR_URL using the diff at $PR_DIFF_FILE\""
}
```

```json
{
  "review_skill_file": "./examples/skills/pr-review-draft.md",
  "review_command": "claude -p \"$(cat \\\"$ORC_VAR_REVIEW_SKILL_FILE\\\")\\n\\nRepository: $REPOSITORY\\nPR: $PR_URL\\nDiff:\\n$(cat \\\"$PR_DIFF_FILE\\\")\""
}
```

The contract is: the command should print the review body to stdout and must not post/comment/approve/request changes itself.
