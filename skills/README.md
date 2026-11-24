# Millwright skill pack

An instruction-first pack for an agent with ordinary file and shell tools. No
Millwright CLI, cloud application, Node dependencies, or server is required.

## Install

From the repository root (Python 3.9+ and a POSIX shell required):

```sh
./skills/install.sh
./skills/uninstall.sh
```

Installation links the bundled skills into `~/.agents/skills/`, a user-level
Agent Skills location supported by Pi. It does not need sudo, pnpm, or the web
application. In Pi, run `/reload` or start a new session to discover the skill.
Ask the agent to use `millwright` to inspect or create a factory.

For a harness with a different skill location, pass the same target to both scripts:

```sh
./skills/install.sh --skills-dir "$HOME/.pi/agent/skills"
./skills/uninstall.sh --skills-dir "$HOME/.pi/agent/skills"
```

Choose one location to avoid duplicate skill names. Scripts can run from any
working directory. They are idempotent and refuse to replace existing files,
directories, or links to other checkouts. Uninstall removes only symlinks pointing
to this checkout; it does not delete source, factory data, credentials, or the
skills directory. It does not modify harness settings.

These are **live checkout links**: repository edits affect the installed skills.
Keep the checkout in place, and uninstall before moving/deleting it. Other
harnesses' support for the default directory depends on their discovery rules.
Alternatively, copy the entire `millwright/` directory into your harness's skill
location, preserving references, templates, and examples; the uninstall script
intentionally does not remove manual copies.

The default suggested factory root is `~/.local/share/millwright/factories/`.
Explicit project-local directories are supported. This is a convention, not a
sandbox or automatic permission grant. Installing the pack creates no schedules
and launches no workers.

## Contents and status

- `millwright/SKILL.md`: management procedure and authority boundaries.
- `millwright/references/`: setup and operational guidance, including
  [export and guided import](millwright/references/export-import.md) for portable
  briefs with recipient-specific setup choices.
- `millwright/templates/FACTORY.md`: installation record, not an execution DSL.
- `millwright/examples/engineering/`: grounded reference and extraction checklist.

This is the initial management pack. The engineering example documents the live
factory's pattern and portability gaps; it is **not yet a runnable clean-host
replica**. No live scripts, credentials, schedules or execution state are copied
or modified by this repository change.

## Tests

From the repository root, without installing any JavaScript dependencies:

```sh
python3 -m unittest discover -s skills/tests -v
```

These checks validate packaging, internal links and required material, including
copying the pack into an isolated temporary directory. Installer tests use only
disposable homes/targets and cover repeat operations, alternate locations, paths
with spaces, and preservation of unrelated skills and conflicting installations. They do not prove agent
compliance or execution correctness.

Before claiming replication, exercise the pack on a disposable Linux host:
create inactive; mock discovery and execution; test overlapping polls, duplicate
and stale inputs, interruption, failure and human handoff; then explicitly approve
activation, pause/resume, reboot recovery and owned-schedule removal. Never use
the live engineering factory as this smoke test.
