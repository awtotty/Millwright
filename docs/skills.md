# Skills

Skills are reusable agent instructions, procedures, context packs, tool-use patterns, and evaluation guidance that help an agent perform a task well.

Effective software factories depend on high-quality skills. A blueprint can define the workflow shape, but agent steps also need the right task-specific operating knowledge.

## Core idea

```text
Capability = what operation is needed
Provider   = who/how performs it
Skill      = task-specific procedure/context the agent should apply
```

Example:

```text
agent.review
  skills:
    - code-review
    - security-review
    - test-coverage-review
```

The capability says the step needs an agent to review code. The skills say what kind of review discipline the agent should use.

## Design principle

Agent capabilities may declare skill requirements. Blueprints should reference skills by portable intent/name. Factories and providers resolve those skills to concrete provider-native implementations.

A blueprint should not need to know whether `code-review` is implemented as:

- a Claude Code skill
- a pi skill
- a GSD command/subagent workflow
- a local markdown instruction file
- a hosted internal agent profile
- an injected prompt section

## Skill references in agent steps

Near-term blueprints can include skills inside agent capability inputs:

```json
{
  "id": "review",
  "uses": "agent.review",
  "with": {
    "goal": "Review this pull request for correctness, maintainability, and tests.",
    "skills": [
      "code-review",
      "test-coverage-review"
    ],
    "context": {
      "repository": "${input.repository}",
      "pr_number": "${steps.latest_pr.outputs.number}",
      "diff": "${steps.diff.outputs.diff}"
    }
  }
}
```

A richer form can carry versioning and requirement hints:

```json
"skills": [
  {
    "ref": "code-review",
    "version": "0.1.0",
    "required": true
  },
  {
    "ref": "security-review",
    "version": "0.1.0",
    "required": false
  }
]
```

The exact schema can stay provider-defined until agent capabilities are formalized.

## Factory/provider resolution

Factories bind capabilities to providers. They may also eventually bind portable skill references to provider-specific skill implementations.

Possible future factory shape:

```json
{
  "spec": {
    "providers": {
      "agent.review": {
        "provider": "claude-code"
      }
    },
    "skills": {
      "code-review": {
        "provider": "claude-code",
        "ref": ".claude/skills/code-review"
      },
      "test-coverage-review": {
        "provider": "claude-code",
        "ref": "./skills/test-coverage-review.md"
      }
    }
  }
}
```

This is not part of the v0.1 schema yet. For now, providers may accept skill refs in `with.skills` and resolve them using provider config, factory vars, conventional local files, or provider-native discovery.

## Future Skill artifact

A future protocol object may make skills portable artifacts:

```json
{
  "$schema": "https://millwright.run/schemas/v0.1/skill.schema.json",
  "millwright": "0.1",
  "kind": "Skill",
  "metadata": {
    "name": "code-review",
    "version": "0.1.0",
    "description": "Review code changes for correctness, maintainability, tests, and security issues."
  },
  "spec": {
    "applies_to": ["agent.review"],
    "instructions": "...",
    "inputs": {
      "schema": {}
    },
    "outputs": {
      "schema": {}
    },
    "tools": {
      "allow": ["fs.read", "git.diff", "grep"]
    },
    "evaluation": {
      "criteria": []
    }
  }
}
```

A `Skill` artifact could support packaging, validation, discovery, reuse, and provider adaptation. It should only become a formal schema after enough real agent providers exist to reveal common needs.

## What skills are not

Skills are not workflow steps by themselves.

A workflow step says something should happen:

```text
review this PR
implement this fix
write tests
```

A skill says how an agent should approach that work:

```text
use this review rubric
follow this testing discipline
apply this framework migration procedure
use this security checklist
```

Skills also are not a security boundary. A skill can tell an agent not to mutate external state, but provider permissions, credentials, sandboxes, and host controls must enforce hard boundaries.

## Relationship to providers

Provider-native skill systems should be preserved where possible.

Examples:

- Claude Code provider maps skill refs to Claude skills or command instructions.
- pi provider maps skill refs to pi skills or prompt templates.
- GSD provider maps skill refs to GSD commands, subagents, or `.planning/` procedures.
- Internal hosted provider maps skill refs to stored agent profiles.

The `mw` blueprint should express skill intent. The factory/provider should decide how to realize that intent.

## Open questions

- Should skill refs be simple strings, objects, or both?
- Should skill bindings live in `Factory.spec.skills`, provider config, or a separate artifact?
- When should `kind: Skill` become part of the canonical schema set?
- How should skill version constraints work?
- How should providers report unsupported or partially supported skills?
- Should skills declare required tools/capabilities, or should that remain in the agent capability contract?
