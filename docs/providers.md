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

## Provider contract

In the Go SDK, a provider implements:

```go
type Provider interface {
    Name() string
    Supports(capability string) bool
    Invoke(ctx ProviderContext, input map[string]interface{}) (ProviderResult, error)
}
```

`ProviderContext` includes the capability, step ID, run directories, and factory vars. `ProviderResult` contains structured outputs, artifact references, and logs.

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

`gh-cli` invokes the local `gh` command and uses the caller's normal GitHub CLI authentication. It supports read capabilities and `github.pr.review.create`. Review creation accepts optional `enabled` and `candidate_found` inputs so factories can wire dry-run/skip behavior without invoking `gh`.

`claude-cli` invokes `claude -p` for `agent.review`. It accepts a goal, context object, optional `enabled` boolean, and skills. If `enabled` is false, it returns a skipped result without invoking Claude. Skill entries may include `{ "file": "..." }` to include a local markdown skill file. It returns the review body as `outputs.body`.

Additional providers should be added only when they clarify protocol boundaries or significantly improve dogfooding.
