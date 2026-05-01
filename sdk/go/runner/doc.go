// Package runner is the Go SDK's in-process local runner for millwright
// blueprints and factories.
//
// It is a sub-package of the Go SDK
// (github.com/millwright-run/millwright/sdk/go) and is opt-in: artifact-only
// callers can import the parent package without pulling in execution code or
// providers.
//
// Typical use:
//
//	r := runner.NewLocalRunner()
//	r.RegisterProvider(myProvider)
//	result, err := r.RunFile("factory.mw.json", runner.RunOptions{
//	    InputJSON: `{"repository":"OWNER/REPO"}`,
//	    StepFunc:  runner.StepLogger(os.Stderr),
//	})
//
// The runner is intended for trusted local execution: developer machines,
// dogfood factories, and Go programs embedding millwright in-process. It is
// not a distributed production workflow platform; production scheduling,
// durable retries, and multi-tenant isolation should be handled by host
// systems.
package runner
