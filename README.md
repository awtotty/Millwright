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
./skills/install.sh
```

Links the bundled skills into `~/.agents/skills/`. In Pi, run `/reload` or start a
new session. Ask the agent to use `millwright` to inspect or create a factory.
Installation does not schedule jobs or activate automation.

```sh
./skills/uninstall.sh
```

Removes only this checkout's links. The installer requires Python 3.9+ and a POSIX
shell; reading the skills does not require Python. See [installation details](skills/README.md)
for alternate locations, live-checkout behavior, and manual copies.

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

No JavaScript dependencies or build step:

```sh
python3 -m unittest discover -s skills/tests -v
sh -n skills/install.sh skills/uninstall.sh
```

Follow [agent guidance](AGENTS.md). Test operations in disposable environments,
not against the live reference factory. The removed web prototype is recoverable
from Git history; this repository no longer provides a web application.
