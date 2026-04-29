package orc

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestClaudeCLIProviderSupportsAgentReview(t *testing.T) {
	provider := ClaudeCLIProvider{}
	if !provider.Supports("agent.review") {
		t.Fatal("expected claude-cli to support agent.review")
	}
	if provider.Supports("agent.code") {
		t.Fatal("did not expect claude-cli to support agent.code yet")
	}
}

func TestDefaultProviderRegistryResolvesClaudeCLI(t *testing.T) {
	registry := NewDefaultProviderRegistry()
	provider, err := registry.Resolve("agent.review", map[string]string{"agent.review": "claude-cli"})
	if err != nil {
		t.Fatal(err)
	}
	if provider.Name() != "claude-cli" {
		t.Fatalf("expected claude-cli, got %s", provider.Name())
	}
}

func TestClaudeCLIProviderSkipsWhenDisabled(t *testing.T) {
	result, err := ClaudeCLIProvider{}.Invoke(ProviderContext{Capability: "agent.review"}, map[string]interface{}{"enabled": false})
	if err != nil {
		t.Fatal(err)
	}
	if result.Outputs["summary"] != "skipped" {
		t.Fatalf("expected skipped summary, got %#v", result.Outputs["summary"])
	}
}

func TestBuildAgentReviewPromptIncludesSkillFileAndContext(t *testing.T) {
	dir := t.TempDir()
	skillPath := filepath.Join(dir, "review.md")
	if err := os.WriteFile(skillPath, []byte("# Review Skill\nBe careful."), 0644); err != nil {
		t.Fatal(err)
	}
	prompt, err := buildAgentReviewPrompt(map[string]interface{}{
		"goal": "Review this PR.",
		"skills": []interface{}{
			map[string]interface{}{"file": skillPath},
		},
		"context": map[string]interface{}{
			"repository": "OWNER/REPO",
			"pr_number":  float64(123),
			"diff":       "diff --git a/file b/file",
		},
	}, "Review this PR.")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"# Review Skill", "Review this PR.", "repository: OWNER/REPO", "pr_number: 123", "diff --git"} {
		if !strings.Contains(prompt, want) {
			t.Fatalf("expected prompt to contain %q:\n%s", want, prompt)
		}
	}
}
