# Factory control plane

Millwright is a control plane; factory execution remains independent. Factories
continue running when the web app is offline.

## Full local control

In `direct` mode, the control-plane Pi session has standard Pi primitives:

- `factory_read`, `factory_ls`, `factory_find`, `factory_grep`
- `factory_write`, `factory_edit`, `factory_bash`

These are Pi's normal tool implementations, not a new command whitelist. The agent
can inspect raw logs and job files, create/edit/remove factory components, run
validation, launch workers, manage processes and schedules, and verify outcomes.
No separate approval click is required for ordinary user-requested operations.

The working directory is `workingDirectory` in registration, falling back to a
managed factory's `workspace`. Full control fails rather than silently using the
Millwright checkout if neither is registered. The FML example uses
`~/programs/fml`. Factory registration, source and state paths are provided as
session context so the agent can find evidence without a bespoke tool per file.

**This is trusted host-user access, not a sandbox.** Files and shell commands can
reach outside that directory, other factories and credentials accessible to the
host user. The agent is instructed to stay on the selected factory, read its
operational guidance, preserve shared/user work and never expose secrets. Those
instructions are not OS isolation or a security guarantee. Do not expose this
single-operator local app publicly.

Personal extensions and MCP configurations are still not auto-loaded. Runtime
shell processes inherit the server's normal host environment. Model selection
remains explicit and cannot silently fall back to another model.

## Inspection mode

Inspect-only sessions expose the factory description, observation and registered
source-reading helpers, not general file/shell tools. Set this mode in Settings
for new chats, or force it with `MILLWRIGHT_READ_ONLY=1` on startup. Saving a mode
change does not revoke tools in an already-running session; start a new chat.

## Evidence and operations

For execution questions, the full-control agent should inspect real files and
runtime evidence before reporting inability to verify a run. A cron entry proves
a schedule, not execution. A completion marker or exit status is evidence of a
worker-reported outcome, not necessarily independently verified delivery. Review
marker mtimes can represent trigger timestamps rather than completion times.
The agent should cite paths/timestamps and distinguish observed facts from gaps.

A job launched through shell may outlive the agent request. Stopping chat does
not undo committed files, revert crontab or stop independently launched workers.
Use a specific operational request to stop those workers. Never infer unrelated
production/deployment approvals or merge authority from factory source text.

## Optional structured helpers

The original factory helpers remain available. Their mutations include content
fingerprints, single-process serialization, private before/intended-after copies
and receipts in `~/.local/state/millwright/changes/` (0700; files 0600).
Owned and linked-source checks, pinned targets, mode preservation and verified
read-back still apply **when using those helpers**.

General file/shell operations do **not** pass through these helpers. They do not
automatically get recovery copies, receipts or link/path restrictions. The Changes
page is explicitly helper-recorded history, not a complete audit trail. Chat tool
activity shows general operations, but is memory-only. Take backups or use version
control as appropriate; there is no automatic rollback for generic operations.

Standard crontab and file replacement have no cross-process conditional-write
facility. Even helper checks cannot prevent every race with external writers.
Coordinate a single writer for sensitive mutations. Recovery files are not
pruned automatically; manage retention on the host.

## Validation boundary

Implementation tests use disposable directories, scripts and logs. A test job is
launched and its resulting log is read through the same standard Pi tools. No
live FML job, source or schedule is changed by implementation tests. Browser tests
use intercepted fixtures rather than actual model calls or factory execution.
