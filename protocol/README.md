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

- execution/reference helpers for its ecosystem
- runtime adapters for host systems
- builders/typed constructors for artifacts
- bootstrap/adapter generation for host systems

Each SDK should be self-contained for its ecosystem. The Go SDK currently includes shared execution/reference helpers under `sdk/go/execution/` and a Temporal adapter under `sdk/go/adapters/temporal/`; these are planned to move to `sdk/go/execution/` and `sdk/go/adapters/temporal/`.

## Conformance

`protocol/conformance/` holds language-neutral fixtures (valid/invalid artifacts + expected validation results) that SDKs run to prove baseline behavioral equivalence. See:

- `protocol/conformance/README.md`
- `protocol/conformance/expected.json`

Execution-level conformance fixtures exist under `protocol/conformance/execution/` and should be used by SDKs/adapters that implement execution semantics. See [docs/roadmap.md](../docs/roadmap.md).
