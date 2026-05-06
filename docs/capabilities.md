# Capabilities and providers

Capabilities are abstract operation contracts. Providers are concrete implementations of those contracts. Agent capabilities may also reference skills: reusable procedures/context that help an agent perform a task well. See [`skills.md`](skills.md).

```text
Blueprint requires capabilities
Factory binds capabilities to providers
Agent steps may request skills
Runtime invokes providers during steps
```

## Core concepts

### Capability

A capability describes an operation a blueprint can use, such as `shell.exec`, `git.checkout`, `github.pr.create`, or `agent.code`.

A capability contract should define (and Millwright should increasingly enforce):

- name
- version, eventually
- input schema
- output schema
- required/possible permissions
- possible artifacts
- side effects
- whether the operation is deterministic, agentic, human-gated, or external side-effecting
- normalized error shape

### Provider

A provider is a concrete implementation of one or more capabilities.

Examples:

- `local-shell` implements `shell.exec`
- `local-git` implements `git.checkout`, `git.commit`, `git.diff`
- `github-cli` implements `github.issue.read`, `github.pr.create`
- `pi` implements `agent.code`
- `claude-code` implements `agent.code`

### Skill

A skill is task-specific operating knowledge for an agent: instructions, rubrics, context packs, tool-use patterns, or evaluation guidance.

Examples:

- `code-review`
- `security-review`
- `test-generation`
- `react-performance-review`
- `database-migration`

Skills are not workflow steps by themselves. They are guidance used by providers implementing agent capabilities such as `agent.review` or `agent.code`.

Blueprints should reference skills by portable intent/name. Factories and providers can resolve those references to provider-native skills, prompt templates, local files, GSD commands, pi skills, Claude Code skills, or internal agent profiles.

### Provider binding

A provider binding is the factory-level mapping from a required capability to a provider implementation.

```json
{
  "providers": {
    "shell.exec": {
      "provider": "local-shell"
    },
    "agent.code": {
      "provider": "pi",
      "config": {
        "model": "claude-sonnet-4"
      }
    }
  }
}
```

## Why capabilities?

Blueprints should be portable across environments and tools. A blueprint should say it needs `github.pr.create` or `agent.code`, not hardcode a specific CLI, SDK, model, or agent harness unless the workflow truly depends on it.

This allows the same blueprint to run with different providers:

```text
agent.code -> pi
agent.code -> claude-code
agent.code -> openai-codex
agent.code -> internal-agent-harness
```

## Example capabilities

```text
shell.exec
fs.read
fs.write
git.clone
git.checkout
git.commit
git.diff
github.issue.read
github.pr.create
github.comment.create
agent.code
agent.review
mw.invocation.create
browser.use
slack.notify
db.query
artifact.upload
metrics.emit
```

## Capability contract shape

A future capability artifact could look like:

```json
{
  "$schema": "https://millwright.run/schemas/v0.1/capability.schema.json",
  "millwright": "0.1",
  "kind": "Capability",
  "metadata": {
    "name": "agent.code",
    "version": "0.1.0",
    "description": "Ask a coding agent to make bounded changes in a workspace."
  },
  "spec": {
    "mode": "agentic",
    "input": {
      "schema": {
        "type": "object",
        "properties": {
          "goal": { "type": "string" },
          "context": {
            "type": "array",
            "items": { "type": "string" }
          },
          "constraints": {
            "type": "array",
            "items": { "type": "string" }
          },
          "expected_outputs": { "type": "object" }
        },
        "required": ["goal"]
      }
    },
    "output": {
      "schema": {
        "type": "object",
        "properties": {
          "summary": { "type": "string" },
          "files_changed": {
            "type": "array",
            "items": { "type": "string" }
          },
          "patch_path": { "type": "string" }
        }
      }
    },
    "permissions": {
      "filesystem": {
        "read": true,
        "write": true
      },
      "shell": {
        "optional": true
      }
    },
    "effects": [
      "filesystem.write",
      "git.diff"
    ],
    "artifacts": {
      "patch": {
        "type": "git.patch"
      }
    }
  }
}
```

