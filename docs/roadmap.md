# Roadmap

This roadmap captures the current direction. It is intentionally lightweight and should change as dogfooding reveals better boundaries.

## Guiding direction

`mw` is a language-neutral protocol for autonomous software factories with two first-class delivery modes:

1. **Protocol and artifacts** — portable Blueprint/Factory/Provider semantics independent of any runner.
2. **SDKs and adapters** — embedding and bootstrapping factories into existing tools, applications, and workflow systems.

Temporal is now the default local runtime target for `mw run`; Millwright should not grow its own distributed workflow platform.

## Current milestone — Temporal-default runtime hardening

The current dogfood milestone is making Temporal the default local runtime while keeping Millwright focused on protocol semantics and adapters.

Delivered proof points:

- Provider-based dogfood factories are working.
- `mw run` now uses the Temporal adapter by default.
- For local addresses, `mw run` auto-starts the Temporal dev server and an in-process worker.
- The installer installs the Temporal CLI dependency by default.

Immediate follow-up:

- Restructure Go packages so `sdk/go` is artifact-focused, shared execution semantics live under `sdk/go/execution`, and the Temporal adapter lives under `sdk/go/adapters/temporal`.
- Add Temporal execution conformance coverage.
- Continue hardening failure, logging, cancellation, and payload-size behavior through dogfooding.

## v0.1 — Protocol, Go SDK, and local runner ✅ Done

Focus: make the basic model concrete and dogfoodable.

- JSON schemas for core artifacts:
  - Blueprint, Factory, Run, Provider, shared envelope/types
- Canonical examples in JSON.
- Optional YAML projection support.
- Go SDK package `sdk/go/`.
- Thin Go CLI wrapper `cmd/mw/`.
- Local runner sub-package `sdk/go/execution/`:
  - local run directory layout
  - invocation/run/output records
  - events/logs
  - step scheduling with explicit `needs`
  - minimal step `if`
  - interpolation and fallback expressions
  - output materialization
- Provider interface and registry.
- Built-in `local-shell` provider for `shell.exec`.
- CLI-loadable command providers with JSON stdin/stdout protocol.
- Factory-local provider discovery from `providers/` directory.
- Provider config, timeout, error diagnostics.
- Example command providers: `gh-cli`, `claude-cli`.
- Dogfood PR review factory.

## v0.2 — Provider hardening and CLI-loadable providers ✅ Done

Focus: make providers and local factory runs more reliable and extensible without turning the runner into a platform.

- CLI-loadable command providers from provider definition files.
- Factory-local provider discovery from `providers/` directory.
- JSON stdin/stdout command provider protocol.
- Provider artifact schema validation.
- Provider config: `timeout_seconds`, `cwd`, `env` with factory overlay.
- Command provider timeout, cancellation, error diagnostics.
- SDK provider registration without modifying internals.
- Documented capability naming conventions.
- Documented provider naming conventions.
- Self-contained example bundles (blueprint + factory + providers + skills).

## v0.3 — Local DX and stability ✅ Done

Focus: improve local developer experience, error messages, and reliability for real factory use.

- Step progress output: RUN/OK/FAIL/SKIP labels with duration on stderr, final result on stdout.
- `StepLogger(w io.Writer)` runner function for reusable progress formatting.
- Better error messages: provider resolution with actionable suggestions, input validation with human-readable type mismatch and missing field errors, `--input` examples, unknown schema kind suggestions.
- Embedded schemas: `mw validate` and `mw schema` work from any directory without requiring schema files on disk.
- Default output schema fix: `additionalProperties: true` when no explicit output schema is declared.
- Provider `cwd` and `env` config: factory binding config overlays provider artifact defaults.
- Command provider relative path documentation: `./` prefix convention for scripts next to the provider file.
- CLI usage guide with step progress examples and error reference table.

## v0.3.1 — Local dogfood control-flow and safety ✅ Done

Focus: keep local factories viable without turning the runner into a production orchestrator.

- Basic `for_each` + `do` support in the Go local runner (sequential expansion/execution).
- Step retry metadata support: `retry.max_attempts`, optional `retry.delay_ms`.
- Factory read-only policy support in the local runner (`spec.policy.read_only`) with write-capability heuristics and optional capability overrides (`write_capabilities`, `read_capabilities`).
- `mw doctor <factory-or-dir>` preflight checks for local factory bundles (artifact validation, required env-backed secrets, provider command presence).
- Adapter guidance clarified: protocol/SDK own semantics; host adapters own durable retries, scheduling, queues, and production orchestration.

