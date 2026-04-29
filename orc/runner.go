package orc

// LocalRunner executes orc Blueprint and Factory artifacts using an in-process
// provider registry. It is the primary SDK entrypoint for local execution; the
// CLI is a thin wrapper around this type.
type LocalRunner struct {
	registry ProviderRegistry
}

// NewLocalRunner creates a local runner with the default providers registered.
func NewLocalRunner() *LocalRunner {
	return &LocalRunner{registry: NewDefaultProviderRegistry()}
}

// RegisterProvider registers or replaces a provider for this runner.
func (r *LocalRunner) RegisterProvider(provider Provider) {
	r.ensureRegistry()
	r.registry.Register(provider)
}

// RunFile creates and, unless RunOptions.NoExecute is true, executes a run for
// a Blueprint or Factory artifact at artifactPath.
func (r *LocalRunner) RunFile(artifactPath string, options RunOptions) (RunResult, error) {
	r.ensureRegistry()
	return createRunWithRegistry(artifactPath, options, r.registry)
}

func (r *LocalRunner) ensureRegistry() {
	if r.registry.providers == nil {
		r.registry = NewDefaultProviderRegistry()
	}
}
