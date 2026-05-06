# Vision

`mw` defines a protocol and bootstrapper for software factories: portable, inspectable components that coordinate deterministic tools and bounded agent work.

A **software factory** is a configured automation component that accepts work, uses connected tools and agents, produces artifacts, and reports auditable results. Factories are described by portable **blueprints** and instantiated against real environments through providers, secrets, permissions, triggers, and runtime policy.

`mw` has two first-class delivery modes:

1. standalone SDKs and adapters for embedding factories into existing tools, products, and workflow systems
2. a Temporal-backed local runtime for running factories on a developer machine or trusted workstation

The local runtime should be genuinely useful for local automation, dogfooding, and personal/team factory execution without Millwright growing its own distributed workflow platform. For hosted or production workloads, `mw` should help bootstrap factories onto existing execution systems where possible.

A practical success criterion is proving the same artifact intent across at least two runtime/host adapters.

## Problem

AI coding systems are becoming powerful, but production use tends to be ad hoc:

- prompts and scripts are buried in CI jobs, chat commands, or local shell history
- agent harnesses are not interchangeable
- workflows mix deterministic steps and agentic work without a common protocol
- security and permissions are implicit
- outputs and logs are inconsistent
- deployment targets are fragmented: local machines, CI, VMs, containers, cloud workers

Teams need repeatable software-production workflows, not just one-off agent sessions.

## Ethos

Anthropic describes the broader shift well:

> “Engineers are shifting from writing code to coordinating agents that write code, focusing their own expertise on architecture, system design, and strategic decisions.”

`mw` is designed for that world: a world where humans increasingly specify goals, architecture, constraints, policies, and review criteria, while autonomous software factories perform much of the implementation, validation, integration, and reporting work.

The protocol should therefore treat agents not as chatbots embedded in scripts, but as production workers inside auditable, repeatable, policy-governed factories.

Because agents will often author, inspect, repair, and execute `mw` artifacts, the protocol and runtime should themselves be designed for agent comprehension. Documentation, schemas, examples, repository layout, command output, and error messages are part of the agent interface.

## Thesis

`mw` should be the protocol layer for autonomous, repeatable, portable software factories.

The core value is not replacing TypeScript, Python, CI systems, or agent harnesses. The core value is making factory and step contracts explicit: inputs, outputs, capabilities, providers, skills, side effects, run records, and artifacts are all visible to humans, agents, SDKs, and host systems.

In practice, value concentrates in two pillars:

1. **Factory portability** across runtime adapters/hosts.
2. **Typed step contracts** (input/output/error/artifact expectations) that reduce agent/provider drift and increase run reliability.

Providers are intentionally open-ended. `mw` may ship useful reference providers, but users and teams should be able to define their own providers for internal tools, hosted services, agent systems, deployment platforms, policy systems, and artifact stores without modifying the SDK.

It should let teams and agents define:

1. **What** a factory does: blueprint
2. **What capabilities** it needs: capability contracts
3. **How each step behaves**: typed step contracts (input/output/error/artifact expectations)
4. **How** those capabilities are satisfied: providers
5. **Where** it runs: runtime target/bootstrapper
6. **What happened**: typed artifacts, events, logs, traces

## Delivery modes

`mw` should support both local and embedded usage.

### Temporal-backed local runtime

The CLI is the preferred interface for running factories directly on a local machine. By default it uses the Temporal adapter and can auto-start a local Temporal dev server and worker. This is valuable for individual developers, trusted workstation automation, local dogfooding, and simple team workflows.

Temporal is the current proving adapter, not the long-term lock-in point.

It should be easy to install, easy to inspect, and useful without requiring a hosted control plane.

### SDKs and adapters

Most product, hosted, or deeply integrated uses will likely embed `mw` through SDKs and adapters. SDKs should let existing applications and workflow systems load artifacts, validate contracts, bind providers, start runs, and emit standard run records/artifacts without shelling out to the CLI.

## Current proof point

The provider-based PR review dogfood example shows the intended direction:

```text
candidate    -> github.pr.review_candidate
review       -> agent.review
post_review  -> github.pr.review.create
```

The same work started as a large shell script. Factoring it into capabilities made the factory easier to read, safer to inspect, and easier to maintain:

- GitHub-specific branching lives in `github.pr.review_candidate`, which returns a stable candidate shape.
- Review drafting is an `agent.review` capability using a reusable review skill.
- Posting is an explicit write capability gated by step `if` and factory config.
- Run output is materialized directly from provider outputs.

This is the intended pattern: use shell as an escape hatch, but prefer capabilities/providers when they make factory intent clearer.

## Non-goals, initially

- Not a hosted SaaS first
- Not a distributed production workflow platform
- Not a general-purpose workflow engine clone
- Not a distributed queue/actor system
- Not a single agent harness
- Not tied to one cloud, model, CI, VCS, workflow engine, or programming language

## North-star demo

A user writes or installs an `issue-to-pr` blueprint. They bind it to GitHub, a coding-agent provider, and a runtime target. When a GitHub issue receives a label, the factory:

1. reads the issue
2. clones/checks out the repo
3. asks an agent to implement a bounded fix
4. runs deterministic tests/lint
5. opens a pull request
6. records artifacts, logs, and a trace
7. asks for human approval if risk/policy requires it
