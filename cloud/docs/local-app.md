# Local control plane

## Run

Requires Node 24+, pnpm 11 and a supported Pi login for chat.

```sh
pnpm install
pnpm check
pnpm test
pnpm build
pnpm start
```

Open http://127.0.0.1:4310. One local server serves the UI and API. For backend
iteration use `pnpm dev`; rebuild frontend changes with `pnpm build`.

**Full local control is enabled by default.** User prompts may edit files, run shell
commands, launch/stop workers and change schedules with host-user permissions.
This is not sandboxed; no extra approval click is needed.
For observation-only operation, start with `MILLWRIGHT_READ_ONLY=1`.
See [control design, write consequences and recovery](control-plane.md) before use.

Do not expose the app publicly. It is a single-operator local tool, not a secure
multi-user service. Loopback, Host/Origin checks and same-origin HTTP are enforced.

## Registration

Use **New factory** to create a managed local workspace. Workspace manifests are
merged with the existing registry and discovered automatically. Its chat agent
can create owned workers/scripts/skills without activating them. See
[workspace layout, links and migration](workspaces.md). `MILLWRIGHT_WORKSPACES`
overrides the workspace root for testing or custom installations.

The default example registers the existing FML factory; it does not install or
change the factory merely by starting the app. Copy
`config/factories.example.json` to `config/local.json` and set
`MILLWRIGHT_CONFIG=config/local.json` to customize.

Each factory contains an explicit `workers` array. Names, purposes, script paths,
multiple skill files, pause paths, enable markers and service patterns are supplied
by registration—not hardcoded worker IDs.

- Add/remove registrations to add/remove worker cards.
- Missing scripts or skills remain visible as unavailable.
- `pausePaths` pause a worker when any marker exists.
- `flags` expose named boolean markers; absent is false, unreadable is unknown.
- `servicePatterns` filter systemd observation. Overlapping patterns do not imply
  distinct jobs. No patterns means no systemd query.
- Optional `state` uses `queue/*.json` and `failed/*.json` counting conventions.

Registration reloads on API requests and agent inspection/write operations. The UI
refreshes inventory every ten seconds. Empty factories/worker lists are supported;
invalid configuration reports an error. Save edits atomically.

Registered sources are approved for helper/browser reading **and helper writing**.
Review paths carefully. Source evidence is bounded to 64KB; this is not a secret
scanner or a filesystem sandbox. Managed workspaces permit bounded creation of
owned workers and their source files. External linking and write grants remain
explicit operator configuration. Linked sources default read-only, pin a target,
and reject unexpected retargeting. Changes to a shared skill affect every worker
that reads it.

Schedule detection supports direct absolute commands in five-field user crontab
entries. Shell wrappers, environment prefixes, macros and system crontabs are not
inferred. A schedule and an existing script do not prove healthy execution.

## Agent and UI

Chat is the front page; factory definition is the secondary navigation page.
Studio is the layout and Graphite is the only color scheme. Navigation has no
appearance controls or host-status block. See [interface and browser checks](interface-styles.md).

Full-control sessions start in the registered `workingDirectory` or `workspace`,
not implicitly in the Millwright checkout. Standard Pi file and shell tools can
inspect logs and operate the factory beyond the structured helpers. Their host
permissions extend outside that directory. See [control-plane boundaries](control-plane.md).

Pi SDK owns the agent loop; AI SDK UI handles the browser stream. Sign in using
Pi's `/login`. Model credentials stay server-side; personal extensions, default
context files, custom models and MCP connections are not auto-loaded. Standard
coding/file/shell primitives are explicitly enabled in full-control mode.

Optional settings:

- `MILLWRIGHT_PROVIDER` / `MILLWRIGHT_MODEL`: explicit available model selection.
- `MILLWRIGHT_AUTH_PATH`: separate Pi model credential store.
- `PORT`: local port (default 4310).
- `MILLWRIGHT_READ_ONLY=1`: inspection-only agent.
- `MILLWRIGHT_CRONTAB_FILE`: existing disposable cron file, instead of live cron.

Choose an explicit model in **Settings** before starting a chat. There is no
automatic model selection or fallback. Settings include reasoning, write access,
additional instructions and request limits, with app defaults and per-factory
overrides. See [agent settings](agent-settings.md) for precedence and session rules.
Supported subscription login depends on the provider; in-app login is future work.
The default credential location is `~/.pi/agent/auth.json`.

The overview distinguishes worker configuration, source availability and observed
services. Chat displays formatted answers, evidence links and tool activity. The
Changes view displays persistent receipts and before/intended-after snapshots.
Stop halts agent work but does not undo completed writes.

Conversations are memory-only, capped at eight, with idle cleanup on creation of
a new conversation. Request limits default to 90 seconds, 12 tool calls and
24,000 streamed text characters, configurable for new chats. Reset starts fresh.
Queued or in-progress writes may finish despite cancellation.

## Execution view

Factory definition → Execution reads the existing local queues, active services,
quarantined records, reported outcomes and bounded log tails. Pause/resume uses
registered worker markers, with revision checks and read-back verification; it
never stops running jobs or clears another worker's dependency pause. See
[execution adapter semantics](execution-adapter.md). Only workers explicitly
registered with an execution profile support these operations; arbitrary cron
scripts are not assumed to implement them. Millwright owns no new queue or pool.

## Testing and limitations

Tests use temporary source files, fake/disposable cron stores and private temporary
change directories. They cover conflict detection, source scope, symlink rejection,
recovery copies, mode preservation, schedule manipulation, origin checks, streaming,
registration reloads, history filtering and safe Markdown rendering. Source code is
not executed or syntax-tested by the write service.

Read-only live observation and a Pi chat/tool turn passed in earlier slices.
Direct control has not been exercised against the live FML factory. Fixture-backed Chromium checks now cover navigation, fixed Graphite appearance,
conversation preservation and mobile layouts. No live web server was started
and live model authentication in the browser was not exercised.

No Linear/GitHub business state is queried. Connection labels are declarations,
not connectivity tests. No reliable poll heartbeat or complete run history exists.
See control-plane documentation for single-writer limitations and recovery policy.