## v0.4 — Conformance fixtures ✅ Done

Focus: define the cross-SDK behavioral contract before a second SDK exists, so the TypeScript SDK has a target to test against on day one.

Completed so far:

- `protocol/conformance/artifacts/valid/` created with initial fixtures.
- `protocol/conformance/artifacts/invalid/` expanded with retry-delay, missing-uses, plural-inputs, and factory-required-field edge cases.
- `protocol/conformance/expected.json` now includes per-fixture `kind`, validity, optional `error_code`, and optional `error_contains` assertions.
- Validation error taxonomy tightened for retry field constraints (`BLUEPRINT_RETRY_MAX_ATTEMPTS_INVALID`, `BLUEPRINT_RETRY_DELAY_MS_INVALID`) and asserted in conformance.
- `protocol/conformance/README.md` added and updated.
- Execution fixture format established under `protocol/conformance/execution/fixtures/*` with language-neutral `expected.json` assertions (`expect_success`, `expected_step_ids`, `run_error_code`, `step_error_codes`).
- Go SDK conformance test (`sdk/go/conformance_test.go`) added and now asserts expected validation error codes.
- Go runner execution conformance test (`sdk/go/execution/conformance_execution_test.go`) now consumes shared execution fixtures.

v0.4 delivered:

- Expanded valid/invalid artifact fixture coverage, including retry constraints, loop-shape validation, and factory binding/runtime edge cases.
- Conformance expectations now include optional `error_code`, `error_contains`, and `normalized_path` assertions.
- Normalized-output assertions are active for core valid blueprint fixtures.
- Language-neutral execution fixture format is established under `protocol/conformance/execution/fixtures/*`.
- Execution baseline now covers `for_each` sequential and empty behavior, read-only policy violation, missing provider binding, and unsupported provider.

The suite should continue growing as new protocol semantics are added.

## v0.5 — Agent authoring reliability ✅ Done

Focus: make natural-language-to-artifact generation reliably produce runnable, safe factory bundles.

Completed:

- Capability contract hardening for dogfood capabilities in `docs/capability-catalog.md`.
- Machine-readable capability contract starter added: `protocol/contracts/capabilities.json` (including risk metadata).
- Semantic lint command delivered with structured output: `mw lint --json <artifact-or-dir>`.
- Lint coverage expanded for retries, missing provider bindings, read-only safety, requires/capability contract drift, write-step gating, and large payload heuristics.
- Stable lint rule reference added: `docs/lint-rules.md`.
- Golden intent-to-artifact mapping added: `docs/golden-intents.md`.
- Agent-facing packaging scripts added:
  - `scripts/package-agent-assets.sh`
  - `scripts/check-agent-assets-package.sh`
- Quickcheck loop now includes package verification via `scripts/check-agent-workflows.sh`.

Outcome:

- Agents have a deterministic generate→lint→repair loop, explicit capability contracts, and portable packaged assets for offline/embedded use.

## v0.6 — Temporal adapter / default local runtime 🚧 In progress

Focus: run Millwright artifacts on a real workflow engine while retiring the built-in local runner as a product runtime.

Delivered:

- Integrated CLI: `mw temporal ...`.
- `mw run` uses the Temporal adapter by default.
- Local Temporal auto-start: `mw run` can start `temporal server start-dev` and an in-process worker when needed.
- CLI loads/resolves/normalizes artifacts and passes normalized Factory/Blueprint JSON into Temporal workflows.
- Temporal workflow/activity implementation executes Millwright runs and maps step retry metadata to Temporal activity retry policy.
- `.millwright/runs/...` run artifact output is preserved.
- Local dogfood bundles under `/workspace/.millwright/bundles/*` use Temporal runtime settings.
- Installer installs Temporal CLI by default, with `--no-temporal` opt-out.

Remaining:

- Run existing execution conformance fixtures through the Temporal adapter in CI/default workflows (an opt-in Temporal conformance test exists).
- Harden failure, cancellation, logging, and payload-size behavior.

