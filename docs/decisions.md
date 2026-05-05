# Design decisions

This document records accepted design decisions for `mw`. Decisions are lightweight and may be revisited, but this file should represent the current working direction.

## D001 — Separate blueprint, factory, and run concepts

Status: Accepted

`mw` has three primary user-facing concepts:

```text
Blueprint   = portable workflow specification
Factory     = configured/deployable component that executes a blueprint
Run         = one concrete execution instance of a factory/blueprint
```

The protocol should keep these concepts distinct.

### Rationale

- Keeps reusable workflow logic separate from environment-specific bindings.
- Allows one blueprint to power many factories.
- Allows execution state, logs, and artifacts to be modeled independently.
- Makes `mw` feel like a protocol layer rather than a single workflow runner.

### Expected files

```text
mw.blueprint.json   canonical reusable workflow definition
mw.factory.json     canonical environment/deployment binding
mw.blueprint.yaml   optional human-friendly blueprint projection
mw.factory.yaml     optional human-friendly factory projection
.millwright/runs/...        execution state, logs, artifacts
```

## D002 — `mw run` supports both blueprints and factories

Status: Accepted

`mw run` should accept either a blueprint file or a factory file.

```bash
mw run ./mw.blueprint.json --input issue_url=...
mw run ./mw.factory.json --input issue_url=...
```

Running a blueprint directly creates an implicit ephemeral local factory using default or auto-detected provider bindings.

Running a factory uses the explicit provider bindings, secrets, runtime target, triggers, policy, and operational configuration defined by that factory.

### Rationale

- Low-friction local demos and experimentation.
- Clean production path through explicit factory files.
- Users can start with only a blueprint, then graduate to a factory as operational needs grow.

## D003 — Blueprints and factories are separate `kind`s in a shared format

Status: Accepted

Blueprints and factories use the same top-level protocol envelope:

```yaml
millwright: 0.1
kind: Blueprint
```

```yaml
millwright: 0.1
kind: Factory
```

Future protocol objects may use the same pattern, for example:

```yaml
kind: Provider
kind: Capability
kind: Policy
kind: RunTemplate
```

### Rationale

- One recognizable file format.
- Clear validation and dispatch based on `kind`.
- Extensible protocol without inventing unrelated formats.

## D004 — Data-model-first protocol with canonical JSON representation

Status: Accepted

For v0.1, `mw` defines a JSON-compatible canonical protocol model. JSON is the canonical interchange and agent-authored representation. YAML may be supported as a human-friendly authoring projection that normalizes into the same canonical model.

```text
YAML / SDK / generator / agent
        ↓
canonical JSON-compatible model
        ↓
schema validation
        ↓
runtime
```

A future TypeScript/Python/etc. SDK may generate or compile to canonical blueprint/factory data, but the runtime should consume the canonical data representation rather than import arbitrary code as the protocol primitive.

### Rationale

- `mw` is intended for autonomous agent software factories, where artifacts will often be written by agents.
- JSON-compatible data is easier to generate, validate, repair, diff, normalize, sign, and exchange between systems.
- Reinforces `mw` as a protocol rather than a configuration-language preference.
- Enables validation, portability, inspection, signing, and policy checks.
- Avoids coupling the protocol to one implementation language.
- Keeps early runtime simpler.

## D005 — Agent usability is a first-class design target

Status: Accepted

`mw` should be designed so agents can read, understand, author, validate, repair, and execute protocol artifacts effectively.

This applies not only to blueprint/factory artifacts, but also to repository structure, docs, schemas, examples, CLI output, runtime errors, and implementation naming.

### Practices

- Include `AGENTS.md` files to provide local guidance for coding agents.
- Prefer flatter repository structures until deeper structure is necessary.
- Use clear, descriptive names rather than clever abbreviations.
- Keep schemas machine-readable and validation errors actionable.
- Provide canonical examples that agents can copy and adapt.
- Make CLI output available in machine-readable formats such as JSON.
- Maintain durable design decisions in this file.

