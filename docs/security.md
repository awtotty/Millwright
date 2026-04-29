# Security and trust

`orc` blueprints may execute code, call external APIs, expose secrets, and delegate work to agents. Security must be explicit in the protocol.

## Permission categories

- filesystem read/write
- shell command execution
- network egress
- secret access
- repository mutation
- pull request creation/merge
- issue/comment writes
- package publishing
- deployment access
- data source access
- human approval requirements

## Blueprint permission request example

```yaml
permissions:
  filesystem:
    read: ["./"]
    write: ["./src", "./tests"]
  shell:
    allow:
      - npm
      - git
  network:
    allow:
      - api.github.com
  secrets:
    - GITHUB_TOKEN
```

## Factory policy example

```yaml
policy:
  deny:
    - shell.exec:rm
    - network:*
  allow:
    - network:api.github.com
  approval_required:
    - github.pr.merge
    - package.publish
```

## Trust model

Potential trust levels:

1. trusted local blueprint
2. third-party blueprint, reviewed/pinned
3. generated blueprint
4. remote blueprint loaded dynamically

Runtime behavior should vary by trust level: prompt, sandbox, deny, or allow.

## MVP recommendation

For v0.1:

- require explicit provider bindings
- print permission summary before first run
- support `--yes` for non-interactive runs
- keep secrets as references, not inline values
- store event logs without secret values
- default to local filesystem state

## Open questions

- Should permissions be enforced by runtime wrappers, OS sandboxing, containers, or all of the above?
- How should agent tool access be scoped independently from deterministic steps?
- Should blueprints be signed or checksummed?
