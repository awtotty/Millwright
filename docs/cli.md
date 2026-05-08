# CLI

The `mw` CLI is a thin wrapper around the Go SDK. It validates artifacts, runs factories locally, and inspects protocol objects.

Build:

```bash
go build -o ./bin/mw ./cmd/mw
```

## `validate`

Validate an artifact against the appropriate schema. Schemas are embedded in the binary — works from any directory.

```bash
mw validate <artifact>
mw validate --json <artifact>
```

Example:

```bash
mw validate blueprint.mw.json
```

Successful output:

```text
valid Blueprint: blueprint.mw.json
```

Failed output with `--json` includes structured error codes, paths, and suggestions.

## `normalize`

Render canonical JSON from JSON or YAML artifacts.

```bash
mw normalize <artifact>
```

Check whether an artifact is already canonical:

```bash
mw normalize --check <artifact>
mw normalize --check --json <artifact>
```

Rewrite a JSON artifact in place:

```bash
mw normalize --write <artifact.json>
```

`--write` only supports `.json` files.

## `inspect`

Summarize an artifact's kind, name, version, and structure.

```bash
mw inspect <artifact>
mw inspect --json <artifact>
```

## `schema`

Print a JSON Schema. Schemas are embedded in the binary — works from any directory.

```bash
mw schema Blueprint
mw schema Factory
mw schema Provider
mw schema Run
mw schema shared
```

## Contract-first workflow

Recommended loop for reliable factory authoring:

```bash
mw validate <blueprint-or-factory>
mw lint --json <bundle-or-artifact>
mw doctor <factory-or-dir>
mw run --verbose <bundle-or-artifact>
```

This sequence catches schema errors, capability/binding drift, env/provider preflight issues, and runtime contract failures early.

## `run`

Create and execute a run from a blueprint file, factory file, or example bundle directory. `mw run` uses the Temporal adapter by default. For local addresses, Millwright auto-starts `temporal server start-dev` and an in-process worker when needed.

```bash
mw run [--input '<json>'] [--provider <file>] [--providers-dir <dir>] [--verbose] <blueprint-or-factory-or-dir>
```

### Input

`--input` provides run input as a JSON object:

```bash
mw run --input '{"name":"millwright"}' hello-input.mw.json
```

### Providers

`--provider` registers a command provider from a file:

```bash
mw run --provider ./providers/custom.provider.mw.json factory.mw.json
```

`--providers-dir` registers all provider files in a directory:

```bash
mw run --providers-dir ./providers factory.mw.json
```

Factory-local providers are discovered automatically from a `providers/` directory next to the artifact being run. Explicit flags override auto-discovered providers.

Factories can set Temporal runtime connection defaults in `spec.runtime`. A separate worker process is optional for local development.


```json
{
  "runtime": {
    "target": "temporal",
    "address": "localhost:7233",
    "namespace": "default",
    "task_queue": "millwright-local"
  }
}
```

If `<blueprint-or-factory-or-dir>` is a directory, `mw run` resolves `factory.mw.json` first, then `blueprint.mw.json`.

### Step progress

Step progress is printed to stderr during execution.
Use `--verbose` for provider-resolution and attempt-level trace lines in real time.
With `--verbose`, step directories also include per-attempt diagnostics under `attempts/<nn>/`.


```text
  RUN   candidate github.pr.review_candidate
  OK    candidate github.pr.review_candidate (1.69s)
  RUN   draft_review agent.review
  OK    draft_review agent.review (45.641s)
  SKIP  post_review github.pr.review.create
```

Steps that fail show the error:

```text
  FAIL  fetch github.pr.list (2.1s): command provider gh-cli for capability github.pr.list timed out after 10s
```

### Run result

The final result is printed to stdout:

```text
run succeeded: .millwright/runs/run_20260430_210842_hello-output
  output:
  {
    "message": "hello"
  }
```

Failed runs show the phase and run directory:

```text
run failed: .millwright/runs/run_20260430_210842_hello-output
```

With `NoExecute` (SDK only), the run is created but not executed — useful for dry-run inspection.

### Run files

Each run creates a directory:

