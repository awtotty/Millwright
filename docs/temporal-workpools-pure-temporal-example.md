# Pure Temporal example for always-on factory workpools

This shows what your v0.9-style setup looks like **without Millwright artifacts**, using Temporal directly as the orchestration/control layer.

## What this gives you

- multiple always-on workers
- per-factory task queues
- scheduled + webhook-triggered runs
- parallel continuous processing
- operational visibility in Temporal UI

## Conceptual topology

```text
                +---------------------------+
                |  Trigger/API service      |
                |  (webhook + run API)      |
                +-------------+-------------+
                              |
                              v
+--------------------+   +--------------------+   +--------------------+
| Temporal Schedule  |   | StartWorkflow API  |   | Event consumer      |
| (cron kickoff)     |   | (manual/program)   |   | (queue/webhook bus) |
+----------+---------+   +----------+---------+   +----------+---------+
           \_______________________|_________________________/
                                   v
                         +---------------------+
                         | Temporal cluster    |
                         | - workflows         |
                         | - activity retries  |
                         | - history/visibility|
                         +---+-------------+---+
                             |             |
                    task_queue=eng-planned | task_queue=sentry-critical
                             |             |
                    +--------v-----+ +-----v---------+
                    | Worker pool A| | Worker pool B |
                    | factory type | | factory type  |
                    +--------------+ +---------------+
```

## Minimal workflow shape (Go pseudo-code)

```go
type FactoryRunInput struct {
  FactoryName string
  Payload     map[string]any
}

func FactoryWorkflow(ctx workflow.Context, in FactoryRunInput) error {
  // 1) pick work item (ticket/event)
  // 2) claim/update state (e.g., set in progress)
  // 3) run implement/review loop
  // 4) open PR
  // 5) finalize status

  ao := workflow.ActivityOptions{
    StartToCloseTimeout: time.Hour,
    RetryPolicy: &temporal.RetryPolicy{
      MaximumAttempts: 3,
      InitialInterval: time.Second * 2,
    },
  }
  ctx = workflow.WithActivityOptions(ctx, ao)

  var item WorkItem
  if err := workflow.ExecuteActivity(ctx, PickWorkActivity, in).Get(ctx, &item); err != nil { return err }

  if err := workflow.ExecuteActivity(ctx, ClaimWorkActivity, item).Get(ctx, nil); err != nil { return err }

  // bounded review loop
  for i := 0; i < 3; i++ {
    var review ReviewResult
    if err := workflow.ExecuteActivity(ctx, ReviewActivity, item).Get(ctx, &review); err != nil { return err }
    if review.Verdict == "PASS" { break }
    if err := workflow.ExecuteActivity(ctx, AddressReviewActivity, review).Get(ctx, nil); err != nil { return err }
    if i == 2 { return fmt.Errorf("max review iterations exceeded") }
  }

  var prURL string
  if err := workflow.ExecuteActivity(ctx, OpenPRActivity, item).Get(ctx, &prURL); err != nil { return err }

  if err := workflow.ExecuteActivity(ctx, FinalizeActivity, FinalizeInput{Item: item, PRURL: prURL}).Get(ctx, nil); err != nil { return err }

  return nil
}
```

## Multi-factory queue model

- `factory.linear-planned-to-pr` -> `task_queue: factory-linear-planned-to-pr`
- `factory.sentry-critical-to-pr` -> `task_queue: factory-sentry-critical-to-pr`
- `factory.pr-review-sweep` -> `task_queue: factory-pr-review-sweep`

Run each worker pool independently, scale each by workload.

## Always-on operation pattern

1. **Schedules**: periodic poll workflows (e.g., every 2m)
2. **Webhook/API**: immediate run starts for external events
3. **Idempotency**: workflow ID strategy prevents duplicate work
4. **Backpressure**: worker concurrency + queue separation
5. **Recovery**: retries, DLQ-like handling in trigger layer, manual replay

## Bird’s-eye operations in pure Temporal

Use Temporal UI / metrics to monitor:

- open workflows by factory queue
- failures and retry storms
- workflow latency and throughput
- stuck activities
- worker health

## What you’d still need to build around Temporal

Even in pure Temporal, you need app-specific layers:

- trigger ingress service (webhook/event/cron control)
- factory registry/config store
- secret/config injection
- domain-specific activity implementations
- PR/ticket/review provider integrations

## Where Millwright would help (if used)

Compared to pure Temporal, Millwright adds:

- portable Blueprint/Factory contracts
- capability/provider indirection
- shared artifact/run conventions
- conformance-defined semantics across adapters

Pure Temporal is excellent for always-on orchestration; Millwright is useful when you also want portable, declarative, runtime-agnostic factory definitions.
