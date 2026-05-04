# Runs

A run is one concrete execution instance of a factory/blueprint.

Runs answer: **what happened this time?**

Unlike authored `Blueprint` and `Factory` artifacts, `Run` artifacts are runtime-generated. They may include both desired/contextual execution data under `spec` and observed execution state under `status`.

## Core model

```text
invocation + input payload -> factory run -> output payload + artifacts
```

A run records:

- factory and blueprint references
- invocation and trigger
- input payload
- current/final phase
- step state
- output payload
- artifacts
- errors
- timing
- links to logs/events/traces

## Run object shape

Conceptual shape:

```json
{
  "$schema": "https://millwright.run/schemas/v0.1/run.schema.json",
  "millwright": "0.1",
  "kind": "Run",
  "metadata": {
    "name": "run_20260428_193000_issue_to_pr"
  },
  "spec": {
    "factory": {
      "name": "issue-fixer-local"
    },
    "blueprint": {
      "ref": "./issue-to-pr.mw.json",
      "name": "issue-to-pr",
      "version": "0.1.0"
    },
    "invocation": {
      "id": "inv_123",
      "trigger": {
        "type": "manual",
        "source": "cli"
      },
      "input": {
        "issue_url": "https://github.com/acme/web/issues/42"
      }
    }
  },
  "status": {
    "phase": "succeeded",
    "started_at": "2026-04-28T19:30:00Z",
    "completed_at": "2026-04-28T19:42:00Z",
    "steps": {},
    "output": {},
    "artifacts": {},
    "error": null
  }
}
```

## Authored vs runtime-generated objects

Authored objects:

```text
Blueprint: spec only
Factory:   spec only
```

Runtime-generated objects:

```text
Run:       spec + status
```

`status` should not be used in authored blueprints/factories in v0.1.

## Run phases

Initial phases:

```text
pending
running
waiting
succeeded
failed
cancelled
```

Meanings:

- `pending`: run exists but execution has not started
- `running`: one or more steps are executing
- `waiting`: run is waiting on external input, e.g. human approval
- `succeeded`: run completed successfully
- `failed`: run completed unsuccessfully
- `cancelled`: run was cancelled before completion

## Step status

Run status should include per-step state.

```json
{
  "status": {
    "steps": {
      "test": {
        "phase": "succeeded",
        "started_at": "2026-04-28T19:38:00Z",
        "completed_at": "2026-04-28T19:39:00Z",
        "provider": "local-shell",
        "outputs": {},
        "artifacts": {},
        "error": null
      }
    }
  }
}
```

Step phases should generally mirror run phases:

```text
pending
running
waiting
succeeded
failed
skipped
cancelled
```

## Output

`status.output` stores the materialized run output payload defined by `Blueprint.spec.output.values`.

If the blueprint omits `spec.output`, this should be `{}`.

```json
{
  "status": {
    "output": {
      "pull_request_url": "https://github.com/acme/web/pull/123"
    }
  }
}
```

## Artifacts

`status.artifacts` stores durable artifacts produced by the run.

```json
{
  "status": {
    "artifacts": {
      "patch": {
        "type": "git.patch",
        "path": "artifacts/patch.diff"
      },
      "test_results": {
        "type": "junit",
        "path": "artifacts/junit.xml"
      }
    }
  }
}
```

Artifacts can reference local paths, object storage, URLs, or provider-specific handles in future runtimes.

## Errors

Run-level error:

```json
{
  "status": {
    "phase": "failed",
    "error": {
      "code": "STEP_FAILED",
      "message": "Step 'test' failed.",
      "step_id": "test",
      "retryable": false
    }
  }
}
```

Step-level error:

```json
{
  "phase": "failed",
  "error": {
    "code": "SHELL_COMMAND_FAILED",
    "message": "Command exited with code 1.",
    "details": {
      "exit_code": 1
    },
    "retryable": false
  }
}
```

Errors should be stable and machine-actionable so agents can repair or explain failures.

## Run storage layout

Local runtime recommendation:

```text
.millwright/runs/<run-id>/
  invocation.json
  run.json
  output.json
  events.jsonl
  steps/
    <step-id>/
      output.json
      logs.txt
      trace.jsonl
  artifacts/
    ...
```

## Run record vs event log

The run record is current/final state.

```text
run.json
```

The event log is append-only history.

```text
events.jsonl
```

Both are useful:

- agents inspect `run.json` for current state and final result
- agents inspect `events.jsonl` for timeline/debugging
- humans inspect logs/artifacts for audit and review

## Open questions

- Should `Run` become a formal schema in v0.1 or later?
- Should invocation be stored as an embedded object, a separate `Invocation` object, or both?
- How much provider trace data belongs in `run.json` versus step trace files?
- Should `waiting` cover all external waits or have typed subphases?
