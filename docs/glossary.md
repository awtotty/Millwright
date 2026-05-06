# Glossary

## Blueprint

A portable, declarative workflow specification. It defines a run input schema, workflow steps, required capabilities, agent subtasks, deterministic automation, a run output schema, artifacts, policies, and success criteria.

Blueprints answer: **what should happen?**

## Factory

A configured/deployable component that executes a blueprint in a real environment. It binds the blueprint to providers, secrets, triggers, storage, runtime target, observability, and operational policy.

Factories answer: **where and how does this run?**

## Factory run

One execution instance of a factory with a concrete invocation, input payload, state, output, logs, and artifacts.

Runs answer: **what happened this time?**

## Invocation

A request to start a factory run. An invocation supplies the run input payload and records why/how the run started. Invocations may come from CLI, schedules, webhooks, queues, or other factories, but `mw` does not require a built-in messaging system.

## Input

The structured payload supplied by an invocation to a run. A blueprint declares its input contract under `spec.input.schema`.

## Output

The structured payload returned by a successful run. A blueprint declares its output contract under `spec.output.schema` and maps values into it with `spec.output.values`.

## Step

A node in a blueprint workflow. A step can be deterministic, agentic, human-gated, or a control-flow primitive.

## Step contract

The machine-checkable expectations for a step: input shape, output shape, error/failure shape, and optional artifact expectations. Step contracts are central to reliability and agent/provider consistency.

## Deterministic step

A step whose behavior is mostly predictable and tool-driven, e.g. shell command, API call, lint, test, commit, PR creation, data query.

## Agent step

A bounded subtask delegated to an agent provider, e.g. fix bug, write test, summarize logs, produce migration plan.

## Capability

An abstract operation required by a blueprint, such as `shell.exec`, `git.clone`, `github.pr.create`, `agent.code`, or `slack.notify`.

Capabilities answer: **what operation is needed?**

## Provider

A concrete implementation of one or more capabilities. Examples: local bash provider for `shell.exec`, GitHub CLI provider for `github.pr.create`, Claude Code provider for `agent.code`.

Providers answer: **which tool performs the operation?**

## Artifact

A durable file, blob, external resource, or typed attachment produced or consumed by a step/run: patch, test result, markdown report, log bundle, dataset, trace. Artifacts are separate from the structured run output object.

## Runtime

The engine that validates, resolves, schedules, executes, observes, and persists blueprint runs.

## Bootstrapper

A tool that packages a factory for a target environment such as local, Docker, GitHub Actions, Kubernetes, or a cloud worker.
