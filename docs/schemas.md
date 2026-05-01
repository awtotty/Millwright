# Schemas

`mw` uses JSON Schema to validate canonical protocol artifacts.

Schemas are part of the agent interface: agents should be able to generate artifacts, validate them, inspect validation failures, and repair invalid documents.

## Current schemas

```text
protocol/schemas/shared.schema.json
protocol/schemas/blueprint.schema.json
protocol/schemas/factory.schema.json
protocol/schemas/provider.schema.json
protocol/schemas/run.schema.json
```

The authoritative schema source is `protocol/schemas/`. A copy is maintained in `sdk/go/schemas/` for Go embedding — the schemas are compiled into the binary so that `mw validate` and `mw schema` work from any directory without requiring schema files on disk.

When updating schemas, update `protocol/schemas/` and copy the same files to `sdk/go/schemas/`.

## Scope

The v0.1 schemas are intentionally useful but not overly strict. They validate the core protocol shape while leaving room for provider-specific config, policy, permissions, observability, and future extension fields where appropriate.

Validated strongly:

- shared envelope fields: `millwright`, `kind`, `metadata`, `spec`
- `kind: Blueprint` vs `kind: Factory` vs `kind: Provider`
- `metadata.name`
- `Blueprint.spec.workflow`
- workflow step `id` and `uses`
- singular `Blueprint.spec.input`
- singular `Blueprint.spec.output`
- `Factory.spec.blueprint`
- `Factory.spec.runtime`
- `Factory.spec.providers`
- `Provider.spec.implements`
- `Provider.spec.command`
- `Provider.spec.command.timeout_seconds`
- `Run.spec.invocation`
- `Run.status.phase`
- run/step phases and error shape

Kept permissive initially:

- permissions
- provider config
- policy
- observability
- capability-specific `with` objects
- step output hints
- artifact declarations

## Canonical file references

Blueprint:

```json
{
  "$schema": "https://millwright.run/schemas/v0.1/blueprint.schema.json",
  "millwright": "0.1",
  "kind": "Blueprint"
}
```

Factory:

```json
{
  "$schema": "https://millwright.run/schemas/v0.1/factory.schema.json",
  "millwright": "0.1",
  "kind": "Factory"
}
```

Provider:

```json
{
  "$schema": "https://millwright.run/schemas/v0.1/provider.schema.json",
  "millwright": "0.1",
  "kind": "Provider"
}
```

## Validation expectations

Eventually the CLI should support:

```bash
mw validate ./mw.blueprint.json
mw validate ./mw.factory.json
mw validate ./mw.blueprint.yaml
mw schema Blueprint
mw schema Factory
mw schema Provider
```

For agent usability, validation errors should include:

- stable error code
- human-readable message
- JSON pointer path
- expected schema fragment when useful
- repair suggestion when possible

Example:

```json
{
  "error": {
    "code": "BLUEPRINT_STEP_MISSING_USES",
    "message": "Workflow step 'test' is missing required field 'uses'.",
    "path": "/spec/workflow/2/uses",
    "suggestion": "Add a capability name such as 'shell.exec' or 'agent.code'."
  }
}
```

## Defaults not fully expressed in schema

Some semantic defaults are documented but not fully represented in JSON Schema yet:

- omitted `Blueprint.spec.input` defaults to empty object input
- omitted `Blueprint.spec.output` defaults to empty object output
- omitted step `needs` depends on the previous step in list order
- `needs: []` means no dependencies

The runtime or normalization command should materialize these defaults.

## Normalization

Future CLI:

```bash
mw normalize ./mw.blueprint.yaml > ./mw.blueprint.json
```

Normalization should:

- parse JSON/YAML projections
- reject non-JSON-compatible YAML constructs
- materialize defaults
- produce canonical JSON formatting
- preserve protocol semantics
