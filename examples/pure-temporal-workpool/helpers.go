package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os/exec"
	"regexp"
	"strings"
)

func fetchURL(url, apiKey string) (string, error) {
	req, _ := http.NewRequest(http.MethodGet, url, nil)
	if apiKey != "" {
		req.Header.Set("Authorization", apiKey)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()
	if res.StatusCode >= 300 {
		return "", fmt.Errorf("http %d", res.StatusCode)
	}
	b, _ := io.ReadAll(res.Body)
	return string(b), nil
}

func runClaude(repoPath, model string, skipPerm bool, prompt string) (string, error) {
	args := []string{"-p"}
	if skipPerm {
		args = append(args, "--dangerously-skip-permissions")
	}
	if model != "" {
		args = append(args, "--model", model)
	}
	args = append(args, prompt)
	cmd := exec.Command("claude", args...)
	cmd.Dir = repoPath
	var out, stderr bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("claude failed: %w: %s", err, stderr.String())
	}
	return out.String(), nil
}

func parsePRDraft(s string) (PRDraft, error) {
	cand := strings.TrimSpace(s)
	if strings.HasPrefix(cand, "```") {
		cand = strings.TrimPrefix(cand, "```json")
		cand = strings.TrimPrefix(cand, "```")
		cand = strings.TrimSuffix(cand, "```")
		cand = strings.TrimSpace(cand)
	}
	var d PRDraft
	if err := json.Unmarshal([]byte(cand), &d); err != nil {
		return PRDraft{}, err
	}
	if strings.TrimSpace(d.Title) == "" || strings.TrimSpace(d.Body) == "" {
		return PRDraft{}, errors.New("title/body required")
	}
	return d, nil
}

func firstMarkdownLink(s string) string {
	re := regexp.MustCompile(`\((https?://[^)]+)\)`)
	m := re.FindStringSubmatch(s)
	if len(m) > 1 {
		return m[1]
	}
	return ""
}

func firstNonEmptyLine(s string) string {
	for _, ln := range strings.Split(strings.ReplaceAll(s, "\r", ""), "\n") {
		ln = strings.TrimSpace(ln)
		if ln != "" {
			return ln
		}
	}
	return ""
}

func slug(s string) string {
	s = strings.ToLower(s)
	s = regexp.MustCompile(`[^a-z0-9]+`).ReplaceAllString(s, "-")
	s = strings.Trim(s, "-")
	if s == "" {
		return "ticket"
	}
	return s
}
