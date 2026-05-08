# Blueprints

A blueprint is the portable specification for a software factory workflow.

Blueprints answer: **what should happen?**

A blueprint should be reusable across local machines, CI, containers, cloud workers, and other runtime targets. Environment-specific bindings belong in factories.

## Canonical shape

Blueprints use the shared protocol envelope. The blueprint-specific body lives under `spec`.

```json
{
  "$schema": "https://millwright.run/schemas/v0.1/blueprint.schema.json",
  "millwright": "0.1",
  "kind": "Blueprint",
  "metadata": {
    "name": "issue-to-pr",
    "version": "0.1.0",
    "description": "Turn a GitHub issue into a tested pull request."
  },
  "spec": {
    "input": {},
    "requires": {},
    "permissions": {},
    "workflow": [],
    "output": {},
    "artifacts": {},
    "success": {}
  }
}
```

## `Blueprint.spec` v0.1

Recommended top-level fields inside `spec`:

```json
{
  "input": {},
  "requires": {
    "capabilities": []
  },
  "permissions": {},
  "workflow": [],
  "output": {},
  "artifacts": {},
  "success": {}
}
```

### Required fields

- `workflow`

### Optional fields

- `input`
- `requires`
- `permissions`
- `output`
- `artifacts`
- `success`

## Input

A blueprint declares the input payload schema for a run.

Every run starts from an invocation. An invocation supplies an input payload and records why/how the run started. The invocation may come from a CLI command, schedule, webhook, queue, or another factory, but the blueprint only cares about the normalized input payload.

```json
{
  "input": {
    "schema": {
      "type": "object",
      "properties": {
        "issue_url": {
          "type": "string",
          "description": "GitHub issue URL to fix."
        }
      },
      "required": ["issue_url"]
    }
  }
}
```

A self-fetching blueprint can declare an empty object payload:

```json
{
  "input": {
    "schema": {
      "type": "object",
      "properties": {},
      "additionalProperties": false
    }
  }
}
```

Initial recommendation: use JSON Schema-compatible input schemas. Keep invocation, queueing, and routing concerns out of the blueprint.

If `spec.input` is omitted, it defaults to an empty object input:

```json
{
  "input": {}
}
```

is interpreted as:

```json
{
  "input": {
    "schema": {
      "type": "object",
      "properties": {},
      "additionalProperties": false
    }
  }
}
```

## Required capabilities

`requires.capabilities` lists abstract operations the blueprint needs.

```json
{
  "requires": {
    "capabilities": [
      "github.issue.read",
      "git.checkout",
      "agent.code",
      "shell.exec",
      "github.pr.create"
    ]
  }
}
```

A runtime/factory must bind these capabilities to concrete providers before execution.

## Permissions

`permissions` declares access requested by the blueprint. The runtime/factory may allow, deny, narrow, or require approval.

```json
{
  "permissions": {
    "filesystem": {
      "read": ["./"],
      "write": ["./src", "./tests"]
    },
    "shell": {
      "allow": ["git", "npm"]
    },
    "network": {
      "allow": ["api.github.com"]
    },
    "secrets": ["GITHUB_TOKEN"]
  }
}
```

## Workflow

`workflow` is an array of steps. A normal execution step has an `id` and a `uses` capability. Basic control-flow steps can use `for_each` and `do` for sequential local expansion.

```json
{
  "workflow": [
    {
      "id": "test",
      "name": "Run tests",
      "uses": "shell.exec",
      "needs": ["implement_fix"],
      "with": {
        "command": "npm test"
      }
    }
  ]
}
```

### Step fields

Required for normal execution steps:

- `id`: unique step identifier within the blueprint
- `uses`: capability used by the step

Required for `for_each` control steps:

- `id`
- `for_each`
- `do`

Optional:

- `name`: human/agent readable label
- `description`: longer explanation
- `needs`: step dependencies
- `if`: conditional expression
- `with`: capability-specific input object
- `timeout`: portable timeout hint
- `retry`: portable retry policy
- `outputs`: legacy expected step output hints
- `contract`: typed step contract (`input.schema`, `output.schema`, optional `errors`)

### `for_each`

The v0.1 schema permits a minimal `for_each` shape for portable intent. Current execution semantics preserve sequential expansion/execution; future adapters may map this to host-native fan-out primitives once protocol concurrency semantics are explicit:

```json
{
  "id": "review_each_pr",
  "for_each": "${steps.find_prs.outputs.pull_requests}",
  "as": "pr",
  "do": [
    {
      "id": "write_review",
      "uses": "agent.review",
      "with": {
        "pull_request_url": "${pr.url}"
      }
    }
  ]
}
```

This is implemented in current execution semantics as sequential expansion/execution, with conformance fixtures covering baseline behavior.

## Dependency model

Accepted initial model:

