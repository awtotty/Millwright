# Providers

Providers are concrete implementations of abstract capabilities.

A blueprint declares what it needs:

```json
"requires": {
  "capabilities": ["agent.review", "github.pr.diff"]
}
```

A factory binds those capabilities to providers in a specific environment:

```json
"providers": {
  "agent.review": {
    "provider": "acme-review-agent"
  },
  "github.pr.diff": {
    "provider": "acme-github-app"
  }
}
```

This keeps blueprints portable while allowing factories to choose local CLIs, hosted APIs, SDK-backed implementations, or internal services.

## User-defined providers

Users and teams are expected to define their own providers.

Built-in providers are intentionally minimal and are not the boundary of the ecosystem. Serious factories will often need providers for internal tools and services:

```text
acme-review-agent
acme-github-app
acme-deploy-platform
acme-code-search
acme-policy-approval
acme-artifact-store
```

SDKs should expose provider interfaces and registration APIs so users can implement providers outside the `mw` repository. Adding a provider should not require modifying the SDK.

Provider implementations may live in:

- application code
- separate packages/modules
- local CLI adapters
- host runtime adapters
- generated bootstrap code
- internal services

The protocol cares about the capability contract and factory binding, not the provider's implementation language or packaging.

## Provider contract

In the Go SDK, a provider implements:

```go
type Provider interface {
    Name() string
    Supports(capability string) bool
    Invoke(ctx ProviderContext, input map[string]interface{}) (ProviderResult, error)
}
```

`ProviderContext` includes the capability, step ID, run directories, factory vars, and the provider binding's `config` object for the capability being invoked. `ProviderResult` contains structured outputs, artifact references, and logs.

## Naming

Provider names identify an implementation, not a capability:

```text
local-shell
gh-cli
claude-cli
pi-cli
acme-review-agent
```

Provider names should be short, hyphenated, and implementation-specific. Avoid naming providers after capabilities.

Capability names use namespaced, operation-oriented names like `github.pr.list` or `agent.review`. See [capability-catalog.md](capability-catalog.md) for full naming conventions.

## CLI-loadable command providers

The CLI can load user-defined command providers from `kind: Provider` artifacts. By default, `mw run path/to/factory.mw.json` discovers Provider artifacts in `path/to/providers/` if that directory exists.

```text
factory-dir/
  review.factory.mw.json
  review.mw.json
  providers/
    acme-review.provider.mw.json
    acme-review-agent
```

Then this works without extra provider flags:

```bash
mw run ./factory-dir/review.factory.mw.json
```

Provider files and directories can also be supplied explicitly:

```bash
mw run \
  --provider ./providers/acme-review.provider.mw.json \
  --providers-dir ./more-providers \
  ./factory.mw.json
```

Factory-local providers are registered only when no provider with the same name was already registered. Explicit SDK/CLI provider registration can override them.

A minimal provider artifact:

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

### Relative command paths

When the command path contains a path separator (`/`), it is resolved relative to the provider artifact file. For example, if the provider file is at `providers/gh-cli.provider.mw.json` and the command is `"./gh-cli-provider.sh"`, the runner looks for `providers/gh-cli-provider.sh`.

When the command path has no separator (e.g. `"gh"`), it is resolved using the system `PATH`. This is useful for system-installed tools like `gh`, `git`, or `node`.

**Common pitfall:** a plain filename like `"my-script.sh"` will be resolved via PATH, not relative to the provider file. Use `"./my-script.sh"` for scripts in the same directory.

### Working directory

A provider artifact may set `spec.command.cwd` to control the working directory for command invocation:

```json
{
  "spec": {
    "command": {
      "command": "./review-agent",
      "cwd": "./repo"
    }
  }
}
```

Relative paths are resolved from the provider artifact file location. This is useful when a provider needs to run in a specific directory (such as a repository checkout).

### Environment variables

A provider artifact may set `spec.command.env` to pass environment variables to the command:

```json
{
  "spec": {
    "command": {
      "command": "./agent-wrapper",
      "env": {
        "AGENT_MODEL": "claude-sonnet-4",
        "LOG_LEVEL": "info"
      }
    }
  }
}
```

Environment variables from the provider artifact are appended to the process environment. Factory provider binding config may also set `env`, which overlays the artifact-level values.

When invoked, the runner sends a JSON request to the provider command on stdin:

```json
{
  "capability": "agent.review",
  "step_id": "draft_review",
  "run_dir": ".millwright/runs/...",
  "step_dir": ".millwright/runs/.../steps/draft_review",
  "provider_config": {},
  "factory_vars": {},
  "input": {}
}
```

