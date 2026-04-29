// Package orc provides the Go SDK for loading, validating, inspecting, and
// locally running orc protocol artifacts.
//
// The protocol is defined by the JSON Schemas and documentation in this
// repository. This package is a reference SDK, not the protocol source of truth.
//
// Common SDK entrypoints include:
//
//	artifact, err := orc.LoadArtifact("factory.orc.json")
//	err = orc.ValidateArtifact(artifact)
//	normalized := orc.NormalizeArtifact(artifact)
//
// Local execution is exposed through LocalRunner:
//
//	runner := orc.NewLocalRunner()
//	runner.RegisterProvider(myProvider)
//	result, err := runner.RunFile("factory.orc.json", orc.RunOptions{
//		InputJSON: `{"repository":"OWNER/REPO"}`,
//	})
//
// The cmd/orc CLI is intentionally a thin wrapper around this package.
package orc
