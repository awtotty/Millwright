# Roadmap

This roadmap captures the current direction. It is intentionally lightweight and should change as dogfooding reveals better boundaries.

## Guiding direction

`mw` is a language-neutral protocol for autonomous software factories with two product-value pillars and two delivery modes.

Value pillars:

1. portable factory contracts across runtime adapters/hosts
2. strongly typed step contracts for reliability and agent consistency

Delivery modes:

1. **Protocol and artifacts** — portable Blueprint/Factory/Provider semantics independent of any runner.
2. **SDKs and adapters** — embedding and bootstrapping factories into existing tools, applications, and workflow systems.

Temporal is now the default local runtime target for `mw run`; Millwright should not grow its own distributed workflow platform.

## Current milestone — Authoring reliability hardening (typed step contracts first)

Temporal-default local runtime groundwork is complete enough for daily dogfooding. The immediate milestone is to harden reliability before broad portability expansion:

1. land runtime-enforced typed step contracts and stable contract errors (v0.7)
2. add deterministic scenario testing (`mw test-bundle`) and loop-safety lint (v0.7)
3. add cleanup/finalization robustness patterns for real bundles (v0.7)
4. then prove runtime/host portability with a second adapter target (v0.8)

Active follow-up:

- Continue Temporal hardening (failure surfacing, cancellation, logging, payload-size behavior).
- Land authoring reliability hardening (`mw test-bundle`, loop safety lint, typed step contracts).
- Start non-Temporal adapter proof after reliability hardening, with explicit unsupported-feature mapping.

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

- Agents have a deterministic generate→lint→repair loop, explicit capability + typed step contracts, and portable packaged assets for offline/embedded use.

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

## v0.6.3 — Execution semantics expansion (protocol-level) ✅ Done

Focus: expand control-flow semantics now that Temporal is default, while keeping protocol behavior runtime-neutral and conformance-defined.

Delivered:

- Add first-class conditional execution semantics (`if`) with explicit skipped-step status.
- Add bounded loop semantics (`while` + required `max_iterations`) for polling/remediation patterns.
- Extend error taxonomy for condition/loop failures (for example: condition-not-boolean, loop-max-iterations-exceeded).
- Add execution conformance fixtures for all new semantics before broad adapter feature work.
- Implement semantics in `sdk/go/execution` and ensure Temporal adapter parity.
- Add loop-state coverage for pass/fail termination patterns (`while-pass-fail-termination`, `while-review-address-loop`).

Guardrails:

- No Temporal-native concepts in protocol artifacts.
- No unbounded loops.
- Keep behavior focused on software-factory workflows, not general workflow-engine parity.

## v0.7 — Authoring reliability hardening ✅ Done

Focus: close the gap between schema-valid factories and operationally robust factories, especially for agent-authored bundles.

Delivered so far:

- Typed step contract schema support added to blueprint step shape (`step.contract`).
- Runtime enforcement for step contracts in execution:
  - `STEP_INPUT_CONTRACT_VIOLATION`
  - `STEP_OUTPUT_CONTRACT_VIOLATION`
- Lint coverage added for contract hygiene:
  - `MISSING_STEP_CONTRACT`
  - `STEP_OUTPUT_REFERENCE_WITHOUT_CONTRACT`
- `mw test-bundle` command added with deterministic scenario harness:
  - bundle-level `doctor` + `lint`
  - scenario fixture loading from `tests/*.json`
  - mocked-provider deterministic execution with `expect_success`
  - scenario assertions for `expected_run_error_code`, `expected_step_error_codes`, and `expected_step_phases`
- Dogfood bundles updated with scenario coverage:
  - `/workspace/.millwright/bundles/linear-planned-to-pr/tests/*`
  - `/workspace/.millwright/bundles/local-feature-fix-loop/tests/*`
- Cleanup/finalization lint guard added:
  - `WORKTREE_WITHOUT_CLEANUP`

Follow-on scope (post-v0.7):

