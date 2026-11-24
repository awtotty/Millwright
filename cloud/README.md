# Millwright workbench and future hosted product

The existing TypeScript/React web application, Pi-backed agent backend, and local
factory inspection/control helpers live here. This project is optional; the
[skill pack](../skills/README.md) does not import or require it.

This is still a localhost application, not a production cloud service. Customer
authentication, tenant isolation, provisioning, backups, and hosted credential
management remain future work.

## Run

Install dependencies with `pnpm install` at the repository root, then:

```sh
cd cloud
pnpm build
pnpm start
```

Open http://127.0.0.1:4310 and explicitly select a model in Settings. Direct agent
sessions have host-user authority; the working directory is not a sandbox.
`MILLWRIGHT_READ_ONLY=1 pnpm start` enables inspection-only sessions.

Commands can also be run at the root, where they delegate here. The default
registry is `cloud/config/factories.example.json` when viewed from the root;
application-relative paths remain `config/factories.example.json`.

Existing user-level settings, credentials, workspaces, and execution state are
not moved. Existing absolute registry paths may need updating if they referenced
files moved into `cloud/`. A `config/local.json` within this repository moves with
its directory and stays ignored. External factories and installed cron jobs are
not migrated or changed.

## Development

- `pnpm check`: TypeScript
- `pnpm test`: unit/integration fixtures
- `pnpm build`: browser assets
- `pnpm test:browser`: build and intercepted Playwright fixtures

## Documentation

- [Local setup](docs/local-app.md)
- [Control and authority](docs/control-plane.md)
- [Settings](docs/agent-settings.md)
- [Workspaces](docs/workspaces.md)
- [Execution inspection and dispatch](docs/execution-adapter.md)
- [Interface](docs/interface-styles.md)
- [Initial slice](docs/initial-slice.md) (historical)

No shared package is required between this project and the skill pack yet.
