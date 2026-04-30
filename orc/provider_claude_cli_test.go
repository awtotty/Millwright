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
	provider, _, err := registry.Resolve("agent.review", map[string]ProviderBinding{"agent.review": {Provider: "claude-cli"}})
	if err != nil {
		t.Fatal(err)
	}
	if provider.Name() != "claude-cli" {
		t.Fatalf("expected claude-cli, got %s", provider.Name())
	}
}

func TestClaudeCLIProviderUsesProviderConfig(t *testing.T) {
	old := runClaudeCommand
	defer func() { runClaudeCommand = old }()
	var gotCommand string
	var gotArgs []string
	runClaudeCommand = func(command string, args ...string) (string, string, error) {
		gotCommand = command
		gotArgs = append([]string{}, args...)
		return "review body", "", nil
	}

	result, err := ClaudeCLIProvider{}.Invoke(ProviderContext{ProviderConfig: map[string]interface{}{
		"command": "custom-claude",
		"args":    []interface{}{"--print", "{prompt}"},
		"model":   "review-model",
	}}, map[string]interface{}{"goal": "Review this."})
	if err != nil {
		t.Fatal(err)
	}
	if gotCommand != "custom-claude" {
		t.Fatalf("expected custom command, got %q", gotCommand)
	}
	if len(gotArgs) < 4 || gotArgs[0] != "--print" || gotArgs[len(gotArgs)-2] != "--model" || gotArgs[len(gotArgs)-1] != "review-model" {
		t.Fatalf("unexpected claude args: %#v", gotArgs)
	}
	if !strings.Contains(gotArgs[1], "Review this.") {
		t.Fatalf("expected prompt placeholder replacement, got %#v", gotArgs)
	}
	if result.Outputs["body"] != "review body" {
		t.Fatalf("expected review body output, got %#v", result.Outputs)
	}
}

func TestClaudePromptArgsDefaultsToPrintPrompt(t *testing.T) {
	args := claudePromptArgs(nil, "hello")
	if len(args) != 2 || args[0] != "-p" || args[1] != "hello" {
		t.Fatalf("unexpected default args: %#v", args)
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
