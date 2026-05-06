# Architecture

`mw` separates portable factory contracts and typed step contracts from provider implementations and runtime adapter concerns.

## Layers

```text
+---------------------------------------------------------+
| Protocol artifacts                                      |
| Blueprint, Factory, Run, schemas, conformance fixtures  |
+---------------------------------------------------------+
| SDKs                                                    |
| Go SDK, future TypeScript/Python/etc. SDKs              |
+---------------------------------------------------------+
| Runtime adapters                                        |
| Temporal by default locally; future host adapters       |
+---------------------------------------------------------+
| Capability/provider layer                               |
| github.pr.*, agent.*, shell.exec, user providers        |
+---------------------------------------------------------+
| Environments and tools                                  |
| gh, claude, pi, CI, Convex, cloud workers, etc.          |
+---------------------------------------------------------+
```

## Authored vs runtime artifacts

```text
Blueprint = portable factory contract
Factory   = operational binding for a runtime/environment
Run       = runtime-generated execution record
```

Blueprints express factory intent in terms of capabilities:

```text
github.pr.review_candidate
agent.review
github.pr.review.create
```

Factories bind those capabilities to concrete providers:

```text
github.pr.review_candidate -> gh-cli
agent.review               -> claude-cli
github.pr.review.create    -> gh-cli
```

Runs record what happened: input, trigger, step status, outputs, artifacts, logs, events, and final run output.

## SDK-primary, CLI as a consumer

SDKs are the primary product per language. Each SDK should be self-contained for its ecosystem. A TypeScript user should not need Go runtime packages.

Near-term proof priority is adapter portability (second runtime/host adapter), then broader SDK expansion.

Current Go layout:

```text
sdk/go/                   Go artifact SDK — load, validate, normalize, inspect
sdk/go/execution/            temporary shared execution/reference helpers
sdk/go/adapters/temporal/   Go Temporal adapter used by mw run
cmd/mw/                   Reference CLI
```

A future TypeScript SDK can provide its own artifact APIs and optional execution/adapters under `sdk/typescript/` without depending on Go.

## Execution lifecycle

1. Load a Blueprint or Factory artifact.
2. Resolve a Factory's referenced Blueprint if needed.
3. Normalize and validate artifacts.
4. Parse/validate invocation input against `Blueprint.spec.input.schema`.
5. Start a runtime adapter. Locally, this is Temporal by default.
6. Create a run directory and runtime `Run` record.
7. Schedule steps using explicit `needs` dependencies.
8. Evaluate simple step `if` predicates.
9. Resolve step capabilities to providers through Factory bindings.
10. Pass provider binding config to the provider context.
11. Invoke providers in runtime activities and capture step outputs/logs/artifacts.
12. Materialize final run output from `Blueprint.spec.output.values`.
13. Validate final output against `Blueprint.spec.output.schema`.
14. Persist final run state and events.

## Provider/capability design

Capabilities describe intent. Providers implement that intent.

Provider extension is a first-class SDK requirement. SDK users should be able to implement and register providers without modifying the SDK or this repository. Built-in providers should remain minimal; most provider growth should happen through command provider artifacts, user-defined SDK providers, and provider packages.

Good capability boundaries make factories easier to read. For example, the PR review dogfood factory uses a domain capability:

```text
github.pr.review_candidate
```

instead of forcing the blueprint to encode all GitHub branching with generic control flow.

Minimal workflow conditionals remain useful for provider-neutral gates:

```json
"if": "${steps.candidate.outputs.found == true && vars.post_review == 'true'}"
```

But complex branch/data shaping should usually be handled by clearer capability contracts or by host systems.

## Contract boundary

Millwright protocol semantics should preserve:

- run input/output schema validation
- step capability resolution through Factory bindings
- step input/output contract expectations and stable error taxonomy
- run artifact/log/trace conventions

Adapters may change execution substrate details (retries, queues, worker lifecycle), but should preserve these observable protocol contracts.

## Runtime boundary

Temporal is the default local runtime. Millwright should not grow a custom distributed workflow platform. Scheduling durability, retries, queues, cancellation, long-running worker orchestration, and hosted observability should be delegated to Temporal or future host adapters.

Millwright-owned semantics include artifact validation, scheduling interpretation, expression behavior, provider binding resolution, policy checks, output materialization, and run artifact conventions.
