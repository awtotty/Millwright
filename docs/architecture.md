# Architecture

`mw` separates portable factory intent from provider implementations and host runtime concerns.

## Layers

```text
+---------------------------------------------------------+
| Protocol artifacts                                      |
| Blueprint, Factory, Run, schemas, examples              |
+---------------------------------------------------------+
| SDKs and CLI                                            |
| Go SDK, thin CLI, future TS/Python/etc. SDKs            |
+---------------------------------------------------------+
| Local runner / host adapters                            |
| Standalone local execution, bootstrap targets, embedders |
+---------------------------------------------------------+
| Capability/provider layer                               |
| github.pr.*, agent.*, shell.exec, future providers      |
+---------------------------------------------------------+
| Environments and tools                                  |
| gh, claude, pi, GSD, CI, Convex, cloud workers, etc.     |
+---------------------------------------------------------+
```

## Authored vs runtime artifacts

```text
Blueprint = portable factory contract
Factory   = operational binding for a runtime/environment
Run       = runtime-generated execution record
```

Blueprints should express factory intent in terms of capabilities:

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

Teams can also bind the same capabilities to their own providers:

```text
github.pr.review_candidate -> acme-github-app
agent.review               -> acme-review-agent
github.pr.review.create    -> acme-github-app
```

Runs record what happened: input, trigger, step status, outputs, artifacts, logs, events, and final run output.

## SDK/CLI split

The Go implementation is structured as:

```text
millwright/        Go SDK package
cmd/mw/    thin CLI wrapper
```

The CLI is the standalone local interface. The SDK is the embedding surface for Go programs, tests, providers, and future adapter/bootstrap tooling.

## Execution lifecycle

1. Load a Blueprint or Factory artifact.
2. Resolve a Factory's referenced Blueprint if needed.
3. Normalize and validate artifacts.
4. Parse/validate invocation input against `Blueprint.spec.input.schema`.
5. Create a run directory and runtime `Run` record.
6. Schedule steps using explicit `needs` dependencies.
7. Evaluate simple step `if` predicates.
8. Resolve step capabilities to providers through Factory bindings.
9. Pass the matched provider binding config to the provider context.
10. Invoke providers and capture step outputs/logs/artifacts.
11. Materialize final run output from `Blueprint.spec.output.values`.
12. Validate final output against `Blueprint.spec.output.schema`.
13. Persist final run state and events.

## Provider/capability design

Capabilities describe intent. Providers implement that intent.

Provider extension is a first-class SDK requirement. SDK users should be able to implement and register providers without modifying the SDK or this repository. Built-in providers should remain minimal; most provider growth should happen through command provider artifacts, user-defined SDK providers, and provider packages.

Good capability boundaries make factories easier to read. For example, the PR review dogfood factory uses a domain capability:

```text
github.pr.review_candidate
```

instead of forcing the blueprint to encode all GitHub branching with generic control flow. The capability returns a stable shape whether a candidate exists or not.

Minimal workflow conditionals remain useful for provider-neutral gates:

```json
"if": "${steps.candidate.outputs.found == true && vars.post_review == 'true'}"
```

But complex branch/data shaping should usually be handled by clearer capability contracts or by host systems.

## Local runner boundary

The local runner is a real standalone runtime for trusted local machines. It should remain useful for local factories and dogfooding.

It should not become a distributed production workflow platform. Production scheduling, durable retries, queues, multi-tenant isolation, and hosted observability should be delegated to host systems and adapters where possible.

## Package sketch

Future package boundaries could look like:

```text
millwright/                    schema, types, spec docs
millwright-sdk-go/             Go SDK
mw-cli/                        CLI frontend
mw-bootstrap/                  target generators
mw-provider-shell/             shell.exec provider
mw-provider-github/            GitHub capabilities
mw-provider-agent-*            agent harness providers
millwright-sdk-typescript/     TypeScript SDK/builders
```

For now this repository keeps the prototype together while the protocol and SDK surfaces stabilize.