### Rationale

- `millwright` is a protocol for autonomous agent software factories; agents are expected to be major users and authors of protocol artifacts.
- Agent effectiveness improves when context is explicit and local.
- Clear structure and naming reduce hidden assumptions and repair loops.

## D006 — Protocol artifacts use a shared envelope

Status: Accepted

`mw` protocol artifacts use a shared top-level envelope with a small set of fields:

```json
{
  "$schema": "https://millwright.run/schemas/v0.1/blueprint.schema.json",
  "millwright": "0.1",
  "kind": "Blueprint",
  "metadata": {
    "name": "issue-to-pr",
    "version": "0.1.0",
    "description": "Turn a GitHub issue into a pull request.",
    "labels": {},
    "annotations": {}
  },
  "spec": {}
}
```

### Top-level fields

- `$schema`: optional but recommended schema URI for editors, agents, and validators
- `mw`: required protocol version
- `kind`: required object kind, e.g. `Blueprint`, `Factory`, `Provider`, `Capability`, `Policy`, `Run`
- `metadata`: required object identity and descriptive metadata
- `spec`: required kind-specific desired configuration

### Rationale

- Keeps protocol artifacts predictable and easy to inspect.
- Gives agents a consistent object shape across all artifact kinds.
- Separates envelope/identity fields from kind-specific configuration.
- Enables straightforward schema dispatch by `kind` and `mw` version.
- Preserves room for future object kinds without changing the basic format.

### Non-decisions

- Runtime-generated status should not be part of authored `Blueprint` or `Factory` artifacts in v0.1.
- Signatures/provenance may be modeled later, likely as sidecars or metadata annotations rather than required top-level fields.

## D007 — Blueprint-specific fields live under `spec`

Status: Accepted

A `Blueprint` artifact uses the shared protocol envelope. Blueprint-specific configuration lives under `spec`.

Initial `Blueprint.spec` fields:

```json
{
  "input": {},
  "requires": {
    "capabilities": []
  },
  "permissions": {},
  "workflow": [],
  "output": {},
  "artifacts": {},
  "success": {}
}
```

### Required fields

- `workflow`

### Optional fields

- `input`
- `requires`
- `permissions`
- `output`
- `artifacts`
- `success`

### Rationale

- Keeps the shared protocol envelope consistent.
- Makes blueprint contents predictable for agents and validators.
- Separates workflow intent from factory/runtime/provider bindings.
- Treats run input as a normalized invocation payload, regardless of whether the invocation came from CLI, schedule, webhook, queue, or another factory.
- Treats run output as a structured payload that can be transformed into another factory's input.
- Separates durable artifacts from the run output object.
- Leaves room for future fields without changing the top-level protocol shape.

## D008 — Runs start from invocations, not a built-in messaging system

Status: Accepted

Every factory run starts from an invocation. An invocation supplies an input payload and records why/how the run started.

Invocations may be created manually, by schedules, by webhooks, by queues, or by other factories. These sources normalize to the same runtime shape:

```json
{
  "trigger": {
    "type": "manual",
    "source": "cli"
  },
  "input": {}
}
```

A blueprint declares the schema for the run input payload under `spec.input.schema`. Queueing, routing, and prioritization are factory/runtime concerns and should not be required protocol machinery in v0.1.

### Rationale

- Unifies self-fetching factories and downstream factories without introducing a message broker abstraction.
- Keeps blueprints focused on workflow intent.
- Avoids prematurely building a messaging system.
- Allows future factories to use queues or priority scheduling without making all factories queue-based.

## D009 — Blueprints have singular input and output payload contracts

Status: Accepted

Blueprints use singular `input` and `output` fields under `spec`.

- `spec.input.schema` describes the structured payload supplied to a run invocation.
- `spec.output.schema` describes the structured payload returned by a successful run.
- `spec.output.values` maps step outputs and expressions into the final run output object.

Durable files, blobs, reports, patches, traces, and external resources are modeled separately as `spec.artifacts`.

