# Invocations

An invocation is a request to start a factory run.

`orc` uses invocations to unify manual runs, scheduled runs, webhook-triggered runs, queue-backed runs, and factory-to-factory composition without making a messaging system part of the core protocol.

## Core principle

```text
invocation + input payload -> factory run -> output payload + artifacts
```

Every run has:

- an invocation record
- a trigger describing why/how the invocation was created
- an input payload validated against the blueprint input schema
- run state, events, logs, step outputs, artifacts
- a final output payload, if successful

## Invocation shape

Conceptual shape:

```json
{
  "id": "inv_123",
  "factory": "issue-fixer",
  "priority": 50,
  "trigger": {
    "type": "manual",
    "source": "cli"
  },
  "input": {
    "issue_url": "https://github.com/acme/web/issues/42"
  },
  "metadata": {}
}
```

The exact persisted schema can evolve. The important protocol distinction is that `input` is the run payload and `trigger` is the cause/context.

An empty input payload is valid and expected to be common. If a blueprint omits `spec.input`, the runtime treats it as accepting `input: {}`.

## Trigger examples

Manual CLI invocation:

```json
{
  "trigger": {
    "type": "manual",
    "source": "cli"
  },
  "input": {
    "issue_url": "https://github.com/acme/web/issues/42"
  }
}
```

Scheduled/self-fetching invocation:

```json
{
  "trigger": {
    "type": "schedule",
    "source": "cron"
  },
  "input": {}
}
```

Webhook invocation:

```json
{
  "trigger": {
    "type": "webhook",
    "source": "github.issue.labeled"
  },
  "input": {
    "issue_url": "https://github.com/acme/web/issues/42"
  }
}
```

Factory-to-factory invocation:

```json
{
  "trigger": {
    "type": "factory",
    "source": "issue-triager"
  },
  "input": {
    "issue_url": "https://github.com/acme/web/issues/42",
    "priority": "high"
  }
}
```

## Not a messaging system

`orc` should avoid making message delivery, broker topology, subscriptions, routing, mailboxes, or actor identity core protocol concepts.

Queues and priorities may exist as factory/runtime implementation details, but the core model remains:

```text
create invocation -> run blueprint -> produce output/artifacts
```

## Factory composition

Factories compose through explicit invocations. A workflow step can use a capability such as `orc.invocation.create` to request another factory run.

```json
{
  "id": "request_review",
  "uses": "orc.invocation.create",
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

This keeps composition explicit and auditable.
