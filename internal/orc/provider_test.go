package orc

import "testing"

func TestDefaultProviderRegistryResolvesImplicitLocalShell(t *testing.T) {
	registry := NewDefaultProviderRegistry()
	provider, err := registry.Resolve("shell.exec", nil)
	if err != nil {
		t.Fatal(err)
	}
	if provider.Name() != "local-shell" {
		t.Fatalf("expected local-shell, got %s", provider.Name())
	}
}

func TestProviderRegistryRequiresFactoryBinding(t *testing.T) {
	registry := NewDefaultProviderRegistry()
	_, err := registry.Resolve("shell.exec", map[string]string{})
	if err == nil {
		t.Fatal("expected missing provider binding")
	}
	providerErr, ok := err.(*ProviderResolutionError)
	if !ok {
		t.Fatalf("expected ProviderResolutionError, got %T", err)
	}
	if providerErr.Code != "MISSING_PROVIDER_BINDING" {
		t.Fatalf("expected MISSING_PROVIDER_BINDING, got %s", providerErr.Code)
	}
}

func TestProviderRegistryRejectsUnsupportedProvider(t *testing.T) {
	registry := NewDefaultProviderRegistry()
	_, err := registry.Resolve("shell.exec", map[string]string{"shell.exec": "bad-shell"})
	if err == nil {
		t.Fatal("expected unsupported provider")
	}
	providerErr, ok := err.(*ProviderResolutionError)
	if !ok {
		t.Fatalf("expected ProviderResolutionError, got %T", err)
	}
	if providerErr.Code != "UNSUPPORTED_PROVIDER" {
		t.Fatalf("expected UNSUPPORTED_PROVIDER, got %s", providerErr.Code)
	}
}
