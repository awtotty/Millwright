# Architecture

## Layers

```text
+-----------------------------------------------------+
| Blueprints                                          |
| Portable workflow specs                             |
+-----------------------------------------------------+
| Factories                                           |
| Provider bindings, triggers, secrets, target config |
+-----------------------------------------------------+
| Runtime                                             |
| Validation, scheduling, state, events, artifacts    |
+-----------------------------------------------------+
| Providers                                           |
| GitHub, git, shell, agent harnesses, Slack, DBs     |
+-----------------------------------------------------+
| Environments                                        |
| Local, Docker, GitHub Actions, K8s, cloud workers   |
+-----------------------------------------------------+
```

## Package sketch

Future package boundaries could look like:

```text
orc-protocol/            schema, types, spec docs
orc-runtime/             reference runtime
orc-cli/                 CLI frontend
orc-bootstrap/           target generators
orc-provider-shell/      shell.exec provider
orc-provider-git/        git capabilities
orc-provider-github/     GitHub capabilities
orc-provider-agent-*     agent harness providers
```

For now this repository is a design workspace, not necessarily the final monorepo layout.

## Execution lifecycle

1. Load blueprint
2. Load factory config or ephemeral local bindings
3. Validate schema
4. Resolve required capabilities to providers
5. Check permissions/secrets
6. Normalize CLI/schedule/webhook/factory request into an invocation
7. Validate invocation input against `Blueprint.spec.input.schema`
8. Create run record
9. Execute workflow steps
10. Persist step events/logs/artifacts
11. Materialize run output from `Blueprint.spec.output.values`
12. Evaluate success criteria
13. Emit final run summary

## Key split

```text
Blueprint:   abstract, reusable, mostly portable
Factory:     bound, deployable, operational
Invocation:  request to start a run with input payload and trigger metadata
Run:         concrete execution instance
Provider:    concrete implementation of capabilities
Runtime:     orchestrates execution and state
Bootstrapper: generates deployment assets for a target
```
