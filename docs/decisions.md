# Decisions

## Skill-first monorepo

**Decision:** Keep one Git repository with independent `skills/` and `cloud/`
projects. These are directories, not Git submodules or nested repositories.
Preserve existing history; do not rewrite or discard earlier implementations.

The local foundation is an installable skill pack using ordinary agent file/shell
tools. No mandatory CLI, server, JSON workflow schema, database or runtime.
`FACTORY.md` can record the initial installation convention. Skill instructions
are not permission enforcement or an OS security boundary.

The current application moves intact under `cloud/`, including application docs,
configuration, tests, and tooling. The root pnpm workspace retains one lockfile;
root application commands delegate into `cloud/`. Skill use and Python packaging
tests require neither the workspace nor JavaScript dependencies.

The existing web app's registration schema remains supported; the skill's
`FACTORY.md` convention does not silently migrate it or imply the app reads it.
No shared package is extracted until both projects have a concrete need.

**Why:** The same factory practices should work in an existing local harness and
an eventual managed environment. Hosting and UI are optional interfaces, not the
foundation of every operation.

**Scope now:** Seed the management skill, references, installation template and
packaging checks. Document the live engineering pattern and its portability gaps.
Do not claim a runnable reference until its scripts, policy dependencies and tests
are gathered and validated on a disposable host. Do not copy credentials, runtime
state, temporary approval receipts, or inherited activation authority.

**Deferred:** Hosting provider, customer provisioning, tenancy, billing, and
executable reference-factory extraction. Nothing in this reorganization changes
the live factory's schedules, scripts, settings or execution state.
