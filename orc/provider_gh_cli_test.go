package orc

import "testing"

func TestGHCLIProviderSupportsReadOnlyPRCapabilities(t *testing.T) {
	provider := GHCLIProvider{}
	for _, capability := range []string{"github.pr.list", "github.pr.diff", "github.pr.reviews.list", "github.pr.review_candidate"} {
		if !provider.Supports(capability) {
			t.Fatalf("expected gh-cli to support %s", capability)
		}
	}
	if provider.Supports("github.pr.review.create") {
		t.Fatal("did not expect gh-cli read-only provider to support review creation yet")
	}
}

func TestDefaultProviderRegistryResolvesGHCLI(t *testing.T) {
	registry := NewDefaultProviderRegistry()
	provider, err := registry.Resolve("github.pr.list", map[string]string{"github.pr.list": "gh-cli"})
	if err != nil {
		t.Fatal(err)
	}
	if provider.Name() != "gh-cli" {
		t.Fatalf("expected gh-cli, got %s", provider.Name())
	}
}

func TestGHCLIProviderRequiresRepository(t *testing.T) {
	_, err := GHCLIProvider{}.Invoke(ProviderContext{Capability: "github.pr.list"}, map[string]interface{}{"limit": 1})
	if err == nil {
		t.Fatal("expected missing repository to fail")
	}
}

func TestGHCLIIntInput(t *testing.T) {
	got, err := requiredIntInput(map[string]interface{}{"number": float64(123)}, "number")
	if err != nil {
		t.Fatal(err)
	}
	if got != 123 {
		t.Fatalf("expected 123, got %d", got)
	}
}
