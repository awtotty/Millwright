// Package runner contains shared execution semantics and provider helpers for
// Millwright adapters.
//
// The public in-process runner entrypoints are retained for reference and
// conformance tests, but local product execution now goes through the Temporal
// adapter. New runtime behavior should be implemented as adapters rather than
// by expanding this package into a custom workflow engine.
package execution
