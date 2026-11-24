# Export and guided import

Export is a portable setup brief for another operator/agent, not a clone, backup,
installer or rigid specification. Import is a conversation that adapts the brief
to its destination. Ordinary Markdown is enough; no required archive or schema.
An exported instance is assumed sufficiently isolated. Cross-installation ownership
coordination is outside this procedure; normal within-factory safeguards still apply.

## Export a factory

1. Select the factory and inspect its operating map, relevant source and referenced
   instructions read-only. Separate actual behavior from stale documentation;
   disclose anything not established. Exporting does not run workers or previews.
2. Write a concise brief, for example `FACTORY.md`, covering:
   - Purpose, workers, inputs/triggers, eligibility, outputs and verified success.
   - Necessary coordination, limits, failure handling, recovery and human handoffs.
   - Authority boundaries and worker-specific policy differences.
   - Required connections, identities and repository instructions by reference.
   - Required intent versus suggested defaults, source-specific choices and open
     setup questions. Schedules, paths, model and capacity need not be universal.
3. Keep repo-specific skills/policies repo-owned. Reference their repository paths
   and a revision when useful; note access and transitive dependencies. In a shared
   team repo, references are expected, not missing content that must be copied.
   Include supporting source/scenarios only if useful and authorized to share.
4. Exclude credentials/auth stores, queues, locks, logs, outcomes, live process state
   and historical approval receipts. Do not present source-host paths/IDs as ready
   destination bindings. A brief is not a resumable runtime-state export.
5. Review the output for secrets, broken references, accidental machine assumptions
   and implied authority. Report its scope, destination questions and verification
   limits. Scenarios are not executed tests merely because they were exported.

A handful of example event traces can explain consequential behavior, but do not
encode every internal detail. A faithful equivalent and an intentionally adapted
version need not use identical hashes, files, languages or scheduling mechanisms.

## Import with the recipient

1. Read the brief with this skill. Resolve shared repo instructions before asking
   questions they already answer. Follow recipient policies and preserve their
   worker-specific boundaries: e.g. a review worker may ask a human without changing
   ticket status, while a build worker may require a verified Needs Human handoff.
2. Inspect the destination within granted authority. Do not infer its OS, paths,
   accounts, model availability or enforcement from the export/source machine.
3. Ask only unresolved consequential questions; offer clear defaults. A short
   interview can cover whichever of these are relevant:
   - Host/runner, source/state locations and repo/base.
   - Connections, account identities, credential references and escalation recipient.
   - Explicit harness/provider/model/reasoning for agent-powered jobs; no silent
     replacement. Deterministic scripts need no model selection.
   - Schedule/timezone, concurrency/limits, enabled workers/features.
   - Intended permitted effects, human gates and deliberate behavior changes.
   Do not treat normal setup choices as export defects or demand all answers in
   advance. Propose a safe interpretation of ambiguous behavior and ask when needed;
   stop if essential intent/instructions cannot be resolved safely.
4. Record agreed choices separately from unverified capabilities. Generate an
   inactive implementation using native tools and an operating map. No mandatory
   Millwright runtime or identical source implementation is needed. Ask separately
   for implementation authority if the request covers planning only.
5. Test with disposable state/fake connectors; check actual destination capabilities
   separately. Mocked success does not prove resource enforcement, credentials or
   remote effects. Report unsupported requirements, proposed changes and unverified
   results rather than silently weakening safeguards.
6. Preview resolved configuration, permitted effects, controls/recovery and test
   evidence, then obtain activation approval if not already explicitly granted.
   Export/import and historical skill wording do not supply a current invocation,
   publication or credential-use grant. Repo-specific publication gates still apply.

Report the handoff honestly: brief prepared, choices resolved, implementation
created, tests performed and automation activated are different milestones. A
successful interview/inactive plan proves planning usefulness, not clean-host
reproduction or working deployment.
