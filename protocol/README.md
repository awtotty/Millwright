# Protocol

This directory is the cross-language contract for millwright. SDKs in any language validate against the schemas here.

```text
protocol/
  schemas/         canonical JSON Schemas (Blueprint, Factory, Provider, Run, shared)
```

## Canonical schemas

`protocol/schemas/` is the source of truth for artifact shapes. SDKs MUST validate artifacts against these schemas.

The Go SDK keeps a byte-identical copy under `sdk/go/schemas/` for `go:embed`, since Go's `//go:embed` directive cannot reach files outside its package directory. A drift test (`sdk/go/schemas_drift_test.go`) fails if the two trees diverge. When updating schemas, edit `protocol/schemas/` and copy to `sdk/go/schemas/`.

Other-language SDKs are expected to embed (or otherwise ship) the same schemas in whatever way suits their build system. The canonical edit point is always `protocol/schemas/`.

## Versioning

The schema version lives in the `millwright` field of every artifact and in the `$id` of each schema. The current version is `0.1`. Breaking changes to schemas advance the version; SDKs declare which versions they support.

## SDK contract

An SDK in any language SHOULD provide:

- artifact loading (JSON, optionally YAML)
- validation against the schemas in `protocol/schemas/`
- normalization (filling defaults defined by the protocol)
- inspection (extracting kind, capabilities, providers, steps)

An SDK MAY provide:

- a local runner for in-process execution (per-language decision)
- builders/typed constructors for artifacts
- bootstrap/adapter generation for host systems

Whether an SDK ships a runner is a per-language decision driven by what that language's users need. The Go SDK ships one (`sdk/go/runner/`); other SDKs decide independently.

## Conformance

`protocol/conformance/` holds language-neutral fixtures (valid/invalid artifacts + expected validation results) that SDKs run to prove baseline behavioral equivalence. See:

- `protocol/conformance/README.md`
- `protocol/conformance/expected.json`

Execution-level conformance fixtures are planned as follow-up milestones. See [docs/roadmap.md](../docs/roadmap.md).