If `spec.input` is omitted, it defaults to an empty object input. If `spec.output` is omitted, it defaults to an empty object output. Empty-input and empty-output factories are first-class.

Factory composition should be explicit: one factory may use a capability such as `mw.invocation.create` to start another factory run, passing an input object derived from its own step outputs or run output.

### Rationale

- Singular input/output contracts make factory composition easier to reason about.
- The output schema of one factory can be compared with or transformed into the input schema of another.
- Avoids ambiguity between run output, step outputs, explicit downstream invocations, and artifacts.
- Keeps messaging/routing out of the core blueprint model.

## D010 — `mw` is not a distributed actor system

Status: Accepted

`mw` may use queues, workers, and distributed execution in some runtimes, but the protocol should not expose actors, mailboxes, subscriptions, or message routing as core abstractions.

The core execution model is:

```text
invocation + input payload -> factory run -> output payload + artifacts
```

Factory-to-factory composition should happen through explicit invocation creation, not implicit message passing or hidden output subscriptions.

### Rationale

- Keeps `mw` focused on autonomous software-production workflows rather than general distributed systems.
- Preserves bounded, auditable runs as the main execution unit.
- Avoids re-creating a message broker or actor runtime in the protocol.
- Allows queue-backed implementations later without requiring every factory to be queue-based.

## D011 — Factory-specific fields live under `spec`

Status: Accepted

A `Factory` artifact uses the shared protocol envelope. Factory-specific configuration lives under `spec`.

Initial `Factory.spec` fields:

```json
{
  "blueprint": {
    "ref": "./mw.blueprint.json"
  },
  "runtime": {
    "target": "local"
  },
  "providers": {},
  "secrets": {},
  "triggers": [],
  "policy": {},
  "observability": {}
}
```

### Required fields

- `blueprint`
- `runtime`
- `providers`

### Optional fields

- `secrets`
- `triggers`
- `policy`
- `observability`

### Rationale

- Keeps the shared protocol envelope consistent.
- Separates portable workflow intent from operational bindings.
- Makes provider resolution, secret references, runtime target, and policy explicit.
- Gives agents a predictable place to inspect how a blueprint is deployed.

## D012 — Factory triggers create invocations

Status: Accepted

Factory triggers create invocations. They do not send messages to actors and do not implicitly route blueprint outputs.

A trigger may map external event data into the blueprint's run input payload:

```json
{
  "type": "github.issue.labeled",
  "with": {
    "label": "mw-fix"
  },
  "input": {
    "issue_url": "${event.issue.url}"
  }
}
```

A factory may omit `triggers` and still be invoked manually by CLI/API.

Priority may be included as an optional scheduling hint, but this does not require every runtime to implement a priority queue.

### Rationale

- Preserves invocation as the common run-starting abstraction.
- Keeps factories composable without introducing a messaging system.
- Makes event-to-input mapping explicit and inspectable.
- Allows schedule, webhook, manual, queue-backed, and factory-created invocations to normalize into the same runtime model.

## D013 — Workpools are runtime/deployment concerns

Status: Accepted

Workpools are operational groupings of workers/factories used for scheduling, capacity, scaling, isolation, and execution. They are not part of the `Blueprint` protocol.

A blueprint should not know about workpools.

```text
Blueprint = workflow contract
Factory   = configured executor
Workpool  = operational execution/scheduling infrastructure
```

For v0.1, workpools are SDK/CLI/runtime/bootstrapper concerns. They may later appear as optional `Factory.spec.runtime` hints or as a separate protocol object such as `kind: Workpool`, but they should not complicate the initial blueprint/factory model.

### Rationale

- Keeps blueprints portable and focused on workflow intent.
- Avoids prematurely designing a distributed scheduler.
- Leaves room for local, CI, container, and cloud runtimes to manage capacity differently.
- Allows future workpool support without changing the core run model.

## D014 — Capabilities are abstract operation contracts; providers are concrete implementations

Status: Accepted

