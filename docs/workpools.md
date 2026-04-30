# Workpools

A workpool is an operational grouping of workers/factories used for scheduling, capacity, scaling, isolation, and execution.

Workpools are important for implementations of `mw`, but they are not part of the initial `Blueprint` protocol.

## Core distinction

```text
Blueprint = workflow contract
Factory   = configured executor
Workpool  = operational execution/scheduling infrastructure
```

A blueprint should not know about workpools. A factory may eventually include runtime hints that mention a pool, but this is an operational concern.

## What workpools manage

- worker lifecycle
- capacity
- scaling
- scheduling
- queue implementation
- concurrency
- isolation
- runtime placement
- resource limits

These concerns vary across local execution, CI, Docker, Kubernetes, and cloud worker systems.

## Possible CLI/SDK shape

```bash
mw pool create coding-agents
mw worker start --pool coding-agents
mw invoke issue-fixer --pool coding-agents
mw pool status coding-agents
```

## Possible future protocol object

If workpools become portable enough to standardize, they may become a separate protocol object:

```json
{
  "millwright": "0.1",
  "kind": "Workpool",
  "metadata": {
    "name": "coding-agents"
  },
  "spec": {
    "runtime": {
      "target": "kubernetes"
    },
    "capacity": {
      "max_workers": 10
    },
    "accepts": {
      "factories": ["issue-fixer", "pr-reviewer"]
    },
    "scheduling": {
      "strategy": "priority_then_created_at"
    }
  }
}
```

This is not part of v0.1.

## Recommendation for v0.1

Keep workpools in the runtime/bootstrapper/CLI layer. Focus the protocol on:

- blueprints
- factories
- invocations
- runs
- capabilities
- providers
- artifacts