For v0.1, full `Capability` artifacts are optional/future. The key requirement today is explicit, machine-checkable enough contract behavior for runtimes and agents; roadmap work hardens this toward stricter typed enforcement.

## Reference implementation provider interface

The Go reference runtime now has a minimal provider interface:

```go
type Provider interface {
    Name() string
    Supports(capability string) bool
    Invoke(ctx ProviderContext, input map[string]interface{}) (ProviderResult, error)
}
```

Conceptually:

```text
step.with + runtime context -> provider -> outputs/artifacts/logs/error
```

Current built-in provider:

```text
local-shell implements shell.exec
```

This is intentionally small. It is enough to dogfood local deterministic providers and command-provider adapters for tools such as `gh`, `pi`, `claude`, and other agent/data/tool harnesses.

## Provider declaration shape

A command provider artifact can look like:

```json
{
  "$schema": "https://millwright.run/schemas/v0.1/provider.schema.json",
  "millwright": "0.1",
  "kind": "Provider",
  "metadata": {
    "name": "pi",
    "version": "0.1.0",
    "description": "Provider for running coding-agent subtasks through pi."
  },
  "spec": {
    "implements": ["agent.code"],
    "config": {
      "schema": {
        "type": "object",
        "properties": {
          "model": { "type": "string" }
        }
      }
    },
    "secrets": ["ANTHROPIC_API_KEY"],
    "runtime": {
      "requires": ["pi-cli"]
    }
  }
}
```

For v0.1, provider declarations may live in code/docs rather than standalone protocol artifacts.

## Step invocation

A workflow step invokes a capability through `uses`:

```json
{
  "id": "test",
  "uses": "shell.exec",
  "with": {
    "command": "npm test"
  }
}
```

The runtime resolves `shell.exec` through the factory's provider binding:

```json
{
  "providers": {
    "shell.exec": {
      "provider": "local-shell"
    }
  }
}
```

Then the provider receives the step's `with` object as capability input, plus runtime context such as workspace, secrets, permissions, run metadata, and artifact directory.

## Provider result shape

Provider results should normalize to a common shape conceptually:

```json
{
  "status": "success",
  "outputs": {},
  "artifacts": {},
  "logs": [],
  "metadata": {}
}
```

Failure shape:

```json
{
  "status": "failure",
  "error": {
    "code": "SHELL_COMMAND_FAILED",
    "message": "Command exited with code 1.",
    "details": {},
    "retryable": false
  },
  "outputs": {},
  "artifacts": {},
  "logs": [],
  "metadata": {}
}
```

These shapes are the basis of step reliability and should converge toward formal runtime-enforced schemas.

## Modes

Capabilities may be categorized by mode:

```text
deterministic
agentic
human
external
control
```

Examples:

- `shell.exec`: deterministic-ish, side-effecting
- `github.pr.create`: external, side-effecting
- `agent.code`: agentic, side-effecting
- `mw.approval.request`: human
- `mw.invocation.create`: control/external

Mode helps agents and runtimes reason about risk, observability, and approval policy.

## Capability naming

Initial recommendation: start concrete enough to avoid vague schemas, then introduce abstract aliases once patterns emerge.

Concrete/vendor-domain names are acceptable early:

```text
github.issue.read
github.pr.create
linear.issue.read
```

More abstract aliases may be introduced later:

```text
issue.read
pull_request.create
```

## Open questions

- Should `Capability` and `Provider` be first-class protocol artifact kinds in v0.1 or v0.2?
- How strict should capability input/output schemas be initially?
- How should capability versions be referenced from blueprints?
- Should capabilities be globally namespaced, package-scoped, or registry-scoped?
- How should provider error codes be standardized?
