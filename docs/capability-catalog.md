# Capability catalog

This catalog sketches candidate capability contracts. It is not a normative schema yet. The goal is to make common software-factory operations easier to express than large shell scripts while preserving provider portability.

Machine-readable starter contracts for agent/runtime consumption live at:

- `protocol/contracts/capabilities.json`

Capabilities describe intent. Providers implement them.

## Contract maturity levels

Use this shorthand when evolving capability contracts:

- **draft**: shape is illustrative; high drift risk.
- **stable**: shape used in dogfood bundles with lint/conformance coverage.
- **strict (target)**: input/output/error contracts are enforced in runtime checks and scenario tests.

```text
Blueprint step uses capability -> Factory binds capability to provider -> Runtime invokes provider
```

## Naming conventions

Use namespaced, operation-oriented capability names:

```text
<domain>.<resource>.<operation>
```

- **Domain**: the system or scope providing the capability (`github`, `agent`, `shell`, `mw`, `git`, `fs`, `db`, `slack`)
- **Resource**: the primary noun the capability operates on (`pr`, `issue`, `comment`, `review`)
- **Operation**: the action being performed (`list`, `get`, `create`, `diff`, `exec`)

Examples:

```text
github.pr.list
shell.exec
agent.review
agent.code
fs.read
fs.write
```

### Namespacing rules

- One or two levels are acceptable for generic or built-in capabilities: `shell.exec`, `agent.review`
- Three levels are typical for domain-specific capabilities: `github.pr.list`, `github.pr.diff`
- Avoid four or more levels — if you need them, consider whether a domain-specific capability can collapse the nesting: `github.pr.review_candidate` instead of `github.pr.review.candidate`
- Use `mw.` as the domain for protocol-level capabilities: `mw.invocation.create`

### Operation naming

- Use lowercase, dot-separated names
- Prefer concrete verbs: `list`, `get`, `create`, `diff`, `review`
- Separate read and write operations so side effects are explicit: `github.pr.diff` (read) vs `github.pr.review.create` (write)
- Domain-specific composite operations are acceptable when they prevent complex control flow in blueprints: `github.pr.review_candidate`

### Provider naming

Provider names identify an implementation, not a capability:

```text
local-shell
gh-cli
claude-cli
pi-cli
acme-review-agent
```

Provider names should be short, hyphenated, and implementation-specific. Avoid naming providers after capabilities.

### Capability aliases and portability

Concrete/vendor-domain names are acceptable early:

```text
github.issue.read
github.pr.create
linear.issue.read
```

More abstract aliases may be introduced later as cross-provider conventions emerge:

```text
issue.read
pull_request.create
```

## Dogfood reliability contracts (v0.5 starter)

These contracts are intentionally explicit so agents can generate reliable first-pass artifacts.

### `github.pr.review_candidate_for_reviewer`

Purpose: return all open PR candidates in a repository not yet reviewed by a specific reviewer.

Required input:

```json
{
  "repository": "OWNER/REPO",
  "reviewer": "username"
}
```

Optional input:

- `state` (default `open`)
- `limit` (default `30`)
- `max_diff_bytes` (default implementation-defined; use to bound token/argument size)

Output shape:

```json
{
  "found": true,
  "status": "review_candidates_found",
  "candidate_count": 2,
  "candidates": [
    {
      "repository": "OWNER/REPO",
      "reviewer": "username",
      "pr_number": 123,
      "pr_url": "https://...",
      "pr_title": "...",
      "pr_author": "...",
      "diff": "..."
    }
  ]
}
```

### `sentry.issue.critical.list`

Purpose: list production critical/fatal issues and map them to known repos.

Required input:

```json
{
  "organization": "org",
  "targets": [{ "repo": "fml-inc/fml", "project": "fml" }]
}
```

Optional input:

- `max_issues` (default `10`)

Output shape:

```json
{
  "organization": "org",
  "count": 1,
  "issues": [
    {
      "id": "...",
      "title": "...",
      "project": "fml",
      "severity": "critical",
      "environment": "production",
      "url": "...",
      "repo": "fml-inc/fml"
    }
  ],
  "issues_json": "[...]"
}
```

