# Local factory layout and setup

Default discovery root: `~/.local/share/millwright/factories/`. An explicitly
selected project directory is equally valid. No central registry is required.

```text
<factory>/
  FACTORY.md
  skills/
  scripts/
  tests/

~/.local/state/millwright/<factory-id>/
  execution bookkeeping, logs, locks, and recovery records
```

Choose a unique stable ID before creating files. Check for existing installation
and state before writing. Relative source paths are relative to the factory
directory, not the caller's current directory. Record absolute resolved paths for
external repositories, linked sources, executables, and installed state. Moving
a factory requires revalidating these bindings; never silently retarget a link.

`FACTORY.md` describes the installation, not executable workflow logic. Scripts
and installed host configuration determine actual behavior. Record desired and
observed schedules separately, with inspection time and host timezone.

## Setup checklist

1. Inspect the host and available harness, credentials, tools, and repository
   guidance. Do not install packages or initiate login without authorization.
2. Resolve work-source identifiers and permitted accounts through read-only
   inspection. Do not copy team IDs, repository names, bot identities, workflow
   state IDs, or approvals from a different installation.
3. Select the exact executable, model/provider and necessary tool configuration.
   Missing model configuration blocks activation; do not pick the first available.
4. Configure source paths, state paths, logs, work ownership, limits, and recovery.
   Keep code and tests out of mutable runtime state.
5. Verify every referenced helper and document exists. Temporary directories and
   pinned harness internals are portability risks, not durable dependencies.
6. Test against disposable state with external writes and agent launches mocked.
   Test duplicate input, overlapping invocation, stale input, interruption,
   contention, failure quarantine, and handoff verification where applicable.
7. Run read-only discovery only if authorized; confirm it neither enqueues work
   nor launches a mutating agent. An unverified `--dry-run` flag is not assurance.
8. Preview exact activation changes, including unrelated schedule preservation,
   timezone, credentials used, and externally permitted effects. Obtain approval.
9. Install only the approved changes. Verify schedule, launch environment and
   permissions by read-back. Observe a real run only with applicable authority.

## Linux reference environment

For a small job on a host with cron, see the optional
[scheduled-job recipe](linux-cron.md). Use only the safeguards the task needs;
it does not require the engineering factory's queue or harness.

The engineering pattern uses Python, Node for the Linear bridge, Git, `gh`, Pi,
cron, and systemd user services. Verify that the user manager is available from
cron and survives logout when required; do not assume a login-shell environment.
Resource limits apply to the full job process tree. If required enforcement is
unavailable, block activation rather than silently launch without limits.

These are prerequisites of that reference implementation, not of every factory.
Other host recipes can be added after being tested; do not claim universal host
or agent-harness compatibility.
