# Execution conformance

Language-neutral execution fixtures live under `execution/fixtures/*`.

Each fixture directory contains:

- `blueprint.mw.json` (required)
- `factory.mw.json` (optional; used when policy/bindings matter)
- `input.json` (optional)
- `expected.json` (required)

`expected.json` fields:

- `expect_success` (bool)
- `expected_step_ids` (optional array of step ids that must exist in run record)
- `run_error_code` (optional)
- `step_error_codes` (optional map of `step_id -> code`)
- `step_phases` (optional map of `step_id -> phase`)

Current fixtures:

- `for-each-sequential`: verifies deterministic expanded step ids for `for_each`.
- `for-each-empty`: verifies empty `for_each` inputs complete successfully without child step entries.
- `if-false-skips`: verifies conditional skip behavior (`skipped` phase).
- `while-zero-iterations`: verifies bounded `while` exits cleanly when condition is initially false.
- `while-pass-fail-termination`: verifies loop-state-driven termination using `loop.last.<step>.outputs`.
- `while-review-address-loop`: verifies robust review/address loop pattern using `loop.last` across iterations and skip-on-first-iteration addressing.
- `while-max-exceeded`: verifies loop bound failure (`LOOP_MAX_ITERATIONS_EXCEEDED`) and run `STEP_FAILED`.
- `read-only-violation`: verifies `READ_ONLY_POLICY_VIOLATION` step error and `STEP_FAILED` run error.
- `missing-provider-binding`: verifies `MISSING_PROVIDER_BINDING` step error and `STEP_FAILED` run error.
- `unsupported-provider`: verifies `UNSUPPORTED_PROVIDER` step error and `STEP_FAILED` run error.
