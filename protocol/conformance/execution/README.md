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

Current fixtures:

- `for-each-sequential`: verifies deterministic expanded step ids for `for_each`.
- `read-only-violation`: verifies `READ_ONLY_POLICY_VIOLATION` step error and `STEP_FAILED` run error.
