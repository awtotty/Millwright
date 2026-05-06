# Design principles

## 0. Built for agent-authored and agent-operated factories

`mw` protocol artifacts should be easy for agents to discover, understand, generate, validate, normalize, repair, diff, and execute. Human readability matters, but unambiguous machine operation matters more.

The protocol and reference implementation should be designed to be read and used effectively by agents: clear naming, flatter structure, local `AGENTS.md` guidance, machine-readable schemas, actionable errors, and examples that demonstrate intended usage.

## 1. Protocol first, runtime second

`mw` should define stable concepts and contracts before optimizing for one implementation. The protocol should survive multiple runtimes and providers.

Milestone planning should prioritize proving behavior across more than one adapter before expanding SDK surface area.

## 2. Portable by default

Blueprints should avoid embedding assumptions about local machines, CI vendors, agent harnesses, or clouds. Environment-specific choices belong in factories/provider bindings.

## 3. Hybrid workflows are first-class

Agent work and deterministic automation should compose naturally in one workflow graph.

## 4. Agent steps must be bounded

Agent steps should declare goal, context, allowed tools, permissions, expected step outputs, budget, and success/evaluation criteria. Avoid unstructured prompt blobs as the only interface.

## 5. Capabilities over tools

Blueprints request abstract capabilities. Factories bind those capabilities to concrete providers.

## 6. Typed outputs and artifacts over stringly blobs

Runs should produce structured output payloads, and steps should exchange typed outputs/artifacts wherever possible: patches, test results, issues, PRs, reports, datasets, traces.

## 7. Observable and resumable

Every run should produce events, logs, state, and artifacts sufficient for debugging, auditing, and resuming.

## 8. Security is a core protocol concern

Permissions, secrets, filesystem access, network access, shell commands, and human approvals should be explicit.

## 9. Local-first MVP

Start with a local Temporal-backed runtime and simple filesystem-backed run artifacts. Design so the same protocol can target containers, CI, cloud jobs, and long-running workers.

## 10. Minimal primitives, extensible adapters

Keep the core protocol small. Let capabilities/providers grow through extension packages.
