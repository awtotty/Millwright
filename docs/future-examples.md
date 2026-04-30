# Future examples

Some examples intentionally describe desired protocol capabilities that the current reference runtime does not execute yet. These examples are useful for pressure-testing the protocol and guiding implementation.

## PR review cron factory

Files:

```text
examples/pr-review-cron.orc.json
examples/pr-review-cron.factory.orc.json
```

Goal:

```text
On a cron trigger, check GitHub for open PRs in a repository. If a PR does not have a review, ask a pi-backed agent to write a PR review and post that review back to GitHub.
```

Intended capabilities:

```text
github.pr.list
github.pr.reviews.list
data.filter
agent.review
github.pr.review.create
```

Intended providers:

```text
gh-cli-command       -> GitHub PR list/review operations
builtin-data -> deterministic filtering
pi           -> agent.review
```

Not implemented in the current runtime:

- schedule trigger execution
- `gh-cli-command` provider
- `pi` provider
- `data.filter` provider
- `agent.review` capability
- `github.pr.review.create` capability
- `for_each` workflow primitive
- `factory.vars` expression root

## Proposed `for_each` shape

The example includes a strawman control-flow primitive:

```json
{
  "id": "review_each_unreviewed_pr",
  "for_each": "${steps.find_unreviewed_prs.outputs.pull_requests}",
  "as": "pr",
  "do": [
    {
      "id": "write_review",
      "uses": "agent.review",
      "with": {
        "pull_request_url": "${pr.url}"
      }
    }
  ]
}
```

This is not accepted protocol yet. Open questions:

- Should `for_each` be a step field or a separate control step kind?
- How should nested step IDs be represented in run status?
- How should outputs from each iteration be collected?
- What expression roots are available inside the loop body?
- How do failures in one iteration affect the whole run?

## Dogfooding path

A near-term executable dogfood version may use only `shell.exec` with local `gh`, `pi`, and/or `claude` commands. Once the command shapes are known, we can factor those into dedicated providers.
