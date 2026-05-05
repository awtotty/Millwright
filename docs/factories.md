# Factories

A factory is a configured/deployable component that executes a blueprint in a real environment.

Factories answer: **where and how does this blueprint run?**

A factory binds a portable blueprint to concrete runtime targets, providers, secrets, triggers, policy, and observability.

## Canonical shape

Factories use the shared protocol envelope. Factory-specific configuration lives under `spec`.

```json
{
  "$schema": "https://millwright.run/schemas/v0.1/factory.schema.json",
  "millwright": "0.1",
  "kind": "Factory",
  "metadata": {
    "name": "issue-fixer-local",
    "version": "0.1.0"
  },
  "spec": {
    "blueprint": {},
    "runtime": {},
    "providers": {},
    "secrets": {},
    "triggers": [],
    "vars": {},
    "policy": {},
    "observability": {}
  }
}
```

## `Factory.spec` v0.1

Recommended top-level fields inside `spec`:

```json
{
  "blueprint": {
    "ref": "./mw.blueprint.json"
  },
  "runtime": {
    "target": "temporal",
    "address": "localhost:7233",
    "namespace": "default",
    "task_queue": "millwright-local"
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
- `vars`
- `policy`
- `observability`

## Blueprint reference

`blueprint` identifies the blueprint executed by the factory.

Local file reference:

```json
{
  "blueprint": {
    "ref": "./issue-to-pr.mw.json"
  }
}
```

Potential future package reference:

```json
{
  "blueprint": {
    "package": "millwright.run/blueprints/issue-to-pr",
    "version": "0.1.0"
  }
}
```

For v0.1, local `ref` is enough.

## Runtime target

`runtime` describes where/how the factory should execute.

```json
{
  "runtime": {
    "target": "temporal",
    "address": "localhost:7233",
    "namespace": "default",
    "task_queue": "millwright-local"
  }
}
```

Potential targets:

```text
temporal
docker
github-actions
kubernetes
cloud-worker
```

Target-specific fields may be added under `runtime`:

```json
{
  "runtime": {
    "target": "docker",
    "image": "node:22",
    "workdir": "/workspace"
  }
}
```

## Providers

`providers` binds blueprint-required capabilities to concrete implementations.

```json
{
  "providers": {
    "shell.exec": {
      "provider": "local-shell",
      "config": {
        "cwd": "${workspace.repo}"
      }
    },
    "agent.code": {
      "provider": "pi",
      "config": {
        "model": "claude-sonnet-4"
      }
    },
    "github.pr.create": {
      "provider": "github-cli"
    }
  }
}
```

The keys are capability names requested by the blueprint. The `provider` value names a concrete provider available to the runtime. The optional `config` object is provider-specific non-secret configuration; the runtime passes only the matched capability binding's config to the invoked provider.

## Secrets

`secrets` maps symbolic secret names to references. Inline secret values should not be stored in factory artifacts.

```json
{
  "secrets": {
    "GITHUB_TOKEN": "env.GITHUB_TOKEN",
    "ANTHROPIC_API_KEY": "env.ANTHROPIC_API_KEY"
  }
}
```

Potential future secret reference forms:

```text
env.NAME
file:/path/to/secret
vault:path/to/secret
aws-secrets-manager:name
```

## Triggers

Triggers create invocations. They do not send messages to actors or route outputs implicitly.

A factory may omit `triggers`; it can still be invoked manually by CLI/API.

Manual trigger:

```json
{
  "triggers": [
    {
      "type": "manual"
    }
  ]
}
```

Schedule trigger for a self-fetching factory:

```json
{
  "triggers": [
    {
      "type": "schedule",
      "with": {
        "cron": "0 * * * *"
      },
      "input": {}
    }
  ]
}
```

Webhook-style trigger that maps event data into run input:

```json
{
  "triggers": [
    {
      "type": "github.issue.labeled",
      "with": {
        "label": "mw-fix"
      },
      "input": {
        "issue_url": "${event.issue.url}"
      }
    }
  ]
}
```

Optional trigger priority hint:

```json
{
  "type": "github.issue.labeled",
  "priority": 70,
  "input": {
    "issue_url": "${event.issue.url}"
  }
}
```

Priority is a scheduling hint, not a requirement that every runtime implement a priority queue.

## Vars

`vars` defines non-secret factory variables available to expressions as `factory.vars`.

```json
{
  "vars": {
    "repository": "OWNER/REPO"
  }
}
```

Factory variables are useful for deployment-specific configuration that is not secret and should not be hardcoded into portable blueprints.

## Policy

`policy` defines operational constraints.

```json
{
  "policy": {
    "concurrency": 2,
    "timeout_minutes": 60,
    "approval_required": [
      "github.pr.merge",
      "package.publish"
    ]
  }
}
```

Initial policy ideas:

- concurrency limit
- run timeout
- approval-required capabilities
- deny/allow capability overrides
- max invocation priority
- retry policy defaults

Keep security-sensitive policy explicit and easy for agents to inspect.

## Observability

`observability` configures where runtime events, logs, traces, summaries, or metrics go.

```json
{
  "observability": {
    "events": "local-jsonl",
    "logs": "local-files",
    "summary": {
      "provider": "github.comment",
      "when": "failure"
    }
  }
}
```

For v0.1, local filesystem events/logs are enough.

## Relationship to blueprints

```text
Blueprint       = reusable recipe
Factory         = recipe + real-world bindings
Invocation      = request to start a run
Factory run     = one invocation with input payload, state, output, and artifacts
```

The same blueprint may have multiple factories:

```text
issue-to-pr blueprint
  -> local-dev factory
  -> github-actions factory
  -> cloud-worker factory
  -> enterprise-locked-down factory
```

## Complete canonical example

```json
{
  "$schema": "https://millwright.run/schemas/v0.1/factory.schema.json",
  "millwright": "0.1",
  "kind": "Factory",
  "metadata": {
    "name": "issue-fixer-local",
    "version": "0.1.0",
    "description": "Local issue-to-PR factory."
  },
  "spec": {
    "blueprint": {
      "ref": "./issue-to-pr.mw.json"
    },
    "runtime": {
      "target": "temporal",
      "address": "localhost:7233",
      "namespace": "default",
      "task_queue": "millwright-local"
    },
    "providers": {
      "github.issue.read": {
        "provider": "github-cli"
      },
      "git.checkout": {
        "provider": "local-git"
      },
      "git.commit": {
        "provider": "local-git"
      },
      "shell.exec": {
        "provider": "local-shell"
      },
      "agent.code": {
        "provider": "pi",
        "config": {
          "model": "claude-sonnet-4"
        }
      },
      "github.pr.create": {
        "provider": "github-cli"
      }
    },
    "secrets": {
      "GITHUB_TOKEN": "env.GITHUB_TOKEN",
      "ANTHROPIC_API_KEY": "env.ANTHROPIC_API_KEY"
    },
    "triggers": [
      {
        "type": "manual"
      }
    ],
    "policy": {
      "concurrency": 1,
      "timeout_minutes": 60
    },
    "observability": {
      "events": "local-jsonl",
      "logs": "local-files"
    }
  }
}
```

## Open questions

- Should `providers` be required if a runtime can auto-detect providers?
- Should `runtime.target` remain required in source artifacts now that `mw run` defaults to Temporal?
- Which trigger types belong in v0.1?
- How much policy belongs in the core schema versus runtime/provider extensions?
- How should factory deployment state be separated from source-controlled factory config?
