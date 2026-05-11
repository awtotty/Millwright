# Future examples

This page tracks scenario ideas that are useful for pressure-testing the protocol but are not currently kept as executable example bundles.

## PR review cron factory

Goal:

```text
On a cron trigger, check GitHub for open PRs in a repository. If a PR does not have a review, ask an agent to write a PR review and post that review back to GitHub.
```

The current executable dogfood paths are [`../examples/linear-planned-to-pr/`](../examples/linear-planned-to-pr/) and [`../examples/sentry-critical-to-pr/`](../examples/sentry-critical-to-pr/). A future cron version would add host/runtime scheduling and possibly iteration over multiple items.

Intended capabilities:

```text
github.pr.list
github.pr.reviews.list
data.filter
agent.review
github.pr.review.create
```

Potential providers:

```text
gh-cli -> GitHub PR list/review operations
builtin-data    -> deterministic filtering
pi              -> agent.review
```

Not implemented in the current runtime:

- production schedule trigger execution
- `data.filter` provider
- `for_each` workflow primitive
- durable retry/queue semantics

## Proposed `for_each` shape

A possible future control-flow primitive:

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