A capability describes an abstract operation a blueprint can use. A provider is a concrete implementation of one or more capabilities.

```text
Blueprint requires capabilities
Factory binds capabilities to providers
Runtime invokes providers during steps
```

Capability contracts should eventually define input schema, output schema, permissions, side effects, artifacts, mode, and normalized errors.

Provider declarations should define implemented capabilities, command adapter metadata, configuration schema, required secrets, runtime requirements, and provider metadata as those needs mature.

For v0.1, standalone `Capability` artifacts remain optional/future. `Provider` artifacts are supported for CLI-loadable command providers.

### Rationale

- Keeps blueprints portable across tools, models, CLIs, clouds, and agent harnesses.
- Makes runtime/provider substitution possible.
- Gives agents a clear vocabulary for selecting tools without hardcoding implementations.
- Allows capability and provider registries to emerge later without blocking the core blueprint/factory model.

## D015 — Provider bindings live in `Factory.spec.providers`

Status: Accepted

A factory binds blueprint-required capabilities to concrete providers under `Factory.spec.providers`.

```json
{
  "providers": {
    "agent.code": {
      "provider": "pi",
      "config": {
        "model": "claude-sonnet-4"
      }
    },
    "shell.exec": {
      "provider": "local-shell"
    }
  }
}
```

A workflow step invokes a capability through `uses`; the runtime resolves that capability using the factory's provider binding.

### Rationale

- Keeps provider/tool choices out of portable blueprints.
- Makes operational bindings explicit and inspectable.
- Supports different factories using different providers for the same blueprint.

## D016 — JSON Schema validates canonical protocol artifacts

Status: Accepted

`mw` uses JSON Schema to validate canonical protocol artifacts.

Initial schemas:

```text
protocol/schemas/shared.schema.json
protocol/schemas/blueprint.schema.json
protocol/schemas/factory.schema.json
```

The v0.1 schemas should be strict about the shared envelope and core blueprint/factory shape, but permissive for provider-specific config, permissions, policy, observability, artifacts, and capability-specific step inputs.

Semantic defaults such as omitted empty `input`/`output` contracts are documented and should be materialized by runtime normalization rather than relying only on JSON Schema.

### Rationale

- Reinforces canonical JSON as the protocol representation.
- Gives agents concrete validation targets.
- Enables actionable validation errors and repair workflows.
- Surfaces design inconsistencies early.

## D017 — Runs are runtime-generated protocol objects with `spec` and `status`

Status: Accepted

`Run` artifacts are runtime-generated protocol objects. Unlike authored `Blueprint` and `Factory` artifacts, a `Run` may include both `spec` and `status`.

```text
Blueprint: authored, spec only
Factory:   authored, spec only
Run:       runtime-generated, spec + status
```

A run records the factory/blueprint references, invocation, trigger, input payload, phase, step state, output payload, artifacts, errors, timing, and links to logs/events/traces.

The run record is current/final state. The event log is append-only history.

Initial run phases:

```text
pending
running
waiting
succeeded
failed
cancelled
```

Initial step phases:

```text
pending
running
waiting
succeeded
failed
skipped
cancelled
```

### Rationale

- Gives humans and agents a stable artifact for inspecting what happened.
- Supports auditability, debugging, repair loops, and future resumability.
- Separates authored desired configuration from observed runtime state.
- Preserves `events.jsonl` as append-only history while `run.json` stores current/final state.

## D018 — Initial CLI/runtime prototype is implemented in Go, protocol remains language-neutral

Status: Accepted

The initial `mw` CLI/runtime prototype will be implemented in Go.

The protocol remains language-neutral and schema-first. JSON Schema and protocol documentation define the canonical behavior, not Go-specific types or implementation details.

Future language ports and SDKs are expected. Possible SDKs include Go, TypeScript, Python, Rust, and others. SDKs should generate, validate, normalize, or execute canonical protocol artifacts rather than redefining the protocol independently.

### Rationale

