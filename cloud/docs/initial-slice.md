# Initial slice: observe the existing factory

Status: original plan, grounded in read-only host inspection. The initial
implementation now uses the Pi SDK for the agent loop and supported subscription
authentication, with AI SDK UI streaming. This supersedes the model-provider
adapter proposal below. See [local setup](local-app.md) for actual behavior and
limitations. A live model/tool turn passed; browser validation remains pending.

## Goal and boundary

Open a simple web interface, see how the existing build/review/repair factory is
configured and operating, and ask an observational control-plane agent questions
about that same machinery.

**Visualize the factory, not the external work it edits.** No Needs Human inbox,
ticket board, PR-status dashboard, or replicated Linear/GitHub workflow state.
External links may identify execution inputs; they are not business-state models.

This phase does not change the running factory, replace cron, launch worker jobs,
edit skills, deploy changes, or introduce connection provisioning.

## What exists

Inspected on 2026-11-23 (a snapshot, not a live status assertion):

| Worker | User crontab schedule | Skill |
|---|---|---|
| Review | `*/5 * * * *` | `/fml-review` |
| Build | `2-59/5 * * * *` | `/fml-build` |
| Repair | `4-59/5 * * * *` | `/fml-build` |

Host-local sources:

- Entry points: `~/.local/bin/fml-{build,review,repair}-cron` (Python).
- Skill files: `~/programs/fml/.agents/skills/fml-{build,review}/SKILL.md`.
- Execution bookkeeping: `~/.local/state/fml-{build,review,repair}-cron/`.
- Helpers: build state's `linear.mjs` and `~/.local/bin/fml_ci.py`.
- GitHub access uses `gh`; Linear discovery uses an MCP adapter pinned to Pi
  1.5.2 internals and existing user-level OAuth configuration.
- Worker agents invoke Pi through `systemd-run --user`.

Execution behavior worth representing:

- Build and repair share two implementation slots. Review permits batches of two;
  repair's drainer processes one entry at a time.
- Per-ticket and PR locks prevent conflicting execution.
- Each agent service has a 6 GiB memory limit, no swap, 256 tasks, and a 45-minute
  deadline. These are factory execution limits, not Millwright defaults.
- Each worker has a `paused` marker. Build pause also prevents new repairs.
- Repair's `ci-enabled` marker independently controls its CI trigger.
- Queues, completion markers, quarantined inputs, checkpoints, and logs already
  exist. Their formats differ by worker; they are not a universal run ledger.

At inspection, schedules were installed, no pause markers were present, CI repair
was enabled, queues were empty, and no matching agent services were listed.
That does not establish that future polls or external connections are healthy.

## Important observation limits

- Queue entries can include in-flight work. Queue length is not a waiting count.
- Lock-file existence does not mean the lock is held. Do not acquire worker locks
  merely to inspect them.
- Repair reuses `fml-build-<ticket>` service names. Service names alone cannot
  reliably distinguish builds from repairs; report ambiguous attribution.
- Review completion-marker mtime represents a trigger timestamp, not completion.
- A zero-exit drainer may skip stale work. Marker outcomes are worker reports or
  verified handoffs, not proof that the external business goal is complete.
- Services use `--collect`; systemd is not a durable historical run ledger.
- Log mtime is not a successful poll heartbeat. Discovery checkpoint availability
  differs across workers. Last successful poll can be unknown.
- Scripts run from a mutable checkout and host-local paths, not one pinned
  deployment. Show observed file fingerprints and checkout revision, not a
  fabricated deployed-version identifier.
- Installed connection configuration is not verified connectivity. Do not read
  credentials or call external APIs just to draw a green connection indicator.

## Architecture recommendation

Start single-operator and local-first:

```text
Browser: overview + chat
             |
     Millwright web backend
             |
   read-only host observation interface
             |
  crontab / approved files / systemd metadata

Existing cron → scripts → Pi jobs remains unchanged
```

Initially co-locate the backend and host observer on this machine; bind to
loopback. Remote operator access should use an authenticated tunnel. Do not expose
an unauthenticated listener or provide browser access to arbitrary host files.
No server needs to be provisioned per factory. Factory identity and execution
host identity remain separate even when there is only one of each.

Proposed stack: TypeScript web backend and React UI in one application, with a
small host-observation module. Use fixed subprocess argument arrays for read-only
host commands; never import/execute the cron scripts to inspect them. This avoids
an extra service, Python daemon, or transport protocol for the first slice.

The internal host interface is the seam, not a new workflow framework. If a hosted
web product is needed later, move observation behind an authenticated outbound
host connection. The frontend/API may be serverless; persistent agent execution
and host observation still need an execution environment. Do not implement this
remote transport or shared-host multi-tenancy yet.