### `agent.review`

Purpose: produce a review/plan body from provided context.

Required output fields:

```json
{
  "body": "...",
  "summary": "...",
  "exit_code": 0
}
```

Guidance:

- Keep large context fields bounded before invocation (`diff`, `issues_json`).
- Treat as read-only reasoning capability unless explicitly paired with write capabilities.

## GitHub PR capabilities

### `github.pr.list`

List pull requests in a repository.

Side effects: none.

Input sketch:

```json
{
  "repository": "OWNER/REPO",
  "state": "open",
  "limit": 1
}
```

Output sketch:

```json
{
  "pull_requests": [
    {
      "number": 123,
      "url": "https://github.com/OWNER/REPO/pull/123",
      "title": "Add feature",
      "author": "octocat",
      "state": "open"
    }
  ]
}
```

Provider candidates:

- `gh-cli`
- GitHub REST API provider
- GitHub GraphQL API provider

### `github.pr.get`

Fetch one pull request by number.

Side effects: none.

Input sketch:

```json
{
  "repository": "OWNER/REPO",
  "number": 123
}
```

Output sketch:

```json
{
  "number": 123,
  "url": "https://github.com/OWNER/REPO/pull/123",
  "title": "Add feature",
  "author": "octocat",
  "state": "open",
  "base_ref": "main",
  "head_ref": "feature"
}
```

### `github.pr.diff`

Fetch the diff for a pull request.

Side effects: none.

Input sketch:

```json
{
  "repository": "OWNER/REPO",
  "number": 123
}
```

Output sketch:

```json
{
  "diff": "diff --git ..."
}
```

Future providers may also emit the diff as an artifact for large PRs.

### `github.pr.reviews.list`

List existing reviews for a pull request.

Side effects: none.

Input sketch:

```json
{
  "repository": "OWNER/REPO",
  "number": 123
}
```

Output sketch:

```json
{
  "reviews": [
    {
      "id": 1,
      "author": "octocat",
      "state": "COMMENTED",
      "submitted_at": "2026-04-29T00:00:00Z"
    }
  ],
  "count": 1
}
```

### `github.pr.review_candidate`

Find the latest pull request that should be reviewed by this factory and return a stable candidate shape.

This is a domain-specific convenience capability that keeps common PR-review branching out of generic workflow control flow.

Side effects: none.

Input sketch:

```json
{
  "repository": "OWNER/REPO",
  "state": "open"
}
```

Output when no review should be drafted:

```json
{
  "found": false,
  "status": "no_open_prs",
  "skip_reason": "no open PRs",
  "repository": "OWNER/REPO",
  "reviews_count": 0,
  "diff": ""
}
```

or:

```json
{
  "found": false,
  "status": "already_reviewed",
  "skip_reason": "PR already has 1 review(s)",
  "repository": "OWNER/REPO",
  "pr_number": 123,
  "pr_url": "https://github.com/OWNER/REPO/pull/123",
  "pr_title": "Add feature",
  "pr_author": "octocat",
  "reviews_count": 1,
  "diff": ""
}
```

Output when a review should be drafted:

```json
{
  "found": true,
  "status": "review_candidate_found",
  "skip_reason": "",
  "repository": "OWNER/REPO",
  "pr_number": 123,
  "pr_url": "https://github.com/OWNER/REPO/pull/123",
  "pr_title": "Add feature",
  "pr_author": "octocat",
  "reviews_count": 0,
  "diff": "diff --git ..."
}
```

Provider candidates:

- `gh-cli`
- GitHub REST API provider
- GitHub GraphQL API provider

### `github.pr.review.create`

Create a pull request review.

Side effects: writes to GitHub.

Input sketch:

```json
{
  "repository": "OWNER/REPO",
  "number": 123,
  "event": "COMMENT",
  "body": "Review body"
}
```

Output sketch:

```json
{
  "posted": true,
  "url": "https://github.com/OWNER/REPO/pull/123#pullrequestreview-..."
}
```

Provider candidates:

