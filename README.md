# Millwright

A skill pack and practical library for delegating automation setup and operation
to agents. Describe the job, ask about an existing factory, or extend one with
another worker. Millwright guides the agent in choosing, building, inspecting,
and maintaining the necessary machinery using ordinary tools.

No required CLI, server, runtime, implementation language, or connector framework.
Generated scripts and worker skills belong to the operator's factory. Existing
tools remain authoritative for business state.

Keep it slim: use lightweight conventions so another agent can pick up a factory,
while leaving execution to native tools. Add recipes, specs or abstractions only
when real use justifies them—not to fill out a framework.

## Install

```sh
npx skills add awtotty/Millwright --global
```

The [skills CLI](https://github.com/vercel-labs/skills) lets you select skills and
supported agents, then installs at user level. Omit `--global` for project-level
installation. This installation method requires Node.js/npm; using the skill
itself does not require a Node runtime.

Reload skills or start a new agent session (in Pi, `/reload`). Ask the agent to use
`millwright` to inspect or create a factory. Installation does not schedule jobs
or activate automation. See [installation details](skills/README.md) for updates,
removal, development links, and manual copies.

## What is here

- [Skill pack](skills/README.md): management instructions, setup/operation
  references, a factory document template, and an engineering reference case.
- Linux recipes: [read-only inspection](skills/millwright/references/linux-inspection.md)
  and [small cron jobs](skills/millwright/references/linux-cron.md).
- [Export and guided import](skills/millwright/references/export-import.md):
  portable factory briefs and recipient-specific setup, not runtime clones.

The pack is an initial foundation, not yet a complete automation recipe library.
Its automated tests validate packaging and installation, not generated-factory
correctness or cross-platform compatibility. Supervised fresh-agent trials on one
Linux host exercised inspection, real cron setup/edit/removal, shared-state workers,
and export/import planning. They do not establish clean-host recreation or general
reliability. Tested macOS and cloud recipes remain future work.

## Development

For development, link the skills directly to this checkout so edits are immediately
available (Python 3.9+ and a POSIX shell required):

```sh
./skills/install.sh
# Remove the development links when finished:
./skills/uninstall.sh
```

Use one installation method per skill; remove an existing installation before
switching methods. The scripts are development conveniences, not the recommended
public distribution path.

No project JavaScript dependencies or build step are needed for tests:

```sh
python3 -m unittest discover -s skills/tests -v
sh -n skills/install.sh skills/uninstall.sh
```

Follow [agent guidance](AGENTS.md). Test operations in disposable environments,
not against the live reference factory. Earlier experiments and design history
remain recoverable from Git.
