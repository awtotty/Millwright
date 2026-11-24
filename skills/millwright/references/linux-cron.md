# Small scheduled job on Linux

An optional recipe for an agent using an existing Linux cron installation.
Choose another mechanism when cron is unsuitable. No queue, agent harness or
scheduler framework is needed for a simple job. Use the
[inspection recipe](linux-inspection.md) to establish the host and actual setup.

## Build inactive

1. Establish the working directory, frequency/timezone, inputs, allowed effects,
   success evidence and failure visibility. Only ask for relevant missing choices.
2. Select explicit installed executables and inspect the unattended environment.
   Cron does not supply your interactive shell's PATH, working directory or auth
   setup. Use absolute paths and an explicit working directory when needed.
3. Create the ordinary worker and a short operating map. Keep state/logs separate
   from portable source for a lasting installation; an entire disposable trial
   can live in a private temporary workspace.
4. Make output bounded or define retention. Decide whether overlapping runs are
   harmless; otherwise use an appropriate nonblocking work lock. Bound runtime
   when a hung invocation could accumulate. Disclose unavailable enforcement.
5. Test with disposable outputs, not production paths. Include failure behavior
   and any configured expiry or output limit. Keep manual test evidence separate
   from evidence of scheduled execution.

## Install only with activation authority

Use one uniquely identifiable owned schedule entry per independently scheduled
worker. Preview each exact command, frequency, timezone, output destination and
permitted effects before activation.

- Quote for cron's shell, not merely your current shell. Cron also interprets `%`
  in commands; putting formatting logic in a script avoids that common trap.
- Use known executables and existing directories. Bound/redact error output and
  provide a way to notice failures; do not silently discard all diagnostics.
- Read the latest crontab immediately before editing. Preserve unrelated bytes,
  environment and entries. Refuse ambiguous ownership, duplicate markers or drift.
- Do not use `crontab -r`, replace the crontab with only your job, or restore an old
  full snapshot after someone else's changes. Install only the intended edit and
  read back the result. Do not save unrelated secrets into factory evidence.
- `crontab` has no atomic compare-and-swap. A hash comparison can detect some
  drift but cannot close the race between reading and writing. Where concurrent
  writers matter, coordinate them or select a separately owned scheduling unit.

## Verify, change, remove

Observe an actual scheduled effect and its timestamp. A successful manual run or
installed entry alone does not prove cron execution. Use a bounded observation
window; report not verified if no run is observed, rather than manually executing
it and attributing the result to cron. Avoid inventing an external audit guarantee.

For an edit, inspect current source and installation, preserve recovery options,
change only owned files/entries, test separately and verify the next scheduled
effect. Do not expand external authority merely because a worker already exists.

For removal, reread the latest installation and remove only the exact owned entry;
verify unrelated content is preserved. Unscheduling is not process termination:
check for your still-running invocation before deleting its files. Do not stop
unrelated services or jobs. Retain or remove outputs according to the request.

## Disposable validation example

A fresh-agent trial on Linux created a once-per-minute worker that appended a UTC
timestamp and `v1`, observed a real cron tick, changed it to `v2`, observed the next
tick, then removed its unique entry. Final crontab bytes matched the initial hash.
The job had a short runtime bound, bounded output and an absolute expiry so an
interrupted trial would not keep appending indefinitely. Its production entry point
was never manually invoked; unit tests used separate temporary outputs.

For a similar trial, set a fresh expiry before activation and define cleanup
ownership. Expiry stops work, not the schedule itself, and wall-clock changes can
affect it. Remove the entry explicitly even after expiry. This one-host exercise
is evidence for the procedure, not proof of every cron variant, workload, overlap
or crash-recovery guarantee. Do not copy historical paths, hashes or deadlines.
