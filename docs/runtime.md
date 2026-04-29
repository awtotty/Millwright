# Runtime

The runtime executes blueprint runs using provider bindings from a factory.

## Runtime responsibilities

- parse blueprint and factory config
- validate schemas
- resolve capability requirements to providers
- check permissions and required secrets
- normalize requests into invocations
- validate invocation input payloads
- create run state
- schedule steps
- invoke providers
- capture logs/events
- store artifacts
- materialize run output payloads
- handle retries/timeouts/failures
- produce final summary

## Local MVP runtime

Start with:

- single-process CLI runtime
- filesystem state under `.orc/runs/<run-id>/`
- CLI-created invocations with input payloads
- sequential execution plus explicit `needs`
- shell provider
- mock/no-op agent provider, then one real agent provider
- JSONL event log
- artifact directory

Example run layout:

```text
.orc/runs/2026-04-28T19-30-00Z_issue-to-pr/
  invocation.json
  run.json
  output.json
  events.jsonl
  steps/
    fetch_issue/
      output.json
      logs.txt
    implement_fix/
      output.json
      trace.jsonl
    test/
      output.json
      logs.txt
  artifacts/
    patch.diff
    report.md
```

## Event model sketch

```json
{"type":"invocation.created","invocation_id":"...","trigger":{"type":"manual","source":"cli"},"time":"..."}
{"type":"run.started","run_id":"...","time":"..."}
{"type":"step.started","step_id":"fetch_issue","time":"..."}
{"type":"step.completed","step_id":"fetch_issue","outputs":{},"time":"..."}
{"type":"artifact.created","artifact_id":"patch","path":"artifacts/patch.diff"}
{"type":"run.completed","status":"success","time":"..."}
```

## Open questions

- Should execution semantics mirror existing engines like GitHub Actions/DAGster/Temporal, or stay minimal?
- How important is durable/resumable execution in v0.1?
- How should long-running agent steps stream progress?
- How should provider failures be normalized?
