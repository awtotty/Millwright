# Agent usability

`orc` is a protocol for autonomous agent software factories. The protocol, runtime, repository, documentation, schemas, errors, and examples should be designed so agents can use them effectively.

This borrows inspiration from coding-agent-oriented project conventions such as `AGENTS.md`: give agents explicit local instructions, readable structure, and clear names so they can operate with less hidden context.

## Principle

Protocol artifacts should be easy for agents to:

- discover
- understand
- generate
- validate
- normalize
- repair
- diff
- execute
- explain
- safely modify

Human readability remains important, but autonomous agent operation is a first-class design target.

## Repository conventions

Prefer:

- a flatter repository structure
- descriptive directory and file names
- focused docs with clear titles
- local `AGENTS.md` files where context changes
- examples near related schemas/docs
- explicit decision records in `docs/decisions.md`
- consistent vocabulary from `docs/glossary.md`

Avoid:

- clever abbreviations
- deeply nested package layouts before necessary
- hidden conventions only discoverable from code
- generated files without clear provenance
- broad files that mix unrelated concepts

## Protocol conventions

Prefer protocol objects that are:

- JSON-compatible
- schema-validatable
- self-describing through `kind`, `orc`, and `metadata`
- explicit about input contracts, output contracts, permissions, providers, artifacts, and policies
- stable enough for agents to edit incrementally

## Runtime/CLI conventions

The CLI should produce errors agents can act on.

Good error shape:

```json
{
  "error": {
    "code": "BLUEPRINT_STEP_MISSING_USES",
    "message": "Workflow step 'test' is missing required field 'uses'.",
    "path": "/workflow/2/uses",
    "suggestion": "Add a capability name such as 'shell.exec' or 'agent.code'."
  }
}
```

Useful commands for agents:

```bash
orc schema Blueprint
orc validate blueprint.orc.json --format json
orc normalize blueprint.orc.yaml > blueprint.orc.json
orc explain-error <error-code>
orc repair blueprint.orc.json
orc capabilities --format json
```

## Documentation conventions

Each major concept should eventually have:

- short definition
- canonical JSON example
- YAML projection example, if supported
- validation rules
- common errors
- repair guidance
- links to related concepts

## Open questions

- Should every package/directory have an `AGENTS.md`?
- Should `orc schema` output JSON Schema only, or also agent-oriented prose?
- Should examples include intentionally broken artifacts plus repair examples?
- Should the runtime expose a machine-readable help/index endpoint for agents?