- Go is well-suited for portable CLI tools, runtimes, workers, bootstrappers, and operational services.
- Go produces easy-to-distribute static binaries for local, CI, and cloud environments.
- Go code tends to be straightforward for humans and agents to read, modify, and repair.
- Protocol correctness can remain anchored in JSON Schema and docs while the implementation evolves.
- Keeping the protocol language-neutral leaves room for multiple SDKs and independent implementations.

## D020 — SDKs are primary; CLIs are disposable consumers

Status: Accepted

Each language gets its own SDK as a primary product. CLIs are convenience consumers of an SDK in some language; they are not the product. The protocol stays language-neutral.

For Go specifically:

```text
sdk/go/         Go SDK package — artifact load, validate, normalize, inspect
sdk/go/execution/  Go SDK runner sub-package — in-process local execution
cmd/mw/         Go reference CLI: a consumer of sdk/go and sdk/go/execution
```

The CLI handles argument parsing, stdout/stderr, and exit codes. Everything else lives in the SDK so the CLI implementation language stays incidental — a future TypeScript or Rust CLI consuming a TypeScript or Rust SDK would be equivalent.

The split between `sdk/go/` and `sdk/go/execution/` is a Go-internal organization choice. Other-language SDKs decide independently whether to ship a runner.

### Rationale

- Go users get an importable, `go get`-able SDK as the primary integration surface.
- The CLI is replaceable without disturbing SDKs or the protocol.
- Other-language SDKs are peers, not afterthoughts.
- Cross-SDK behavior is anchored by `protocol/` schemas and (eventually) conformance fixtures.

## D019 — `mw` is not a distributed production workflow platform

Status: Accepted

`mw` should not become a distributed production workflow platform. The Go local runner is a viable standalone runtime for factories on developer machines and trusted workstations, and it also supports testing, protocol validation, dogfooding, and simple team automation.

Hosted/distributed production concerns should be delegated to host workflow systems where possible, such as Convex workflow components, GitHub Actions, Temporal, Dagster, Argo, cloud worker platforms, CI systems, or custom internal orchestrators.

`mw` should focus on:

- protocol artifacts
- blueprint/factory contracts
- validation and normalization
- capability/provider vocabulary
- agent task structure
- artifact/run conventions
- bootstrap/adapter generation
- standalone local factory execution

`mw` should avoid owning, at least initially:

- durable retries
- production cron scheduling
- distributed queues
- long-running worker orchestration
- production-grade workflow state machines
- complex parallel execution semantics
- full observability infrastructure

### Rationale

- Existing workflow systems already solve durable execution, retries, scheduling, queues, and observability.
- The unique value of `mw` is the autonomous software factory protocol, standalone local execution, and SDK/adapter integration, not another distributed workflow platform.
- Keeping the local runner small reduces scope creep and preserves portability while keeping local factories useful.
- Bootstrap/adapters can let factories run on the workflow systems teams already use.

## D021 — Step `if` is the canonical skip/gating mechanism

Status: Accepted

Optional step execution should be modeled with step-level `if` predicates rather than provider-specific `enabled` flags.

```json
{
  "id": "post_review",
  "if": "${steps.candidate.outputs.found == true && vars.post_review == 'true'}",
  "uses": "github.pr.review.create"
}
```

Providers may still return domain-specific skipped/no-op states when that is part of the capability contract, but generic execution gating belongs in the workflow graph.

### Rationale

- Keeps optional execution visible in the blueprint.
- Avoids every provider inventing its own `enabled` semantics.
- Makes write-capability gates easier to inspect and reason about.
- Keeps provider contracts focused on the operation they implement.
- Maps better to host workflow systems that have native conditional steps.

## D022 — Prefer stable domain capabilities over complex generic control flow

Status: Accepted

When branchy behavior is domain-specific, prefer a capability that returns stable domain outputs over modeling all branches with generic workflow control flow.

For example, PR review candidate selection is represented as:

```text
github.pr.review_candidate
```

rather than a long chain of generic conditional steps for listing PRs, checking review counts, fetching diffs, and materializing branch-specific default outputs.

