package orc

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// ClaudeCLIProvider implements agent capabilities by invoking the local claude CLI.
// It uses the caller's normal local Claude configuration and authentication.
type ClaudeCLIProvider struct{}

func (ClaudeCLIProvider) Name() string {
	return "claude-cli"
}

func (ClaudeCLIProvider) Supports(capability string) bool {
	return capability == "agent.review"
}

func (ClaudeCLIProvider) Invoke(ctx ProviderContext, input map[string]interface{}) (ProviderResult, error) {
	goal := optionalStringInput(input, "goal", "Review the provided context.")
	prompt, err := buildAgentReviewPrompt(input, goal)
	if err != nil {
		return ProviderResult{}, err
	}
	stdout, stderr, err := runClaudePrompt(ctx.ProviderConfig, prompt)
	outputs := map[string]interface{}{
		"body":      stdout,
		"summary":   firstNonEmptyLine(stdout),
		"stdout":    stdout,
		"stderr":    stderr,
		"exit_code": commandExitCode(err),
	}
	return ProviderResult{Outputs: outputs, Logs: stdout + stderr}, err
}

func buildAgentReviewPrompt(input map[string]interface{}, goal string) (string, error) {
	var b strings.Builder
	if skillText := collectSkillText(input); strings.TrimSpace(skillText) != "" {
		b.WriteString(skillText)
		b.WriteString("\n\n")
	}
	b.WriteString("# Task\n\n")
	b.WriteString(goal)
	b.WriteString("\n\n")
	b.WriteString("Return only the review body. Do not post, submit, comment on, approve, request changes on, or otherwise modify the PR.\n\n")
	context, _ := input["context"].(map[string]interface{})
	if len(context) > 0 {
		b.WriteString("# Context\n\n")
		for _, key := range sortedKeys(context) {
			if key == "diff" {
				continue
			}
			b.WriteString(fmt.Sprintf("%s: %v\n", key, context[key]))
		}
		b.WriteString("\n")
		if diff, _ := context["diff"].(string); diff != "" {
			b.WriteString("# Diff\n\n")
			b.WriteString(diff)
			if !strings.HasSuffix(diff, "\n") {
				b.WriteString("\n")
			}
		}
	}
	return b.String(), nil
}

func collectSkillText(input map[string]interface{}) string {
	skills, ok := input["skills"].([]interface{})
	if !ok {
		return ""
	}
	var parts []string
	for _, raw := range skills {
		switch skill := raw.(type) {
		case string:
			if strings.TrimSpace(skill) != "" {
				parts = append(parts, fmt.Sprintf("# Skill: %s", skill))
			}
		case map[string]interface{}:
			if text, _ := skill["text"].(string); strings.TrimSpace(text) != "" {
				parts = append(parts, text)
				continue
			}
			if path, _ := skill["file"].(string); strings.TrimSpace(path) != "" {
				if data, err := os.ReadFile(path); err == nil {
					parts = append(parts, string(data))
				}
				continue
			}
			if ref, _ := skill["ref"].(string); strings.TrimSpace(ref) != "" {
				parts = append(parts, fmt.Sprintf("# Skill: %s", ref))
			}
		}
	}
	return strings.Join(parts, "\n\n")
}

func runClaudePrompt(config map[string]interface{}, prompt string) (string, string, error) {
	command := optionalStringInput(config, "command", "claude")
	args := claudePromptArgs(config, prompt)
	return runClaudeCommand(command, args...)
}

var runClaudeCommand = func(command string, args ...string) (string, string, error) {
	cmd := exec.Command(command, args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	return stdout.String(), stderr.String(), err
}

func stringSliceInput(input map[string]interface{}, key string) []string {
	raw, ok := input[key].([]interface{})
	if !ok {
		return nil
	}
	values := []string{}
	for _, item := range raw {
		value, ok := item.(string)
		if ok {
			values = append(values, value)
		}
	}
	return values
}

func claudePromptArgs(config map[string]interface{}, prompt string) []string {
	args := stringSliceInput(config, "args")
	if len(args) == 0 {
		args = []string{"-p"}
	}
	hasPromptPlaceholder := false
	for i, arg := range args {
		if strings.Contains(arg, "{prompt}") {
			hasPromptPlaceholder = true
			args[i] = strings.ReplaceAll(arg, "{prompt}", prompt)
		}
	}
	if !hasPromptPlaceholder {
		args = append(args, prompt)
	}
	if model := optionalStringInput(config, "model", ""); strings.TrimSpace(model) != "" {
		args = append(args, "--model", model)
	}
	return args
}

func firstNonEmptyLine(value string) string {
	for _, line := range strings.Split(value, "\n") {
		line = strings.TrimSpace(line)
		if line != "" {
			return line
		}
	}
	return ""
}