- `workflow` is a list of steps.
- Each step may declare `needs`.
- If `needs` is omitted, the step depends on the previous step in list order.
- If `needs` is an empty array, the step has no dependencies and may run immediately.

This gives convenient sequential authoring while preserving explicit DAG support.

Example:

```json
{
  "workflow": [
    { "id": "a", "uses": "shell.exec" },
    { "id": "b", "uses": "shell.exec" },
    { "id": "c", "uses": "shell.exec", "needs": [] }
  ]
}
```

In this example:

- `b` depends on `a`
- `c` has no dependency and can run immediately

## Expressions

String expressions use `${...}` interpolation.

```json
{
  "with": {
    "url": "${input.issue_url}",
    "title": "Fix: ${steps.fetch_issue.outputs.issue.title}"
  }
}
```

Initial expression roots:

```text
input
trigger
steps
artifacts
factory
run
```

Expressions should be deterministic data lookups and simple transforms, not an arbitrary programming language.

## Agent steps

Agent steps are ordinary workflow steps whose `uses` capability is agentic, e.g. `agent.code` or `agent.review`.

```json
{
  "id": "implement_fix",
  "name": "Implement fix",
  "uses": "agent.code",
  "needs": ["fetch_issue"],
  "with": {
    "goal": "Fix the issue with the smallest correct change.",
    "context": [
      "${steps.fetch_issue.outputs.issue.title}",
      "${steps.fetch_issue.outputs.issue.body}"
    ],
    "constraints": [
      "Keep the diff focused.",
      "Add or update tests when practical.",
      "Do not perform unrelated refactors."
    ],
    "expected_outputs": {
      "summary": "string",
      "patch": "git.patch"
    },
    "budget": {
      "max_minutes": 20
    }
  }
}
```

Agent steps should be bounded by goal, context, constraints, allowed tools/permissions, expected outputs, budget, and evaluation criteria.

## Typed step contracts

Typed step contracts are a core reliability surface.

At minimum, a step contract includes:

- expected input shape passed in `with`
- expected output shape produced under `steps.<id>.outputs`
- expected failure/error categories when contract is violated
- optional artifact expectations when outputs are large

Step contracts can be declared directly on steps via `contract`:

```json
{
  "id": "open_pr",
  "uses": "shell.exec",
  "with": {
    "command": "gh pr create ..."
  },
  "contract": {
    "input": {
      "schema": {
        "type": "object",
        "required": ["command"]
      }
    },
    "output": {
      "schema": {
        "type": "object",
        "required": ["url"],
        "properties": {
          "url": { "type": "string" }
        }
      }
    },
    "errors": [
      { "code": "GITHUB_PR_CREATE_FAILED" },
      { "code": "STEP_OUTPUT_CONTRACT_VIOLATION" }
    ]
  }
}
```

Today this is enforced through schema + lint + conformance + bundle testing patterns. Roadmap v0.7 hardens strict runtime validation of typed step contracts.

## Cleanup/finalization robustness pattern

When workflows create temporary resources (for example git worktrees), include explicit cleanup steps and ensure they are always reached in your execution design.

Pattern sketch:

```json
[
  {
    "id": "prepare_workspace",
    "uses": "shell.exec",
    "with": { "command": "git worktree add /tmp/wt main" }
  },
  {
    "id": "main_work",
    "needs": ["prepare_workspace"],
    "uses": "agent.code",
    "with": { "context": { "repo_path": "/tmp/wt" } }
  },
  {
    "id": "cleanup_workspace",
    "needs": ["main_work"],
    "uses": "shell.exec",
    "with": { "command": "git worktree remove --force /tmp/wt" }
  }
]
```

Until first-class finalization semantics are added, this explicit cleanup-step pattern is the canonical approach. Lint warns when `git worktree add` appears without a matching `git worktree remove` command (`WORKTREE_WITHOUT_CLEANUP`).

## Output

A blueprint declares the structured output payload produced by a successful run.

Input and output are intentionally symmetric: input is the structured payload supplied to a run; output is the structured payload returned by a run. This makes factories easier to compose, because one factory's output can be transformed into another factory's input.

```json
{
  "output": {
    "schema": {
      "type": "object",
      "properties": {
        "pull_request_url": { "type": "string" },
        "summary": { "type": "string" }
      },
      "required": ["pull_request_url"]
    },
    "values": {
      "pull_request_url": "${steps.open_pr.outputs.url}",
      "summary": "${steps.implement_fix.outputs.summary}"
    }
  }
}
```

A blueprint should have one run output object. Step outputs remain available under `steps.<step_id>.outputs`, but they are intermediate execution data. Durable files/blobs should be modeled as artifacts.

If `spec.output` is omitted, it defaults to an empty object output:

```json
{
  "output": {}
}
```

is interpreted as:

```json
{
  "output": {
    "schema": {
      "type": "object",
      "properties": {},
      "additionalProperties": false
    },
    "values": {}
  }
}
```

