# Existing local execution: visibility and dispatch control

Open **Factory definition → Execution**. The same adapter operations are exposed
to the control-plane agent as `inspectFactoryExecution`, `readFactoryLog`, and
`setFactoryDispatch` (the last only in direct mode).

Millwright observes existing execution state. It does not introduce a queue,
scheduler, pool, attempt database, or business workflow replica.

## Profile and evidence

A worker opts in explicitly:

```json
{
  "state": "/home/operator/.local/state/fml-build-cron",
  "pausePaths": ["/home/operator/.local/state/fml-build-cron/paused"],
  "servicePatterns": ["fml-build-*"],
  "execution": {
    "kind": "local-files",
    "pausePath": "/home/operator/.local/state/fml-build-cron/paused",
    "capacity": "2 implementation slots shared with repair"
  }
}
```

This profile represents the existing local file conventions, not a universal
execution schema. Workers without it show Unsupported; arbitrary cron scripts do
not suddenly acquire queue or pause semantics. Execution paths should be absolute
(or home-relative). Capacity is declared configuration, not verified enforcement;
changing concurrency is not implemented in this slice.

The adapter reads:

- `queue/*.json`: delivery records; may include in-flight work.
- `failed/*.json`: quarantined delivery records, possibly historical/superseded.
- `*.done`: worker-reported outcomes, not a complete history of attempts.
- Matching active systemd user services: observed running execution. Multiple
  worker matches are explicitly ambiguous (build and repair share unit patterns).
- On-demand `.log` tails: at most 24KB, regular files only, no traversal/symlinks.
  Common credential patterns are redacted, but this is not a secret-removal
  guarantee. Logs remain untrusted data. Full local agents can also inspect files
  directly using their host tools.

Source mtimes are labeled as record mtimes. Review done markers may use trigger
rather than completion timestamps. File absence, unreadable records and unavailable
service observations must not be interpreted as verified success. No Linear or
GitHub business state is queried.

Lists return at most 100 recent records, scanning at most 1,000 matching files per
category. The snapshot is best-effort across files, not a transaction. It is sampled
every five seconds while the Execution tab is mounted. Logs load only on request.

## Pause and resume

A writable pause marker must be explicitly registered and equal `state/paused`.
Millwright does not guess which dependency markers may be removed.

- Pause sets the own marker. Workers honor it at their next pause check. Running
  jobs continue; a launch already past its check may still start.
- Resume removes only that marker. It never clears dependency markers.
- Returning `ownPaused: false` with `effectivePaused: true` means a dependency is
  still blocking dispatch; it does not claim execution has resumed.
- Each change requires the current dispatch revision. Changed registration or
  marker state rejects stale requests. The marker is read back for verification.
- UI changes require direct mode; inspect mode cannot call the mutator. The UI
  confirms that running jobs are unaffected before submitting.

Standard host filesystem operations cannot atomically coordinate with independent
writers. These are single-host marker operations, not distributed leases or fencing.
No live pause/resume is applied during implementation testing.

## Future adapters

The seam is description/observation plus explicit supported operations, not a
mandatory Millwright-owned queue. A remote backend can expose native queue/pool
controls and attempt IDs without adopting local file formats. This slice does
not implement cancellation, retries, concurrency updates, autoscaling, or a complete
attempt ledger. Full local agents can still perform explicit operational requests
through host tools; those are distinct from standardized adapter capabilities.