```text
.millwright/runs/<run-id>/
  run.json          run record (spec + status)
  invocation.json   invocation metadata
  output.json       materialized output
  events.jsonl      append-only event log
  run.manifest.json run/step log + artifact index
  steps/<step-id>/
    input.resolved.json   resolved step input passed to provider
    output.json           step outputs
    logs.txt              provider logs (human-facing)
    provider_logs.txt     raw provider logs capture
    provider_stdout.txt   raw provider stdout (when available)
    provider_stderr.txt   raw provider stderr (when available)
    output.body.txt       full step body output (when available)
    output.summary.txt    summary output (when available)
    trace.log             structured step lifecycle trace (attempts, provider resolution, completion)
    attempts/<nn>/        verbose per-attempt diagnostics
      attempt_meta.json
      provider_outputs.json
      provider_artifacts.json
      provider_logs.txt
  artifacts/              run artifacts
```

### Error messages

Common errors and their meaning:

| Error | Meaning |
|---|---|
| `missing provider binding for capability X` | Add a provider binding in your factory for this capability |
| `unsupported capability X` | No provider is registered for this capability — register one or add provider files to `providers/` |
| `input validation failed: required field(s) missing: 'name'` | `--input` is missing a required field |
| `input validation failed: type mismatch at /count: expected integer, but got string` | A field in `--input` has the wrong type |
| `--input must be a JSON object` | `--input` must be a JSON object like `'{"name":"value"}'` |
| `command provider X for capability Y failed before emitting JSON` | The provider script crashed or didn't produce JSON on stdout |

### SDK integration

Use the Temporal adapter package for programmatic local runs. The older in-process runner APIs are retained only as shared/reference execution helpers and conformance support.

See [sdk-go.md](sdk-go.md) for the full Go SDK surface.

## `doctor`

Run local preflight checks for a factory file or bundle directory.

```bash
mw doctor <factory-or-dir>
```

Checks include artifact validation, env-backed secret presence, and command-provider executable presence.

## `lint`

Run semantic lint checks for a blueprint, factory, or bundle directory.

```bash
mw lint <artifact-or-dir>
mw lint --json <artifact-or-dir>
```

`--json` emits structured lint issues with stable codes (`code`, `message`, `suggestion`) for agent repair loops.

Current lint checks focus on agent-authoring reliability and local safety heuristics, such as:

- external capability steps without retry
- capability usage not declared in `spec.requires.capabilities`
- write-capable steps without explicit `if` gates
- potential large payload context usage (`diff`, `issues_json`)
- local factories without `policy.read_only=true`
- write-capable bindings while not read-only

See `docs/lint-rules.md` for stable lint issue codes.

Common contract-drift runtime signals include:

- provider failed before emitting JSON
- missing required fields in step outputs
- PASS/FAIL review contract drift in loop workflows
- empty/invalid PR URL or downstream missing-field failures

## `test-bundle`

Run bundle reliability checks and validate scenario fixtures.

```bash
mw test-bundle <bundle-dir>
mw test-bundle --json <bundle-dir>
```

Current behavior:

- runs bundle-level `doctor` and `lint`
- loads scenario fixtures from `<bundle-dir>/tests/*.json`
- validates fixture shape (`name`, optional `input`, optional `expect_success`, optional `expected_run_error_code`, optional `expected_step_error_codes`, optional `expected_step_phases`, optional `step_outputs`)
- executes each scenario with deterministic mocked providers derived from factory bindings
- fails if any scenario fixture is invalid or scenario expectation fails

Scenario fixture sketch:

```json
{
  "name": "dry-run success",
  "input": { "dry_run": true },
  "expect_success": true,
  "expected_run_error_code": "",
  "expected_step_error_codes": {},
  "expected_step_phases": { "pick_ticket": "succeeded" },
  "step_outputs": {
    "pick_ticket": {
      "ticket_id": "abc",
      "ticket_identifier": "ENG-1",
      "ticket_title": "Example",
      "repo_path": "/workspace/repo",
      "branch_name": "eng-1-example",
      "plan_doc": "repo_path: /workspace/repo"
    }
  }
}
```

## Current run support

Supported:

- `shell.exec` through `local-shell`
- factory-local command provider discovery from `providers/`
- CLI-loadable command providers through `--provider` and `--providers-dir`
- factory provider binding enforcement and config
- command provider `cwd`, `env`, `timeout_seconds` from provider artifact or factory config
- expression interpolation for known roots (`input`, `steps`, `vars`)
- fallback expressions (`??`)
- step-level `if` conditionals
- sequential topological step execution with `needs`
- basic `for_each` + `do` sequential expansion
- basic step retry (`retry.max_attempts`, `retry.delay_ms`)
- basic read-only policy gate (`Factory.spec.policy.read_only`)
- run output materialization
- step progress to stderr, run result to stdout
- embedded schemas for offline validation

Not supported:

- production scheduling
- durable retries/resume
- parallel step execution
- long-running provider daemons or plugin registries