- Capability contract tightening:
  - extend `protocol/contracts/capabilities.json` with output-shape expectations for key capabilities
  - lint checks for step/contract mismatch assumptions
- Loop safety lint pack:
  - expand fragile while/do pattern checks as additional dogfood failures appear
  - continue hardening guidance for robust `loop.last` usage
- Bundle scenario tests:
  - extend fixture assertions for branch-path outcomes beyond phase/error checks
  - add broader scenario coverage as new bundles are introduced
- Cleanup/finalization robustness:
  - apply canonical cleanup pattern across additional bundles
  - evolve from pattern+lints to first-class finalization semantics when ready
- Canonical robust pattern library:
  - review/address loop
  - PR draft parse/normalize flow
  - ticket claim/idempotent handoff flow

Acceptance criteria:

- Dogfood bundles can be validated, linted, and scenario-tested with deterministic pass/fail results.
- Common failure modes (format drift, PASS/FAIL contract drift, loop reference misuse) are caught before full live runs.
- Strict-lint + scenario-test workflow is documented for agent repair loops.

## v0.8 — First host adapter/bootstrap target

Focus: prove that `mw` artifacts can be hosted by an existing non-Temporal execution system or bootstrapped into host-native files after v0.7 reliability hardening.

Candidate targets:

- GitHub Actions bootstrap generator (priority)
- Convex workflow adapter
- Docker/Compose local service scaffold

Expected outputs:

- host-specific generated files or adapter code
- documented mapping from mw concepts to host concepts
- clear unsupported-feature behavior
- examples showing the same blueprint/factory intent running outside the local CLI runner

## v0.9 — TypeScript SDK

Focus: validate cross-language SDK direction and improve application integration after second-runtime/adapter proof and typed-step-contract hardening. Built against `protocol/schemas/` and verified against `protocol/conformance/`.

Potential work:

- TypeScript artifact builders.
- Schema validation helpers.
- Provider interface for JS/TS runtimes.
- Adapter helpers for Convex or Node-based services.
- Examples that compile to canonical JSON artifacts.
- Optional TS execution helpers/adapters only if TypeScript users need runtime support beyond artifact authoring/validation.

## v1.0 — Always-on cloud workpools and live factory operations

Focus: make factories continuously runnable in cloud-hosted workpools with a bird’s-eye operational view, while keeping Millwright protocol-core separate from orchestration-platform concerns.

Desired end state:

- multiple live factories running concurrently
- continuous work via scheduled/event/webhook triggers
- per-factory queue/worker isolation and concurrency controls
- operator view across active factories, run health, backlog, failures, and throughput
- safe replay/retry/cancel workflows for failed or stuck work

Planned scope:

- Workpool bootstrap layer on top of Temporal adapter:
  - factory registry and queue assignment
  - long-running worker services (not CLI-lifecycle bound)
  - per-factory concurrency/backpressure controls
- Triggering layer:
  - cron, webhook, and event ingestion to run starts
  - idempotent run-start behavior and replay support
- Cloud operations layer:
  - metrics, alerts, and run/queue health dashboards
  - dead-letter and recovery workflows
  - deployment-time config + secrets wiring for live factories

Guardrails:

- keep Blueprint/Factory protocol semantics in Millwright core
- keep 24/7 orchestration mechanics in adapters/bootstrap/ops layers
- avoid turning Millwright core into a hosted workflow platform

## Deferred

These items were part of v0.2 planning but are deferred until dogfooding demands them:

- More provider experiments (`pi-cli`, `gsd`, GitHub API provider independent of `gh`)
- Artifact handling from provider results (large outputs, file artifacts)
- Secret handling responsibilities for local vs hosted usage
- Capability contract artifacts (`kind: Capability`)
- Skill bindings and `kind: Skill` artifacts
- Provider packages and registries
- Platform packaging conventions (previously v0.6.2):
  - conventional install-time paths for binaries/shared assets/user runtime data
  - Linux/macOS (and later Windows) path guidance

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
