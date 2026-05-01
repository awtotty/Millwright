// Package millwright is the Go SDK for the millwright protocol.
//
// The protocol is defined by the JSON Schemas under protocol/schemas/ and the
// docs in this repository. This package is the Go-language SDK for loading,
// validating, normalizing, and inspecting protocol artifacts (Blueprint,
// Factory, Provider, Run).
//
// Typical use:
//
//	artifact, err := millwright.LoadArtifact("factory.mw.json")
//	if err != nil { /* ... */ }
//	if err := millwright.ValidateArtifact(artifact); err != nil { /* ... */ }
//	normalized := millwright.NormalizeArtifact(artifact)
//	inspection, err := millwright.InspectArtifact(normalized)
//
// In-process execution of blueprints and factories is provided by the runner
// sub-package: github.com/millwright-run/millwright/sdk/go/runner. Embedders
// that only need to read or validate artifacts do not need to import runner.
package millwright
