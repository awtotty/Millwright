# Go SDK

The Go SDK provides artifact loading, validation, normalization, inspection, provider helpers, shared execution semantics, and the Temporal adapter used by `mw run`.

Import paths:

```go
import millwright "github.com/millwright-run/millwright/sdk/go"
import "github.com/millwright-run/millwright/sdk/go/temporaladapter" // planned: sdk/go/adapters/temporal
```

## Artifact APIs

Use the root SDK package for protocol artifacts:

- `LoadArtifact(path)`
- `NormalizeArtifact(artifact)`
- `ValidateArtifact(artifact)`
- `Kind(artifact)`
- `MarshalCanonical(value)`

The canonical artifacts remain JSON; YAML is only an optional projection.

## Runtime adapter

Local execution should use the Temporal adapter. `mw run` does this automatically and starts a local Temporal dev server/worker when needed for local addresses.

Programmatic use:

```go
cfg := temporaladapter.DefaultConfig()
result, err := temporaladapter.RunLocal(ctx, cfg, temporaladapter.RunRequest{
    ArtifactPath: "factory.mw.json",
    BlueprintPath: "blueprint.mw.json",
    Blueprint: blueprint,
    Factory: factory,
    InputJSON: `{"repository":"OWNER/REPO"}`,
})
```

In most integrations, prefer invoking the CLI or embedding the Temporal adapter rather than using the old in-process execution entrypoints.

## Shared execution helpers

The `sdk/go/runner` package currently contains shared execution helpers used by the Temporal adapter and conformance tests. It is planned to move to `sdk/go/execution`:

- scheduling
- expression interpolation
- provider registry and command provider invocation
- read-only policy checks
- run artifact writing

These helpers are not intended to become a separate custom local workflow engine. New runtime behavior should be implemented as adapters.
