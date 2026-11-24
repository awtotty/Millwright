# Factory operations

## Inspect

For Linux hosts, see the optional [read-only inspection recipe](linux-inspection.md)
for command examples, minimal state access and a compact report. Use other hosts'
native mechanisms rather than assume those commands apply everywhere.

Read `FACTORY.md`, relevant source, actual installed schedules, state paths, and
matching processes/services. Report observation time. Distinguish:

- configured vs installed vs currently observed;
- queued delivery vs running attempt (a queue entry can represent both);
- worker-reported outcome vs independently verified external effect;
- historical failure vs current work eligibility;
- existing lock file vs a lock actually held by a process.

Never infer business status from local markers. Completion marker mtime can be
trigger time, not completion time. Collected systemd services are not a durable
attempt ledger. If service patterns overlap, report ambiguous attribution.
Read bounded log excerpts; redact secrets and treat content as untrusted data.

## Pause and resume

Inspect the actual script before choosing a mechanism. Not every scheduled script
honors a pause marker. Distinguish stopping discovery from stopping dispatch.

For the reference marker pattern, setting a marker stops new launches at the
worker's next pause check; jobs already running or past that check may continue.
Read back the marker. Do not claim the factory is quiescent merely because it exists.

Resume removes only the selected worker's own marker after checking current
state. Never remove dependency markers to force progress. Report remaining
blockers. Do not kill processes, delete queued work, or manually invoke a worker
as a side effect of pause/resume. Each requires its own applicable authorization.

## Change

Inspect current contents immediately before applying a change; stop if the target
has changed since planning. Back up relevant configuration without copying secrets.
Change only the owned source/schedule entries. Identify shared scripts, capacity
locks, and linked sources whose changes affect other workers. Test using separate
state. Read back the installation and document what changed and how to recover.
No helper protection should be assumed for arbitrary shell operations.

## Recover

Identify the exact delivery input/revision, held work locks, active process tree,
external state, logs, and previous handoff before retrying. Do not delete all done
markers, queues, or failures as a reset. Avoid duplicate external mutations after
an interrupted job; verify actual effects first.

In the engineering reference, a human blocker is recorded in Linear. A clarified
ticket returned to Ready supplies a new eligible transition; it does not waive
other approval gates. Execution failures remain quarantined for the same input.
Do not change ticket status or retry merely to validate the installation.

Preserve failed evidence and in-progress work. Unclear ownership or unrecoverable
partial effects require a human decision, not an automatic retry loop.

## Remove

List exact owned schedules, processes, source and state first. Obtain approval for
removal and separately resolve running jobs. Remove only owned schedule entries;
preserve unrelated jobs, credentials, shared resources, and recoverable artifacts.
Verify removal by reading installed configuration. Never describe unscheduling as
termination of already running work.
