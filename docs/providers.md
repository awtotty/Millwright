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
    "provider": "claude-cli"
  },
  "github.pr.diff": {
    "provider": "gh-cli"
  }
}
```

This keeps blueprints portable while allowing factories to choose local CLIs, hosted APIs, SDK-backed implementations, or internal services.

## User-defined providers

Users and teams are expected to define their own providers.

Built-in providers are reference/default implementations, not the boundary of the ecosystem. Serious factories will often need providers for internal tools and services:

```text
acme-review-agent
acme-github-app
acme-deploy-platform
acme-code-search
acme-policy-approval
acme-artifact-store
```

SDKs should expose provider interfaces and registration APIs so users can implement providers outside the `orc` repository. Adding a provider should not require modifying the SDK.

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

Provider names should identify an implementation, not a capability:

```text
local-shell
claude-cli
gh-cli
pi-cli
gsd
internal-review-service
```

Capabilities should identify intent:

```text
shell.exec
agent.review
github.pr.diff
github.pr.review.create
```

## CLI-backed providers

CLI-backed providers are useful for local dogfooding and developer machines. Examples:

- `local-shell` invokes `sh -c`.
- `gh-cli` could invoke `gh` for GitHub operations.
- `claude-cli` could invoke Claude Code/Claude CLI for agent work.
- `pi-cli` could invoke pi for local coding-agent workflows.

CLI-backed providers should be explicit about:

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

## SDK/API-backed providers

SDK-backed providers use a language SDK or direct API client instead of shelling out. They are usually better for hosted systems and tests because they can expose typed configuration and more predictable error handling.

## Secrets and vars

Factory `vars` are non-secret operational configuration. The local shell provider exposes them as environment variables with an `ORC_VAR_` prefix.

Factory `secrets` describe secret bindings, but the reference local runner currently does not implement a full secret manager. Host systems and future providers should map secret references to their native secret mechanisms.

## Safety boundary

Providers are not assumed to be sandboxed.

If an agent provider can use shell tools, local credentials, or network access, it may be able to mutate external state unless the host environment prevents that. Prompt instructions are useful, but they are not a security boundary.

Blueprints and factories should make mutation explicit by using separate capabilities for read and write operations where possible:

```text
github.pr.diff          read
github.pr.review.create write
```

For local prototypes, clear prompt contracts may be acceptable. For production, use provider-level permissions, read-only credentials, containers, or host workflow controls.

## Initial built-in provider

The reference local runner currently includes these built-in providers:

```text
local-shell -> shell.exec
gh-cli      -> github.pr.list, github.pr.diff, github.pr.reviews.list, github.pr.review_candidate, github.pr.review.create
claude-cli  -> agent.review
```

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
ORC_RUN_DIR
ORC_STEP_DIR
ORC_VAR_<FACTORY_VAR_KEY>
```

For structured outputs, a shell step may set `with.output_file` to a JSON file path. Relative paths are resolved from `ORC_STEP_DIR`. The file must contain a JSON object, and its fields are merged into the step outputs alongside `stdout`, `stderr`, and `exit_code`.

Example:

```json
"with": {
  "command": "jq -n '{message: \"hello\"}' > \"$ORC_STEP_DIR/output.json\"",
  "output_file": "output.json"
}
```

`gh-cli` invokes the local `gh` command and uses the caller's normal GitHub CLI authentication. It supports read capabilities and `github.pr.review.create`. Use step-level `if` gates for dry-run/skip behavior.

`claude-cli` invokes the local Claude CLI for `agent.review`. By default it runs `claude -p <prompt>`. Provider config may set `command`, `args`, and `model`:

```json
"agent.review": {
  "provider": "claude-cli",
  "config": {
    "command": "claude",
    "args": ["-p"],
    "model": "claude-sonnet-4"
  }
}
```

If `args` contains `{prompt}`, that placeholder is replaced in place. Otherwise the generated prompt is appended to the configured args. It accepts a goal, context object, and skills. Skill entries may include `{ "file": "..." }` to include a local markdown skill file. It returns the review body as `outputs.body`.

Additional built-in providers should be added only when they clarify protocol boundaries or significantly improve dogfooding. Most provider growth should happen outside the core SDK through user-defined providers and provider packages.