The command writes a JSON provider result to stdout:

```json
{
  "outputs": {},
  "artifacts": {},
  "logs": ""
}
```

This keeps CLI provider extension language-neutral. Providers can be shell scripts, Go binaries, Node/Python/Rust programs, or wrappers around internal services. Non-zero exit status marks the provider invocation as failed; stderr is captured into provider logs.

If a command provider fails, times out, emits empty stdout, or emits invalid JSON, the runner includes the provider name and capability in the error. When a step directory is available, diagnostic `provider_stdout.txt` and `provider_stderr.txt` files are written for debugging.

## CLI-backed command providers

CLI-backed command providers are useful for local dogfooding and developer machines. Examples:

- `gh-cli` invokes `gh` for GitHub operations.
- `claude-cli` invokes Claude Code/Claude CLI for agent work.
- `pi-cli` could invoke pi for local coding-agent workflows.

CLI-backed command providers should be explicit about:

- required local binaries
- authentication source
- environment variables
- working directory behavior
- stdout/stderr handling
- whether they may mutate external state

## Provider config

Factory provider bindings may include provider-specific non-secret config:

```json
"providers": {
  "agent.review": {
    "provider": "acme-review-agent",
    "config": {
      "model": "review-large",
      "endpoint": "https://agents.internal.example"
    }
  }
}
```

When a step invokes `agent.review`, the runtime passes only that binding's `config` object to the provider as `ProviderContext.ProviderConfig`. Providers should not depend on seeing unrelated provider bindings.

Provider config is not a secret store. Secret material should use factory secret bindings and host/runtime secret mechanisms.

### Command provider config

For command providers, factory binding config supports these keys:

- `timeout_seconds`: overrides the provider artifact's default timeout for this capability invocation
- `cwd`: overrides the working directory for the command. Relative paths are resolved from the run directory.
- `env`: a string map of environment variables that overlay the provider artifact's `env` and the process environment

Example:

```json
"providers": {
  "agent.review": {
    "provider": "acme-review-agent",
    "config": {
      "timeout_seconds": 600,
      "cwd": "./repo",
      "env": {
        "AGENT_MODEL": "review-large"
      }
    }
  }
}
```

Priority order for environment variables: process environment < provider artifact `env` < factory config `env`.

Priority order for working directory: provider artifact `cwd` < factory config `cwd`.

## SDK/API-backed providers

SDK-backed providers use a language SDK or direct API client instead of shelling out. They are usually better for hosted systems and tests because they can expose typed configuration and more predictable error handling.

## Secrets and vars

Factory `vars` are non-secret operational configuration. The local shell provider exposes them as environment variables with an `MW_VAR_` prefix.

Factory `secrets` describe secret bindings, but Millwright does not implement a full secret manager. Runtime adapters, host systems, and providers should map secret references to their native secret mechanisms.

## Safety boundary

Providers are not assumed to be sandboxed.

If an agent provider can use shell tools, local credentials, or network access, it may be able to mutate external state unless the host environment prevents that. Prompt instructions are useful, but they are not a security boundary.

Blueprints and factories should make mutation explicit by using separate capabilities for read and write operations where possible:

```text
github.pr.diff          read
github.pr.review.create write
```

For local prototypes, clear prompt contracts may be acceptable. For production, use provider-level permissions, read-only credentials, containers, or host workflow controls.

## Built-in provider

The shared Go execution helpers currently include one built-in provider used by the Temporal adapter:

```text
local-shell -> shell.exec
```

GitHub and Claude providers live inside their example factory bundles as CLI-loadable command providers rather than SDK built-ins.

`local-shell` invokes `sh -c` with the step `with.command` string. It captures built-in outputs:

```json
{
  "stdout": "...",
  "stderr": "...",
  "exit_code": 0
}
```

It also exposes these environment variables:

```text
MW_RUN_DIR
MW_STEP_DIR
MW_VAR_<FACTORY_VAR_KEY>
```

For structured outputs, a shell step may set `with.output_file` to a JSON file path. Relative paths are resolved from `MW_STEP_DIR`. The file must contain a JSON object, and its fields are merged into the step outputs alongside `stdout`, `stderr`, and `exit_code`.

Example:

```json
"with": {
  "command": "jq -n '{message: \"hello\"}' > \"$MW_STEP_DIR/output.json\"",
  "output_file": "output.json"
}
```

Additional built-in providers should be added only when they clarify protocol boundaries or significantly improve dogfooding. Most provider growth should happen outside the core SDK through user-defined providers, command provider artifacts, and provider packages.
