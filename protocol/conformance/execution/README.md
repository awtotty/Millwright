# Execution conformance (initial)

These fixtures capture baseline local-runner behavior for semantics recently added in v0.3.1.

Current scope (Go local runner reference):

- `for_each` expands sequentially and executes child steps in deterministic order.
- `policy.read_only` blocks write-capable capabilities with `READ_ONLY_POLICY_VIOLATION`.

As additional runners are implemented, these fixtures should be consumed across runtimes.
