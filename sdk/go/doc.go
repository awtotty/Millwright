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
// Go execution/reference helpers are provided by
// github.com/millwright-run/millwright/sdk/go/execution. The default local
// runtime adapter is Temporal under
// github.com/millwright-run/millwright/sdk/go/adapters/temporal. Embedders
// that only need artifact APIs do not need to import those packages.
package millwright
