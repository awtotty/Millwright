package orc

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
)

// GHCLIProvider implements GitHub capabilities by invoking the local gh CLI.
// It uses the caller's normal gh authentication and configuration.
type GHCLIProvider struct{}

func (GHCLIProvider) Name() string {
	return "gh-cli"
}

func (GHCLIProvider) Supports(capability string) bool {
	switch capability {
	case "github.pr.list", "github.pr.diff", "github.pr.reviews.list":
		return true
	default:
		return false
	}
}

func (p GHCLIProvider) Invoke(ctx ProviderContext, input map[string]interface{}) (ProviderResult, error) {
	switch ctx.Capability {
	case "github.pr.list":
		return p.listPullRequests(input)
	case "github.pr.diff":
		return p.pullRequestDiff(input)
	case "github.pr.reviews.list":
		return p.listPullRequestReviews(input)
	default:
		return ProviderResult{}, fmt.Errorf("gh-cli does not support capability %s", ctx.Capability)
	}
}

func (GHCLIProvider) listPullRequests(input map[string]interface{}) (ProviderResult, error) {
	repository, err := requiredStringInput(input, "repository")
	if err != nil {
		return ProviderResult{}, err
	}
	state := optionalStringInput(input, "state", "open")
	limit := optionalIntInput(input, "limit", 30)
	stdout, stderr, err := runGH("pr", "list", "--repo", repository, "--state", state, "--limit", strconv.Itoa(limit), "--json", "number,url,title,author,state")
	outputs := map[string]interface{}{"stdout": stdout, "stderr": stderr, "exit_code": commandExitCode(err)}
	if err != nil {
		return ProviderResult{Outputs: outputs, Logs: stdout + stderr}, err
	}
	var raw []struct {
		Number float64 `json:"number"`
		URL    string  `json:"url"`
		Title  string  `json:"title"`
		Author struct {
			Login string `json:"login"`
		} `json:"author"`
		State string `json:"state"`
	}
	if err := json.Unmarshal([]byte(stdout), &raw); err != nil {
		return ProviderResult{Outputs: outputs, Logs: stdout + stderr}, fmt.Errorf("parse gh pr list output: %w", err)
	}
	prs := make([]interface{}, 0, len(raw))
	for _, pr := range raw {
		prs = append(prs, map[string]interface{}{
			"number": pr.Number,
			"url":    pr.URL,
			"title":  pr.Title,
			"author": pr.Author.Login,
			"state":  pr.State,
		})
	}
	outputs["pull_requests"] = prs
	outputs["count"] = float64(len(prs))
	return ProviderResult{Outputs: outputs, Logs: stdout + stderr}, nil
}

func (GHCLIProvider) pullRequestDiff(input map[string]interface{}) (ProviderResult, error) {
	repository, err := requiredStringInput(input, "repository")
	if err != nil {
		return ProviderResult{}, err
	}
	number, err := requiredIntInput(input, "number")
	if err != nil {
		return ProviderResult{}, err
	}
	stdout, stderr, err := runGH("pr", "diff", strconv.Itoa(number), "--repo", repository)
	outputs := map[string]interface{}{"stdout": stdout, "stderr": stderr, "exit_code": commandExitCode(err)}
	if err != nil {
		return ProviderResult{Outputs: outputs, Logs: stdout + stderr}, err
	}
	outputs["diff"] = stdout
	return ProviderResult{Outputs: outputs, Logs: stdout + stderr}, nil
}

func (GHCLIProvider) listPullRequestReviews(input map[string]interface{}) (ProviderResult, error) {
	repository, err := requiredStringInput(input, "repository")
	if err != nil {
		return ProviderResult{}, err
	}
	number, err := requiredIntInput(input, "number")
	if err != nil {
		return ProviderResult{}, err
	}
	stdout, stderr, err := runGH("api", fmt.Sprintf("repos/%s/pulls/%d/reviews", repository, number))
	outputs := map[string]interface{}{"stdout": stdout, "stderr": stderr, "exit_code": commandExitCode(err)}
	if err != nil {
		return ProviderResult{Outputs: outputs, Logs: stdout + stderr}, err
	}
	var raw []struct {
		ID    float64 `json:"id"`
		State string  `json:"state"`
		User  struct {
			Login string `json:"login"`
		} `json:"user"`
		SubmittedAt string `json:"submitted_at"`
	}
	if err := json.Unmarshal([]byte(stdout), &raw); err != nil {
		return ProviderResult{Outputs: outputs, Logs: stdout + stderr}, fmt.Errorf("parse gh reviews output: %w", err)
	}
	reviews := make([]interface{}, 0, len(raw))
	for _, review := range raw {
		reviews = append(reviews, map[string]interface{}{
			"id":           review.ID,
			"author":       review.User.Login,
			"state":        review.State,
			"submitted_at": review.SubmittedAt,
		})
	}
	outputs["reviews"] = reviews
	outputs["count"] = float64(len(reviews))
	return ProviderResult{Outputs: outputs, Logs: stdout + stderr}, nil
}

func runGH(args ...string) (string, string, error) {
	cmd := exec.Command("gh", args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	return stdout.String(), stderr.String(), err
}

func commandExitCode(err error) int {
	if err == nil {
		return 0
	}
	if exitErr, ok := err.(*exec.ExitError); ok {
		return exitErr.ExitCode()
	}
	return 1
}

func requiredStringInput(input map[string]interface{}, key string) (string, error) {
	value, _ := input[key].(string)
	if strings.TrimSpace(value) == "" {
		return "", fmt.Errorf("missing required input %s", key)
	}
	return value, nil
}

func optionalStringInput(input map[string]interface{}, key, fallback string) string {
	value, _ := input[key].(string)
	if strings.TrimSpace(value) == "" {
		return fallback
	}
	return value
}

func requiredIntInput(input map[string]interface{}, key string) (int, error) {
	value, ok := input[key]
	if !ok {
		return 0, fmt.Errorf("missing required input %s", key)
	}
	return intInput(value, key)
}

func optionalIntInput(input map[string]interface{}, key string, fallback int) int {
	value, ok := input[key]
	if !ok {
		return fallback
	}
	parsed, err := intInput(value, key)
	if err != nil {
		return fallback
	}
	return parsed
}

func intInput(value interface{}, key string) (int, error) {
	switch v := value.(type) {
	case int:
		return v, nil
	case int64:
		return int(v), nil
	case float64:
		return int(v), nil
	case string:
		parsed, err := strconv.Atoi(v)
		if err != nil {
			return 0, fmt.Errorf("input %s must be an integer", key)
		}
		return parsed, nil
	default:
		return 0, fmt.Errorf("input %s must be an integer", key)
	}
}
