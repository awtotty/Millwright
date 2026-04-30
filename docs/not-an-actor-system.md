# Not a distributed actor system

`mw` may use queues, workers, and distributed execution in some runtimes, but the protocol should not become a distributed actor system.

## Difference in center of gravity

A distributed actor system is centered on live addressable processes sending messages to each other.

`mw` is centered on declarative software-production workflows being invoked, executed, audited, and composed.

```text
Actor system:
  actors + mailboxes + messages + supervision + live state

millwright:
  blueprints + factories + invocations + runs + artifacts + providers
```

## Actor-system model

Actor systems usually model the world as live entities:

```text
Actor A sends message to Actor B
Actor B mutates internal state
Actor B sends messages to Actor C
Actors supervise/restart each other
Actors may be long-lived
```

Core concerns include actor identity, mailboxes, message delivery, supervision trees, long-lived state, restart semantics, and location transparency.

## mw model

`mw` starts from a bounded run:

```text
Invocation arrives
  -> runtime creates run
  -> run executes blueprint workflow
  -> run produces output/artifacts/logs
  -> run completes or fails
```

A factory is not primarily a live object with arbitrary mutable memory. It is a configured executor for a blueprint.

## Guardrails

To avoid becoming a distributed actor system, `mw` should maintain these guardrails:

1. No implicit mailboxes in the core protocol.
2. No required always-on factory identity.
3. No default factory-to-factory message routing.
4. No hidden output subscriptions.
5. No central broker abstraction in v0.1.
6. Composition happens through explicit invocation steps.
7. Runs are bounded and auditable.
8. Factory state is configuration/runtime state, not arbitrary actor memory.

## Composition without messaging

Factories compose through explicit invocation.

```json
{
  "id": "request_review",
  "uses": "mw.invocation.create",
  "with": {
    "factory": "pr-reviewer",
    "input": {
      "pull_request_url": "${steps.open_pr.outputs.url}"
    }
  }
}
```

This can be implemented with a queue in a given runtime, but queueing is not the protocol's primary abstraction.