- `gh-cli`
- GitHub REST API provider

Use step-level `if` gates for dry-run/skip behavior so review creation is not invoked unless posting is intended.

Safety notes:

- This is a write capability.
- Blueprints should keep review drafting separate from review posting when possible.
- Factories should bind this only when posting is intended.

### `github.comment.create`

Create a generic GitHub issue/PR comment.

Side effects: writes to GitHub.

Input sketch:

```json
{
  "repository": "OWNER/REPO",
  "issue_number": 123,
  "body": "Comment body"
}
```

Output sketch:

```json
{
  "posted": true,
  "url": "https://github.com/OWNER/REPO/issues/123#issuecomment-..."
}
```

## Agent capabilities

### `agent.review`

Ask an agent to review code, a diff, a PR, or an artifact and produce review output.

Side effects: none by default. Providers should not mutate external systems unless the capability explicitly allows it.

Input sketch:

```json
{
  "goal": "Review this pull request.",
  "skills": ["pr-review-draft"],
  "context": {
    "repository": "OWNER/REPO",
    "pr_number": 123,
    "pr_url": "https://github.com/OWNER/REPO/pull/123",
    "diff": "diff --git ..."
  },
  "output_schema": {
    "type": "object",
    "properties": {
      "body": { "type": "string" }
    },
    "required": ["body"]
  }
}
```

Output sketch:

```json
{
  "body": "Review body",
  "summary": "Short summary",
  "findings_count": 2
}
```

Provider candidates:

- `claude-cli`
- `pi-cli`
- `gsd`
- hosted internal review agent

Skill notes:

- Skills should express review discipline, rubrics, and constraints.
- Providers resolve skill refs to provider-native implementations.
- Prompt instructions are not a security boundary.

### `agent.code`

Ask an agent to make bounded code changes in a workspace.

Side effects: may mutate a workspace. External side effects should still be explicit and controlled by provider policy.

Input sketch:

```json
{
  "goal": "Fix issue #123.",
  "skills": ["bug-fix", "test-generation"],
  "workspace": {
    "path": "./repo"
  },
  "constraints": [
    "Keep the change minimal.",
    "Run tests before finishing."
  ]
}
```

Output sketch:

```json
{
  "summary": "Implemented fix and added tests.",
  "changed_files": ["src/app.ts", "src/app.test.ts"],
  "tests": {
    "passed": true,
    "summary": "npm test passed"
  }
}
```

Provider candidates:

- `pi-cli`
- `claude-code`
- `gsd`
- internal coding agent

## Candidate PR review blueprint shape

A future provider-based PR review blueprint could look like:

```json
[
  {
    "id": "latest_pr",
    "uses": "github.pr.list",
    "with": {
      "repository": "${input.repository}",
      "state": "open",
      "limit": 1
    }
  },
  {
    "id": "reviews",
    "uses": "github.pr.reviews.list",
    "with": {
      "repository": "${input.repository}",
      "number": "${steps.latest_pr.outputs.pull_requests.0.number}"
    }
  },
  {
    "id": "diff",
    "uses": "github.pr.diff",
    "with": {
      "repository": "${input.repository}",
      "number": "${steps.latest_pr.outputs.pull_requests.0.number}"
    }
  },
  {
    "id": "review",
    "uses": "agent.review",
    "with": {
      "skills": ["pr-review-draft"],
      "context": {
        "repository": "${input.repository}",
        "diff": "${steps.diff.outputs.diff}"
      }
    }
  }
]
```

This is illustrative only. It exposes likely needs that are not yet implemented, such as array indexing in expressions and conditional skipping.

## Capability risk metadata direction

The machine-readable contract file includes a starter `risk` field (`read` or `write`) so lint/adapters can reason about safety semantics without only relying on naming heuristics.

## Open questions

- Should capabilities be formal `kind: Capability` artifacts or documented built-ins first?
- How should capability versions be expressed?
- Should each capability define input/output JSON Schemas?
- How should large outputs move from inline output to artifacts?
- How should write capabilities declare permissions and safety requirements?
- How should providers report partial capability support?