## v0.6.1 — Go SDK/package restructure ✅ Done

Focus: keep each SDK standalone for its ecosystem while clarifying that Go execution helpers are shared semantics, not the product local runtime.

Completed:

- Keep each SDK standalone for its ecosystem; TypeScript users should not need Go runtime packages.
- Move Go shared runtime semantics to `sdk/go/execution/`.
- Move the Go Temporal adapter to `sdk/go/adapters/temporal/`.
- Rename packages/imports accordingly (`execution`, `temporal`).
- Keep old in-process execution entrypoints as temporary reference/conformance support.
- Add opt-in Temporal execution conformance coverage (`MW_TEMPORAL_TEST=1`).

## v0.6.2 — Platform packaging conventions

Focus: make installed Millwright layouts conventional across developer machines.

Potential work:

- Migrate local files to common system paths (program files, shared docs/assets, and runtime-state defaults) so installed `mw` binaries use conventional OS locations instead of repo-local layout.
- Define install-time path conventions for Linux/macOS (and later Windows) with clear separation between:
  - executable location
  - shared protocol/docs/examples assets
  - user-local writable runtime data (runs/logs/cache)

See `docs/temporal-adapter.md` for Temporal runtime details; platform packaging conventions may get a separate design note if they grow.

## v0.6.3 — Execution semantics expansion (protocol-level)

Focus: expand control-flow semantics now that Temporal is default, while keeping protocol behavior runtime-neutral and conformance-defined.

Planned scope:

- Add first-class conditional execution semantics (`if`) with explicit skipped-step status.
- Add bounded loop semantics (`while` + required `max_iterations`) for polling/remediation patterns.
- Extend error taxonomy for condition/loop failures (for example: condition-not-boolean, loop-max-iterations-exceeded).
- Add execution conformance fixtures for all new semantics before broad adapter feature work.
- Implement semantics in `sdk/go/execution` first, then ensure Temporal adapter parity.

Guardrails:

- No Temporal-native concepts in protocol artifacts.
- No unbounded loops.
- Keep behavior focused on software-factory workflows, not general workflow-engine parity.

## v0.7 — First host adapter/bootstrap target

Focus: prove that `mw` artifacts can be hosted by an existing non-Temporal execution system or bootstrapped into host-native files before expanding SDK surface area.

Candidate targets:

- GitHub Actions bootstrap generator (priority)
- Convex workflow adapter
- Docker/Compose local service scaffold

Expected outputs:

- host-specific generated files or adapter code
- documented mapping from mw concepts to host concepts
- clear unsupported-feature behavior
- examples showing the same blueprint/factory intent running outside the local CLI runner

## v0.8 — TypeScript SDK

Focus: validate cross-language SDK direction and improve application integration after second-runtime/adapter proof. Built against `protocol/schemas/` and verified against `protocol/conformance/`.

Potential work:

- TypeScript artifact builders.
- Schema validation helpers.
- Provider interface for JS/TS runtimes.
- Adapter helpers for Convex or Node-based services.
- Examples that compile to canonical JSON artifacts.
- Optional TS execution helpers/adapters only if TypeScript users need runtime support beyond artifact authoring/validation.

## Deferred

These items were part of v0.2 planning but are deferred until dogfooding demands them:

- More provider experiments (`pi-cli`, `gsd`, GitHub API provider independent of `gh`)
- Artifact handling from provider results (large outputs, file artifacts)
- Secret handling responsibilities for local vs hosted usage
- Capability contract artifacts (`kind: Capability`)
- Skill bindings and `kind: Skill` artifacts
- Provider packages and registries

## Later

Possible future directions:

- Capability artifact schemas.
- Skill references, skill bindings, and possible `kind: Skill` artifacts.
- Provider packages and registries.
- More host adapters.
- Package/distribution format for blueprints/factories.
- Richer artifact stores.
- Policy integration.
- Workpool/runtime hints where they help bootstrap targets.

## Guardrails

Avoid adding these to Millwright's custom execution/core code unless dogfooding proves they are protocol semantics rather than runtime-adapter responsibilities:

- distributed queues
- production cron scheduler
- durable retry engine
- multi-tenant worker platform
- hosted observability stack
- full agent methodology or context-engineering framework
- general-purpose workflow-engine feature set
- complex expression/control-flow language
