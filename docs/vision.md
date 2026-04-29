# Vision

`orc` defines a protocol and bootstrapper for software factories.

A **software factory** is a configured automation component that accepts work, uses connected tools and agents, produces artifacts, and reports auditable results. Factories are described by portable **blueprints** and instantiated against real environments through providers, secrets, permissions, triggers, and runtime policy.

`orc` is not intended to be a full production workflow engine. It should describe autonomous software factories and help bootstrap them onto existing execution systems where possible.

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

`orc` is designed for that world: a world where humans increasingly specify goals, architecture, constraints, policies, and review criteria, while autonomous software factories perform much of the implementation, validation, integration, and reporting work.

The protocol should therefore treat agents not as chatbots embedded in scripts, but as production workers inside auditable, repeatable, policy-governed factories.

Because agents will often author, inspect, repair, and execute `orc` artifacts, the protocol and runtime should themselves be designed for agent comprehension. Documentation, schemas, examples, repository layout, command output, and error messages are part of the agent interface.

## Thesis

`orc` should be the protocol layer for autonomous, repeatable, portable software factories.

It should let teams and agents define:

1. **What** a factory does: blueprint
2. **What capabilities** it needs: capability contracts
3. **How** those capabilities are satisfied: providers
4. **Where** it runs: runtime target/bootstrapper
5. **What happened**: typed artifacts, events, logs, traces

## Non-goals, initially

- Not a hosted SaaS first
- Not a production workflow engine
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
