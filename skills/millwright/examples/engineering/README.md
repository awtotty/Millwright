# Engineering factory reference

This is a description of the existing proven arrangement, not an installer or a
redistributable runnable snapshot. Its host-local scripts and credentials are
not included. Do not operate the live installation while testing this pack.

## Pattern

```text
cron → read-only discovery → durable delivery → locked, bounded job
                                                  ↓
                                         worker skill + harness
                                                  ↓
                                      verified handoff / quarantine
```

- **Build:** discovers exact Ready transitions in Linear. Rechecks eligibility
  under a ticket lock. Invokes the build skill in an isolated worktree. Validates,
  locally reviews, publishes through the authorized bot procedure, and hands off
  to review. Does not merge or mark tickets Done.
- **Review:** discovers eligible PR/re-review inputs. Pins the head, acquires PR
  and ticket locks, invokes a review-only skill, and publishes verified findings
  and a formal verdict when warranted. Does not implement fixes.
- **Repair:** discovers eligible current-head review feedback and required-CI
  failures. Reuses build behavior under shared locks and implementation slots;
  verifies re-review requests or a human handoff. Bounds repeated repair loops.

Linear/GitHub own workflow truth and human questions. Local queue, done and failed
records deduplicate delivery inputs; they are not a mirror of ticket/PR state.
Build transitions and PR heads/events identify new inputs, not arbitrary edits.

The current arrangement uses strict batches of two builds and two reviews, with
one repair at a time sharing two implementation slots with builds. Busy locks
retain work; execution failures quarantine rather than spin. Each agent job runs
in a systemd user cgroup with a 45-minute timeout, 6-GiB memory ceiling, no swap,
and a 256-task ceiling. These are reference settings, not default requirements or
proof that the host can sustain the sum of all maxima.

## What must be extracted before claiming reproduction

The live installation currently has host-specific dependencies:

- Repository, Python import paths, harness executable and service names.
- Linear team/state IDs, GitHub repository and bot identity.
- A Linear bridge in runtime state tied to installed Pi internals.
- A CI helper and tests outside the repository.
- Build/review skills linked to repository policy and reviewer-launch documents.
- A publication helper referenced from a temporary directory.
- Existing authentication, model settings, and historical operator approvals.

A runnable reference must gather reviewed source and tests into the factory
bundle, replace installation bindings, provide a durable approved publication
helper, revalidate the bridge, and check policy dependencies. Never copy auth
files, runtime queues/locks, completed markers, or historical approval as part of
replication. Specify an explicit model instead of inheriting an unverified default.

Use mocked external systems and temporary state to prove discovery, duplicate
protection, refreshed-delivery preservation, shared locks, limits, pause/resume,
failure quarantine and outcome verification before any schedule is activated.
An example README alone is not evidence that clean-host reproduction has passed.
