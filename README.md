# Millwright

A skill pack and practical library for delegating automation setup and operation
to agents. Describe the job, ask about an existing factory, or extend one with
another worker. Millwright guides the agent in choosing, building, inspecting,
and maintaining the necessary machinery using ordinary tools.

No required CLI, server, runtime, implementation language, or connector framework.
Generated scripts and worker skills belong to the operator's factory. Existing
tools remain authoritative for business state.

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
- [Vision](docs/vision.md): the intended library of practical recipes, behavioral
  specifications, and tests.
- [Decisions](docs/decisions.md): direction and historical decisions.

The pack is an initial foundation, not yet a complete automation recipe library.
Its tests validate packaging and installation, not generated-factory correctness
or cross-platform compatibility. Linux guidance exists; tested macOS and cloud
recipes remain future work.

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
not against the live reference factory. The removed web prototype is recoverable
from Git history; this repository no longer provides a web application.