This makes empty-input and empty-output factories first-class. A self-fetching factory can run from `input: {}`; a side-effect or artifact-producing factory can complete with `output: {}`.

## Artifacts

Artifacts are durable files, blobs, or external resources produced by the run. They are related to, but distinct from, the run output object.

```json
{
  "artifacts": {
    "patch": {
      "type": "git.patch",
      "path": "${steps.implement_fix.outputs.patch_path}"
    },
    "test_results": {
      "type": "junit",
      "path": "${steps.test.outputs.junit_path}"
    }
  }
}
```

## Factory composition

Factories should compose through explicit invocation, not hidden output routing. A workflow can request another factory run using a capability such as `mw.invocation.create`.

```json
{
  "id": "request_review",
  "uses": "mw.invocation.create",
  "with": {
    "factory": "pr-reviewer",
    "priority": 70,
    "input": {
      "pull_request_url": "${steps.open_pr.outputs.url}",
      "summary": "${steps.implement_fix.outputs.summary}"
    }
  }
}
```

This keeps composition explicit while making it natural to map a run output object into another run input object.

## Success criteria

`success` defines portable completion expectations.

```json
{
  "success": {
    "requires": [
      "test",
      "open_pr"
    ],
    "criteria": [
      "Tests pass.",
      "A pull request is opened."
    ]
  }
}
```

## Complete canonical example

```json
{
  "$schema": "https://millwright.run/schemas/v0.1/blueprint.schema.json",
  "millwright": "0.1",
  "kind": "Blueprint",
  "metadata": {
    "name": "issue-to-pr",
    "version": "0.1.0",
    "description": "Turn a GitHub issue into a tested pull request."
  },
  "spec": {
    "input": {
      "schema": {
        "type": "object",
        "properties": {
          "issue_url": {
            "type": "string",
            "description": "GitHub issue URL to fix."
          }
        },
        "required": ["issue_url"]
      }
    }
    "requires": {
      "capabilities": [
        "github.issue.read",
        "git.checkout",
        "agent.code",
        "shell.exec",
        "git.commit",
        "github.pr.create"
      ]
    },
    "permissions": {
      "filesystem": {
        "read": ["./"],
        "write": ["./"]
      },
      "shell": {
        "allow": ["git", "npm"]
      },
      "network": {
        "allow": ["api.github.com"]
      },
      "secrets": ["GITHUB_TOKEN"]
    },
    "workflow": [
      {
        "id": "fetch_issue",
        "name": "Fetch GitHub issue",
        "uses": "github.issue.read",
        "with": {
          "url": "${input.issue_url}"
        }
      },
      {
        "id": "checkout_branch",
        "name": "Create working branch",
        "uses": "git.checkout",
        "with": {
          "branch": "millwright/fix-${steps.fetch_issue.outputs.issue.number}",
          "create": true
        }
      },
      {
        "id": "implement_fix",
        "name": "Implement fix",
        "uses": "agent.code",
        "with": {
          "goal": "Fix the GitHub issue with the smallest correct change.",
          "context": [
            "${steps.fetch_issue.outputs.issue.title}",
            "${steps.fetch_issue.outputs.issue.body}"
          ],
          "constraints": [
            "Keep the diff focused.",
            "Add or update tests when practical.",
            "Do not perform unrelated refactors."
          ],
          "expected_outputs": {
            "summary": "string",
            "patch": "git.patch"
          }
        }
      },
      {
        "id": "test",
        "name": "Run tests",
        "uses": "shell.exec",
        "with": {
          "command": "npm test"
        }
      },
      {
        "id": "commit",
        "name": "Commit changes",
        "uses": "git.commit",
        "with": {
          "message": "Fix issue ${steps.fetch_issue.outputs.issue.number}: ${steps.fetch_issue.outputs.issue.title}"
        }
      },
      {
        "id": "open_pr",
        "name": "Open pull request",
        "uses": "github.pr.create",
        "with": {
          "title": "Fix: ${steps.fetch_issue.outputs.issue.title}",
          "body": "Implements ${input.issue_url}.\n\nAgent summary:\n${steps.implement_fix.outputs.summary}"
        }
      }
    ],
    "output": {
      "schema": {
        "type": "object",
        "properties": {
          "pull_request_url": { "type": "string" }
        },
        "required": ["pull_request_url"]
      },
      "values": {
        "pull_request_url": "${steps.open_pr.outputs.url}"
      }
    },
    "success": {
      "requires": ["test", "open_pr"],
      "criteria": [
        "Tests pass.",
        "A pull request is opened."
      ]
    }
  }
}
```

## Open questions

- Should `input.schema` and `output.schema` use full JSON Schema immediately?
- Should `needs` omission imply previous-step dependency, or should dependencies always be explicit?
- Should control primitives such as approvals use `uses: mw.approval` or a separate step kind?
- How much expression logic is allowed before expressions become a programming language?
