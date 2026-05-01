# Conformance fixtures

This directory defines language-neutral conformance fixtures for millwright SDKs.

## Layout

- `artifacts/valid/`: artifacts that MUST validate.
- `artifacts/invalid/`: artifacts that MUST fail validation.
- `expected.json`: expected result per fixture.

## How SDKs should use this

For each fixture:

1. Load and normalize artifact.
2. Detect `kind` (if possible).
3. Validate artifact.
4. Compare results to `expected.json`.

## Notes

- These fixtures lock validation behavior first.
- Execution-level conformance can be added later once additional runners exist.
