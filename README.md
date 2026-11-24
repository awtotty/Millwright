# Millwright

Create and operate agent factories using ordinary skills, scripts, and host tools.

This is a monorepo with two independent projects, not nested Git repositories:

- **[Skills](skills/README.md):** an installable factory-management skill pack. No
  web server, CLI, Node dependencies, or Millwright runtime required.
- **[Cloud](cloud/README.md):** the existing local web workbench and backend,
  retained as the starting point for optional web and managed hosting products.
  It is not yet a multi-tenant hosted service.

The skill pack is the local foundation. The workbench is optional. Existing tools
remain authoritative for business state; Millwright manages factory machinery,
not a second issue tracker. No workflow DSL or mandatory execution engine.

## Skills

Run `./skills/install.sh` to link the bundled skills into `~/.agents/skills/`;
`./skills/uninstall.sh` removes those links. Python 3.9+ is required for the
installer, not for reading the skills. See [installation details](skills/README.md)
for alternate locations and manual copies. Installation does not activate automation.

## Web workbench

```sh
pnpm install
pnpm build
pnpm start
```

Root application commands delegate to `cloud/`, preserving its working-directory
assumptions. Open http://127.0.0.1:4310. Choose a model explicitly in Settings.
Direct-mode chat has host-user file and shell authority; it can change live
factories. Use `MILLWRIGHT_READ_ONLY=1` for inspection only.

You can also run the application commands from `cloud/`. Relative environment
paths such as `MILLWRIGHT_CONFIG=config/local.json` resolve there; use absolute
paths for launchers that should not depend on a working directory.

## Development

- `pnpm check`, `pnpm test`, `pnpm build`: application validation plus skill tests
  in the test command.
- `pnpm test:skills`: standard-library Python checks; alternatively run the command
  in [skills/README.md](skills/README.md) without pnpm.
- `pnpm test:browser`: intercepted browser fixtures; no live factory mutations.

See [vision](docs/vision.md), [decisions](docs/decisions.md), and
[agent guidance](AGENTS.md). Previous implementations remain in Git history.
