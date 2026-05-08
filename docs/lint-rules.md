# Lint rules

`mw lint --json` emits machine-readable issues with stable codes.

## Warnings

- `LOCAL_NOT_READ_ONLY` — legacy/local runtime configuration without `spec.policy.read_only=true`.
- `MISSING_RETRY` — external capability step without `retry.max_attempts >= 2`.
- `CAPABILITY_NOT_DECLARED_IN_REQUIRES` — step uses capability not declared in `spec.requires.capabilities`.
- `WRITE_STEP_NOT_GATED` — write-capable step has no explicit `if` gate.
- `LARGE_PAYLOAD_CONTEXT` — likely large context (`diff`, `issues_json`) passed directly.
- `MISSING_STEP_CONTRACT` — non-trivial capability step missing `step.contract` with typed output schema.
- `STEP_OUTPUT_REFERENCE_WITHOUT_CONTRACT` — a step (or run output mapping) references another step's outputs that have no typed output contract.
- `WORKTREE_WITHOUT_CLEANUP` — workflow uses `git worktree add` without a matching `git worktree remove` cleanup step.
- `CAPABILITY_OUTPUT_CONTRACT_MISMATCH` — step contract output `required` fields do not include capability-required output fields from `protocol/contracts/capabilities.json`.
- `LOOP_CONDITION_USES_STEPS_REF` — `while` condition references `steps.*` directly instead of stable loop-carried state.
- `LOOP_CONDITION_COMPLEX_EXPRESSION` — `while` condition appears overly complex/fragile for current expression evaluation.
- `LOOP_CHILD_USES_STEPS_REF` — child step in a loop references sibling child outputs via `steps.*`; prefer `loop.last.*`.

## Errors

- `WRITE_CAPABILITY_WITHOUT_READ_ONLY` — write-capable binding used while factory is not read-only.
- `MISSING_PROVIDER_BINDING` — required capability from blueprint not bound in factory providers.

## Planned step-contract lint pack (v0.7.5)

Planned additions emphasize step-level contract reliability:

- step output contract missing for high-risk capabilities
- step output field assumptions not backed by contract/schema
- fragile loop references likely to cause contract drift
- PASS/FAIL review contract parsing guardrails
