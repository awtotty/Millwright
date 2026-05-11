# Implementation Plan

## Feature F1: Add greeting helper
- implementation_instructions: Add a helper function that returns a greeting string and wire it into existing output flow.
- acceptance_checks:
  - `go test ./...` passes
  - helper is used by at least one callsite

## Feature F2: Add basic input validation
- implementation_instructions: Validate empty input and return a clear error message.
- acceptance_checks:
  - empty input path returns expected error
  - existing valid input behavior unchanged