A stable domain capability can return:

```json
{
  "found": false,
  "status": "already_reviewed",
  "skip_reason": "PR already has 1 review(s)",
  "pr_number": 123,
  "diff": ""
}
```

or:

```json
{
  "found": true,
  "status": "review_candidate_found",
  "final_status": "review_generated",
  "diff": "diff --git ..."
}
```

### Rationale

- Keeps blueprints readable and close to factory intent.
- Avoids turning `mw` into a general-purpose workflow programming language.
- Gives downstream steps and run output materialization stable fields to reference.
- Encapsulates provider/domain knowledge where it belongs.
- Preserves minimal conditionals for true workflow-level gates.

## D023 — Fallback expressions support optional step outputs

Status: Accepted

Run output materialization may use `??` fallback expressions for optional step outputs.

```json
{
  "review_body": "${steps.draft_review.outputs.body ?? null}",
  "posted": "${steps.post_review.outputs.posted ?? false}",
  "status": "${steps.post_review.outputs.status ?? steps.candidate.outputs.final_status}"
}
```

Fallbacks should remain small and predictable. They are intended to support optional/skipped steps and stable run outputs, not to become a full expression language.

### Rationale

- Allows step `if` to skip optional steps without forcing skipped-step default outputs.
- Keeps providers free of generic `enabled` flags.
- Supports direct run output mapping from provider outputs.
- Avoids reintroducing final shell summarization steps only to handle missing values.

## D024 — Provider artifacts define CLI-loadable command providers

Status: Accepted

The CLI/local runner should support user-defined providers without requiring SDK modification or a custom CLI build. A `kind: Provider` artifact can define a command adapter for one or more capabilities.

```json
{
  "millwright": "0.1",
  "kind": "Provider",
  "metadata": { "name": "acme-review-agent" },
  "spec": {
    "implements": ["agent.review"],
    "command": {
      "command": "./bin/acme-review-agent",
      "args": []
    }
  }
}
```

The runner discovers Provider artifacts in a `providers/` directory next to the artifact being run, and explicit provider flags/SDK registration can override or extend that set. It invokes command providers with a JSON request on stdin and expects a JSON provider result on stdout. This keeps provider implementations language-neutral and usable in local, Docker, VM, and CI environments.

### Rationale

- Keeps the CLI a thin wrapper around SDK primitives while preserving extensibility.
- Allows teams to ship providers alongside blueprints/factories as self-contained factory bundles.
- Avoids Go plugins, SDK forks, and hardcoded provider lists.
- Works with shell scripts, binaries, and wrappers around internal services.
- Supports local and VM-based factory execution without becoming a hosted platform.

## D025 — Command provider working directory and environment

Status: Accepted

Command providers support `cwd` and `env` configuration from two sources:

1. **Provider artifact** (`spec.command.cwd`, `spec.command.env`): base configuration that ships with the provider definition.
2. **Factory provider binding config** (`config.cwd`, `config.env`): operational overrides that are environment-specific.

Priority order for environment variables: process environment < provider artifact `env` < factory config `env`.

Priority order for working directory: provider artifact `cwd` < factory config `cwd`.

Relative `cwd` paths in provider artifacts are resolved from the provider file location. Relative `cwd` paths in factory config are resolved from the run directory.

### Rationale

- Provider artifacts define defaults that work in typical environments.
- Factory config allows per-environment overrides without modifying the provider artifact.
- Process environment is always the base; providers and config add on top.
- Different resolution bases make sense: provider paths are relative to the provider file, config paths are relative to the working directory of the run.

## D026 — Default output schemas allow additional properties

Status: Accepted

When a blueprint does not declare an explicit `output.schema`, the runtime defaults to `{"type": "object", "additionalProperties": true}`. This allows output materialization to work without requiring authors to declare every output field in a schema.

When explicit `output.schema` fields are declared, they are validated strictly against that schema.

### Rationale

