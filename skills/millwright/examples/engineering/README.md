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

## Host consolidation and remaining replication work

The live installation was consolidated under
`~/.local/share/millwright/factories/fml/`: operational scripts, helper modules,
tests, documentation, and a pinned public-SDK Linear bridge. Legacy script and
code/document paths are compatibility links. Execution remains in `~/programs/fml`;
repo-specific skills/policies remain in place. Runtime state is now consolidated
under `~/.local/state/millwright/fml/{build,review,repair}/`, with compatibility
links at the original state paths; existing records and lock inodes were preserved.
The repository build skill now specifies publication directly rather than relying
on a temporary external helper. Model/provider selection is explicit.

This is a host installation, not source bundled in this skill pack. Reviewed
source/tests can help with exact reuse, but are not required for
[guided export/import](../../references/export-import.md): a recipient can generate
an equivalent implementation from a portable brief, shared repo instructions and
setup answers. Resolve destination bindings, dependencies, policies and credential
references, then test before activation; do not assume the source bridge or host
mechanisms must be reproduced.
Never copy auth files, runtime queues/locks, completion records or historical
operator approval into a replica. Do not move repo-owned skills into the management
pack or silently substitute another model.

Use mocked external systems and temporary state to prove discovery, duplicate
protection, refreshed-delivery preservation, shared locks, limits, pause/resume,
failure quarantine and outcome verification before any schedule is activated.
An example README alone is not evidence that clean-host reproduction has passed.
