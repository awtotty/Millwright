# Protocol objects

`mw` protocol artifacts use a shared envelope so humans, agents, validators, and runtimes can recognize and process them consistently.

## Canonical representation

The canonical representation is JSON-compatible data. JSON is the canonical interchange and agent-authored form. YAML may be supported as a human-friendly projection that normalizes into the same object model.

## Shared envelope

```json
{
  "$schema": "https://millwright.run/schemas/v0.1/blueprint.schema.json",
  "millwright": "0.1",
  "kind": "Blueprint",
  "metadata": {
    "name": "issue-to-pr",
    "version": "0.1.0",
    "description": "Turn a GitHub issue into a pull request.",
    "labels": {
      "domain": "github"
    },
    "annotations": {
      "millwright.run/generatedBy": "agent"
    }
  },
  "spec": {}
}
```

## Top-level fields

### `$schema`

Optional but recommended.

A URI or relative path pointing to the JSON Schema for the artifact. This helps editors, agents, and validation tools.

### `mw`

Required.

The protocol version used by the artifact.

Example:

```json
"millwright": "0.1"
```

### `kind`

Required.

The protocol object kind.

Initial kinds:

```text
Blueprint
Factory
```

Potential future kinds:

```text
Capability
Provider
Policy
Run
RunTemplate
Artifact
```

### `metadata`

Required.

Identity and descriptive metadata. Recommended shape:

```json
{
  "name": "issue-to-pr",
  "version": "0.1.0",
  "description": "Turn a GitHub issue into a pull request.",
  "labels": {},
  "annotations": {}
}
```

Required metadata fields:

- `name`

Optional metadata fields:

- `version`
- `description`
- `labels`
- `annotations`

### `spec`

Required.

The kind-specific desired configuration. For a `Blueprint`, this contains the run input contract, required capabilities, permissions, workflow, run output contract, artifacts, and success criteria. For a `Factory`, this contains blueprint reference, providers, runtime target, triggers, secrets, and policy.

## What should not be top-level in v0.1

- `status`: runtime state belongs in run records, not authored blueprint/factory artifacts
- `permissions`: belongs in `spec`
- `providers`: belongs in `Factory.spec`
- `workflow`: belongs in `Blueprint.spec`
- `signature`: likely a future sidecar or metadata/attestation concern
- `provenance`: initially use `metadata.annotations` or future attestation files

## File naming

Preferred canonical files:

```text
mw.blueprint.json
mw.factory.json
```

Optional human-friendly projections:

```text
mw.blueprint.yaml
mw.factory.yaml
```

Other generated formats may be supported later if they compile to the canonical JSON-compatible model.
