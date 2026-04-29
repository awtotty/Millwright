package orc

import "testing"

func TestGHCLIProviderSupportsPRCapabilities(t *testing.T) {
	provider := GHCLIProvider{}
	for _, capability := range []string{"github.pr.list", "github.pr.diff", "github.pr.reviews.list", "github.pr.review_candidate", "github.pr.review.create"} {
		if !provider.Supports(capability) {
			t.Fatalf("expected gh-cli to support %s", capability)
		}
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

func TestGHCLIReviewCreateSkipsWhenDisabled(t *testing.T) {
	result, err := GHCLIProvider{}.Invoke(ProviderContext{Capability: "github.pr.review.create"}, map[string]interface{}{
		"enabled":         false,
		"candidate_found": true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.Outputs["posted"] != false || result.Outputs["skip_reason"] != "posting disabled" || result.Outputs["status"] != "review_generated" {
		t.Fatalf("unexpected outputs: %#v", result.Outputs)
	}
}

func TestGHCLIReviewCreateInvokesGHWhenEnabled(t *testing.T) {
	old := runGHCommand
	defer func() { runGHCommand = old }()
	var gotArgs []string
	runGHCommand = func(args ...string) (string, string, error) {
		gotArgs = append([]string{}, args...)
		return "posted", "", nil
	}
	result, err := GHCLIProvider{}.Invoke(ProviderContext{Capability: "github.pr.review.create"}, map[string]interface{}{
		"enabled":         true,
		"candidate_found": true,
		"repository":      "OWNER/REPO",
		"number":          float64(123),
		"body":            "review body",
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.Outputs["posted"] != true {
		t.Fatalf("expected posted true, got %#v", result.Outputs)
	}
	want := []string{"pr", "review", "123", "--repo", "OWNER/REPO", "--body", "review body", "--comment"}
	if len(gotArgs) != len(want) {
		t.Fatalf("unexpected gh args: %#v", gotArgs)
	}
	for i := range want {
		if gotArgs[i] != want[i] {
			t.Fatalf("unexpected gh args: got %#v want %#v", gotArgs, want)
		}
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
