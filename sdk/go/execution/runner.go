package execution

import (
	"os"
	"path/filepath"
	"strings"

	millwright "github.com/millwright-run/millwright/sdk/go"
)

// LocalRunner executes mw Blueprint and Factory artifacts using an in-process
// provider registry. It is the primary Go entrypoint for local execution; the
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

// RegisterProviderIfAbsent registers a provider only when no provider with the
// same name has already been registered.
func (r *LocalRunner) RegisterProviderIfAbsent(provider Provider) {
	r.ensureRegistry()
	r.registry.RegisterIfAbsent(provider)
}

// RegisterProviderFile loads a Provider artifact and registers it as a command provider.
func (r *LocalRunner) RegisterProviderFile(path string) error {
	provider, err := NewCommandProviderFromFile(path)
	if err != nil {
		return err
	}
	r.RegisterProvider(provider)
	return nil
}

// RegisterProvidersDir loads Provider artifacts from dir and registers them as command providers.
func (r *LocalRunner) RegisterProvidersDir(dir string) error {
	return r.registerProvidersDir(dir, false, false)
}

// RegisterProvidersDirIfAbsent loads Provider artifacts from dir without replacing
// providers that were already registered explicitly.
func (r *LocalRunner) RegisterProvidersDirIfAbsent(dir string) error {
	return r.registerProvidersDir(dir, true, true)
}

func (r *LocalRunner) registerProvidersDir(dir string, ifAbsent bool, ignoreMissing bool) error {
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		if ignoreMissing {
			return nil
		}
		return err
	} else if err != nil {
		return err
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if !strings.HasSuffix(name, ".mw.json") && !strings.HasSuffix(name, ".json") {
			continue
		}
		path := filepath.Join(dir, name)
		artifact, err := millwright.LoadArtifact(path)
		if err != nil {
			return err
		}
		kind, err := millwright.Kind(artifact)
		if err != nil || kind != "Provider" {
			continue
		}
		provider, err := NewCommandProviderFromFile(path)
		if err != nil {
			return err
		}
		if ifAbsent {
			r.RegisterProviderIfAbsent(provider)
		} else {
			r.RegisterProvider(provider)
		}
	}
	return nil
}

// RegisterFactoryLocalProviders loads Provider artifacts from a providers/
// directory next to the artifact being run, if that directory exists. Providers
// discovered this way do not replace explicitly registered providers.
func (r *LocalRunner) RegisterFactoryLocalProviders(artifactPath string) error {
	dir := filepath.Join(filepath.Dir(artifactPath), "providers")
	return r.RegisterProvidersDirIfAbsent(dir)
}

// RunFile creates and, unless RunOptions.NoExecute is true, executes a run for
// a Blueprint or Factory artifact at artifactPath.
func (r *LocalRunner) RunFile(artifactPath string, options RunOptions) (RunResult, error) {
	r.ensureRegistry()
	if err := r.RegisterFactoryLocalProviders(artifactPath); err != nil {
		return RunResult{}, err
	}
	return createRunWithRegistry(artifactPath, options, r.registry)
}

func (r *LocalRunner) ensureRegistry() {
	if r.registry.providers == nil {
		r.registry = NewDefaultProviderRegistry()
	}
}
