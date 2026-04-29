# Conditionals

Conditionals let blueprints express simple, inspectable step gating without pushing every decision into shell scripts or provider code.

They should stay small. They are not a general-purpose workflow language.

## Step `if`

A step may include an `if` predicate:

```json
{
  "id": "draft_review",
  "if": "${steps.candidate.outputs.found}",
  "uses": "agent.review"
}
```

If the predicate evaluates to true, the step runs normally.

If it evaluates to false, the step is recorded as skipped with empty outputs:

```json
{
  "phase": "skipped",
  "reason": "condition_false",
  "condition": "${steps.candidate.outputs.found}",
  "outputs": {},
  "artifacts": {}
}
```

Skipped steps are successful from the scheduler's perspective. Dependent steps may still run, but they must not reference missing skipped outputs unless their own condition prevents evaluation.

## Predicate scope

Predicates may read:

```text
input
trigger
steps
run
artifacts
vars
```

`vars` contains factory vars.

## Predicate language

The initial predicate language is deliberately small:

- full expression wrapper: `${ ... }`
- boolean path expressions: `${steps.candidate.outputs.found}`
- comparisons: `==`, `!=`, `>`, `>=`, `<`, `<=`
- booleans: `true`, `false`
- numbers
- quoted strings
- boolean conjunction/disjunction with `&&` and `||`
- existing path expressions, including array indexes

Examples:

```text
${steps.latest_pr.outputs.count > 0}
${steps.reviews.outputs.count == 0}
${vars.post_review == 'true'}
${steps.candidate.outputs.found == true && vars.post_review == 'true'}
${input.repository != ''}
```

No arithmetic, functions, regexes, ternary operators, or loops initially.

## Design boundary

Use conditionals for simple optional steps:

```text
run this step only if a candidate exists
post only if configured to post
run deployment only on main
```

Avoid using conditionals to model complex domain branching. Prefer capabilities/providers that return stable domain-specific outputs.

For example, instead of modeling all PR-review branching with generic workflow control flow, use a capability such as `github.pr.review_candidate` that returns:

```json
{
  "found": false,
  "status": "already_reviewed",
  "skip_reason": "PR already has 1 review(s)"
}
```

or:

```json
{
  "found": true,
  "status": "review_candidate_found",
  "diff": "diff --git ..."
}
```

Then the workflow can stay simple.

## Non-goals

Avoid for now:

- `while` loops
- unbounded retries
- mutable workflow variables
- nested scripting languages
- exception handling DSLs
- compensation logic
- dynamic queues or subscriptions
- skipped-step output defaults

If output shaping becomes complex, prefer a provider or final summarization step with a stable input shape.

## Fallback expressions

Output materialization may use `??` to provide a fallback when a referenced value is missing or null:

```json
"review_body": "${steps.draft_review.outputs.body ?? null}",
"status": "${steps.post_review.outputs.status ?? steps.candidate.outputs.final_status}"
```

Fallbacks are intended for run output materialization and simple optional outputs. They should not become a substitute for clear capability contracts.