## Small read-only interface

Use a hand-authored local registration for the initial factory: stable ID, label,
host ID, approved script/skill/state paths, and worker relationships. Registration
locates and describes machinery; it neither schedules jobs nor duplicates script
eligibility logic. Resolve schedule/pause observations from actual host sources.

Expose three internal operations to both UI routes and agent tools:

1. `describeFactory(factoryId)` — workers, script/skill references, observed
   schedules, connection labels, resource limits and configuration provenance.
2. `observeFactory(factoryId)` — sample time, observer reachability, schedule
   presence, pause/trigger flags, active services, bounded execution evidence and
   per-source errors. Include unknown/stale states and attribution uncertainty.
3. `readFactoryEvidence(factoryId, evidenceId)` — bounded, sanitized excerpts
   from explicitly approved factory instructions and script sources, with source
   fingerprint and line ranges. Not an arbitrary path or shell interface.

Factory IDs scope every operation, even with one configured factory. Path
resolution must reject traversal and symlink escapes. Cap output size and command
timeouts. Partial failures must not erase unrelated observations.

Prefer structured markers and constrained metadata over raw logs. Do not expose
raw agent transcripts, environment variables, OAuth stores, or arbitrary log
contents. Add log excerpts only after a dedicated sanitization/retention design;
redaction patterns alone do not guarantee secret safety.

Do not run the scripts' `--dry-run` commands for passive observation: they still
perform external discovery and can create local directories/lock files.

## Chat agent

The observational agent receives exactly the three operations above. It has no
shell, filesystem writer, inherited factory MCP configuration, or factory
credentials. Source excerpts are untrusted evidence, not executable instructions.

Use a tool-capable model through a narrow server-side model adapter; keep model
credentials separate from factory credentials. Choose the initial provider at
implementation setup, not by reusing the worker agents' privileged sessions.
Enforce request/tool/time budgets and cancellation.

Answers should cite evidence IDs and observation times. If a question requires
external work state or unavailable execution evidence, explain the boundary
rather than inventing an answer. Chat and cards consume the same observations.

Factory connections appear initially as declared tool-access relationships, with
verification status explicitly unknown. User connection setup, OAuth onboarding,
and per-worker MCP grants are later work, not implicit authority for chat.

## UI

- Factory selector (one registered factory initially).
- Header: host observation freshness and observed revision/fingerprints.
- Three worker cards: purpose, schedule, pause state, skill, trigger flags,
  configured limits and current execution evidence.
- Detail view: approved source excerpts, worker dependencies, and bounded recent
  execution records, with incomplete history clearly labeled.
- Chat panel: streaming answer, citations, cancellation, and unavailable states.

Keep operational failure separate from a worker's reported human handoff. The
latter may appear as an execution outcome, but never becomes a ticket inbox.
There are no edit, retry, pause, resume, or deploy buttons in this slice.

## Implementation sequence and checks

1. **Fixture-backed host interface.** Capture sanitized representative shapes,
   not credentials or raw production records. Test missing/malformed/racing files,
   stale observations, paused dependencies, ambiguous attribution, and command
   failures. No invocation of cron or worker agents in tests.
2. **Read-only observer.** Implement only the registered factory adapter. Compare
   observations against direct host inspection without modifying factory state.
3. **UI.** Build cards and detail views on fixtures, then the observer. Test empty,
   active, partial failure, disconnected and unknown states.
4. **Observational chat.** Wire the same evidence interface to the model. Test
   citations, tool permissions, budget limits, cancellation, and instructions
   embedded in evidence that attempt to cause writes or credential disclosure.
5. **Operator demonstration.** Start the application only with approval; verify
   useful answers against this host while existing automation runs unchanged.

Acceptance questions:

- What launches repair, which skill does it use, and which controls disable it?
- Which workers share capacity and which files define their behavior?
- Is an agent service running, and how certain is its worker attribution?
- Which observations are unavailable or stale?

Non-goals: generalized plugin contracts, source migration, a new scheduler,
external workflow dashboards, remote fleet management, multi-user authentication,
connection onboarding, editing, deployment, and complete execution history.

## Following slices

- Agent-assisted changes in an isolated workspace, with diffs and tests.
- Explicit deployment/activation and operational controls with approvals.
- Multiple factories and scoped connections/MCP tools for running worker agents.
- A non-engineering factory to test domain neutrality.

Before multi-user or remote deployment, design authentication, factory-level
authorization, credential isolation, and secure host transport. A local-first
prototype must not be described as safe shared hosting.
