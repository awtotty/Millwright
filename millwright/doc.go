// Package mw provides the Go SDK for loading, validating, inspecting, and
// locally running mw protocol artifacts.
//
// The protocol is defined by the JSON Schemas and documentation in this
// repository. This package is a reference SDK, not the protocol source of truth.
//
// Common SDK entrypoints include:
//
//	artifact, err := millwright.LoadArtifact("factory.mw.json")
//	err = millwright.ValidateArtifact(artifact)
//	normalized := millwright.NormalizeArtifact(artifact)
//
// Local execution is exposed through LocalRunner:
//
//	runner := millwright.NewLocalRunner()
//	runner.RegisterProvider(myProvider)
//	result, err := runner.RunFile("factory.mw.json", millwright.RunOptions{
//		InputJSON: `{"repository":"OWNER/REPO"}`,
//	})
//
// The cmd/mw CLI is intentionally a thin wrapper around this package.
package millwright
