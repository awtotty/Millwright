# Local factory workspaces and linked sources

Full-control sessions also have general Pi file/shell tools running as the host
user. The owned/linked restrictions below describe the structured helpers, not an
OS sandbox. Native operations can bypass them; use a trusted local operator.

Use **New factory** in the web UI to create:

```text
~/.local/share/millwright/factories/<id>/
  factory.json
  scripts/
  skills/
```

`MILLWRIGHT_WORKSPACES` overrides this root, including for disposable testing.
New factories are empty and inactive. The global UI creates a factory; its scoped
chat agent can then use `createFactoryWorker` to create an owned script, skill
files and a worker registration. A separate schedule request activates polling.
No shell or code execution is performed by creation itself.

Workspaces are discovered alongside the existing `MILLWRIGHT_CONFIG` registry.
IDs must be unique across both. Existing external registrations continue working;
no file migration is automatic. Relative source paths resolve from the workspace,
not the web server's working directory. Cron remains the scheduler and schedule
source of truth; there is no new cron executor or cron-files directory.

## Owned sources

Workspace sources default to owned. They must resolve inside `scripts/` or
`skills/`, with no symlink escape. The creation tool only creates new files using
exclusive creation; it cannot overwrite existing files or create external links.
Scripts are executable (0700), skills private (0600), workspace folders 0700.

```json
{
  "id": "followups",
  "name": "Document follow-ups",
  "hostId": "local",
  "workers": [{
    "id": "check",
    "name": "Check documents",
    "purpose": "Prepare follow-up drafts",
    "script": "scripts/check.py",
    "scriptSource": {"mode": "owned"},
    "skills": [{
      "id": "instructions",
      "name": "Follow-up instructions",
      "path": "skills/check-instructions.md",
      "source": {"mode": "owned"}
    }]
  }]
}
```

Worker creation does not install dependencies, validate code, set a working
directory for cron, or implement a generic agent runner. Scripts must manage
those needs. A failed creation can leave unregistered files; inspect rather than
blindly retrying. Files are created before registration so a partial failure
does not automatically activate an incomplete worker. Creation is not transactional
against manual manifest edits. Workspace creation/worker creation are represented
by their files and manifest, not yet by mutation receipts in the Changes tab.
Subsequent source/schedule edits do create normal recovery copies and receipts.

## Linked sources

Linked sources can be direct external paths or symlinks inside a workspace.
Register the **canonical approved target**, not merely the link path:

```json
{
  "script": "scripts/build",
  "scriptSource": {
    "mode": "linked",
    "target": "/home/operator/bin/existing-build"
  },
  "skills": [{
    "id": "build",
    "name": "Shared build skill",
    "path": "skills/build.md",
    "source": {
      "mode": "linked",
      "target": "/home/operator/project/.agents/skills/build/SKILL.md",
      "access": "read-write"
    }
  }]
}
```

Without `access: "read-write"`, a link is read-only. Write grants and link
registration are operator configuration. The structured creation/edit helpers
cannot grant themselves external access or retarget links. General shell/file tools
in full-control mode are not subject to those helper-only restrictions. Targets must be canonical and must
not themselves resolve through another unapproved alias.

Before reads/writes the adapter resolves the link and compares it to the approved
target. Retargeting—even to a file with identical content—is rejected. Writable
edits replace the **target file**, preserving the workspace symlink. Permission and
content checks, recovery copies and verification still apply. Linked files are
shared: edits may affect multiple workers or factories. They are labeled in the UI.

Existing cron entries may invoke either the registered link path or the approved
target. Observation and editing recognize both and preserve the original command.
Multiple matching entries are ambiguous and rejected. Broken/retargeted links
cannot be used to change schedules. Cross-process filesystem/crontab races still
require a single-writer operating convention; these checks are not an OS sandbox.

## Organizing an existing factory safely

1. Back up your current registration and review canonical source targets.
2. Create a workspace with the UI, leaving its worker list unscheduled initially.
3. Add symlinks under its scripts/skills directories to existing files; do not move
   or replace the live originals.
4. Copy worker metadata into the workspace manifest, changing source paths to the
   workspace links and adding explicit linked policies/approved targets.
5. Remove the old registration from your private base config when adopting the
   workspace as the primary view. Avoid duplicate registrations for the same live
   machinery, and never duplicate IDs.
6. Inspect the new view. Original cron commands should remain unchanged and be
   recognized through their approved targets. Grant writes only where intended.

No production/local-host migration is performed automatically. The repository's
FML example now explicitly identifies existing external files as writable links,
preserving its previous permissions. It does not create workspace symlinks or
alter the running factory's files, crontab, queues or credentials.

Legacy registrations without a source policy keep their previous behavior:
canonical direct paths are readable/writable, symlinks rejected. Prefer explicit
owned/linked policies for new registrations.