- Most local blueprints use `output.values` to map step outputs into run output without specifying a full JSON Schema.
- Defaulting to `additionalProperties: false` made simple blueprints fail at runtime when their output contained any key not declared in a schema they never wrote.
- The principle: be permissive by default, strict when explicit.

## D027 — Capability naming uses domain.resource.operation

Status: Accepted

Capability names follow the pattern `domain.resource.operation`:

- **Domain**: the system or scope (`github`, `agent`, `shell`, `mw`, `git`, `fs`).
- **Resource**: the primary noun (`pr`, `issue`, `comment`, `review`).
- **Operation**: the action (`list`, `get`, `create`, `diff`, `exec`).

Rules:

- One or two levels for generic/built-in capabilities: `shell.exec`, `agent.review`.
- Three levels for domain-specific capabilities: `github.pr.list`.
- Avoid four or more levels — use a domain-specific composite instead: `github.pr.review_candidate` not `github.pr.review.candidate`.
- Use `mw.` for protocol-level capabilities: `mw.invocation.create`.
- Separate read and write operations so side effects are explicit.

Provider names identify an implementation, not a capability: `gh-cli`, `claude-cli`, `pi-cli`. Provider names should be short, hyphenated, and implementation-specific.

### Rationale

- Consistent naming makes blueprints readable and providers discoverable.
- Separating read/write capabilities makes side effects visible at the capability name level.
- Collapsing deep nesting into composite operations keeps expression references short and prevents complex conditional branching for common domain patterns.

## D028 — Single Go module for now; revisit when release coordination demands it

Status: Accepted

The repository ships as a single Go module (`github.com/millwright-run/millwright`). All Go packages — `sdk/go`, `sdk/go/execution`, `cmd/mw` — version and tag together.

A multi-module layout (separate `go.mod` for `sdk/go`, allowing it to version independently of the CLI) is intentionally deferred. Multi-module monorepos carry real operational cost: each module needs its own tag namespace, replace directives multiply, and tooling (`go install`, `go get`, IDEs, `pkg.go.dev`) is friendlier to single-module repos.

The trigger to revisit is concrete release-coordination pain: e.g., wanting to ship a SDK patch without re-tagging the CLI, or a downstream consumer asking for a stable SDK contract while the CLI churns. Until then, single-module is simpler and equally functional.

When other-language SDKs land (TypeScript under `sdk/typescript/`, etc.), they exist as their own package-manager artifacts (`package.json`, etc.) and are unaffected by Go module structure. They can version on their own cadence regardless of the Go module decision.

### Rationale

- Lower operational overhead until coordination pain is real.
- Single-module repos are friendlier to `go get` and to `pkg.go.dev`.
- Multi-module split is a one-way migration in spirit, but easy enough to do later if and when the trigger appears.
- TypeScript and other SDKs use their own ecosystem's versioning; the Go choice does not bind them.

## D029 — Temporal is the default local runtime; SDKs stay standalone

Status: Accepted

Dogfooding moved Millwright away from a custom in-process local runner as the product runtime. `mw run` now uses the Go Temporal adapter by default, auto-starting a local Temporal dev server and worker for local addresses when needed.

The old Go runner implementation should be treated as temporary shared/reference execution helpers and conformance support, not as a separate product runtime. The planned package structure is:

```text
sdk/go/execution/           shared Go execution semantics and provider helpers
sdk/go/adapters/temporal/   Go Temporal adapter
```

Each SDK should remain standalone for its ecosystem. A TypeScript user should be able to consume a future TypeScript package without Go runtime dependencies. Duplication across SDKs is acceptable when it is conformance-driven and keeps each ecosystem self-contained.

### Rationale

- Millwright should remain protocol-first and adapter-oriented, not become a custom workflow platform.
- Temporal provides durable orchestration, retries, cancellation, and workflow history for local execution.
- SDK users should install only the SDK/runtime support appropriate for their ecosystem.
- Protocol schemas and conformance fixtures are the cross-language contract that prevents semantic drift.
