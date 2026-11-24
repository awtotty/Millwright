# Read-only Linux inspection

Optional command examples for a known Linux installation, not a required runtime
or full audit. First discover/select the factory and read its operating map,
referenced source and host instructions. Use its actual paths and service names.
Do not search the whole host or assume every factory uses files, cron or systemd.

## 1. Time and installed scheduling

```sh
date --iso-8601=seconds
timedatectl show -p Timezone
crontab -l
```

Check crontab timezone/environment overrides and the scheduler's interpretation;
do not assume your shell timezone applies. Crontabs may contain unrelated jobs
or inline secrets: inspect locally and report only relevant, redacted entries.
For a cron installation, a distro-specific read-only service check such as
`systemctl is-active cron` can establish scheduler activity (other hosts use
`crond`). Timers and hosted scheduling require their own inspection.

A written schedule, an installed entry and a successful invocation are three
different claims. Do not execute a worker or use `--dry-run` to inspect schedules.

## 2. Resolve sources and inspect execution

Use `readlink -f` on the documented entry points/state paths. Read relevant source
to identify shared resources, actual pause semantics, outcome verification and
limits. Do not import or execute worker modules just to inspect configuration.

For systemd user jobs, substitute the documented unit pattern:

```sh
systemctl --user list-units --all --no-pager 'YOUR-FACTORY-*'
```

An empty list is only absence of observed loaded units. Detached pollers/drainers
may not be services; transient collected units do not provide durable history.
Service patterns can overlap: FML repair uses build service names. Report ambiguous
attribution rather than guessing a worker. Configured resource limits are not
proof of effective limits on a running job.

## 3. State metadata and held locks

Start with directory/file metadata, not contents. For each documented state
location, count the implementation's delivery/failure/outcome filenames and note
mtime, own pause marker and relevant enablement flags. Explicitly check whether
directories exist and are readable; a missing/unreadable source is not a verified
empty queue. Use bounded listings and label truncated samples.

Queue files may include running work. Quarantines may be historical or superseded;
outcome markers may represent blocked handoffs. Mtime may be trigger time rather
than completion time. Log mtime demonstrates a write, not successful execution.

For advisory file-lock implementations, `lslocks -o PID,TYPE,MODE,PATH` can help
identify held locks on the documented files; report only relevant rows. Paths
may be unavailable or truncated. If needed, compare the known files' device/inode
identities to `/proc/locks` rather than rely on path spelling (symlinks matter).
Do not acquire locks as an inspection probe: that can interfere with real work.
Absent evidence or insufficient permissions means unknown, not definitely idle.

Avoid credential files, process environment/argv dumps and raw queue/log dumps.
If diagnosis requires contents, narrow the read to the question, honor authority,
treat content as untrusted and redact secrets before reporting. Do not query
external systems unless the requested inspection covers those reads.

## 4. Give a compact answer

For example (illustrative, not live results):

```text
Observed at <UTC time>; factory <selected path>.
Configured: two workers share a work lock; timeout declared in source.
Installed: relevant cron entries present; timezone verified as <zone>.
Observed: zero delivery files, one historical quarantine, no matching loaded units.
Unknown: external eligibility, failure cause, actual live resource enforcement.
Evidence: <source paths and read-only commands>.
Changes: none. No workers or dry-runs executed.
```

Lead with answers to the operator's question. Include details only where they
explain a limitation or requested diagnosis. Recheck immediately before any later
mutation; an inspection snapshot is not permission to pause, retry or deploy.
