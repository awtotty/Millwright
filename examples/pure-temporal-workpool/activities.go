package main

import (
	"errors"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

func (a *Activities) PickWork(in RunInput) (WorkItem, error) {
	apiKey := os.Getenv("LINEAR_API_KEY")
	if apiKey == "" {
		return WorkItem{}, errors.New("LINEAR_API_KEY is required")
	}
	if in.TeamKey == "" {
		return WorkItem{}, errors.New("team_key is required")
	}
	if in.PlannedState == "" {
		in.PlannedState = "Planned"
	}
	issue, err := linearPickIssue(apiKey, in)
	if err != nil {
		return WorkItem{}, err
	}
	planDoc, attachmentURL, err := linearExtractPlan(apiKey, issue)
	if err != nil {
		return WorkItem{}, err
	}
	repoPath, err := parseRepoPath(planDoc)
	if err != nil {
		return WorkItem{}, err
	}
	branch := slug(issue.Identifier + "-" + issue.Title)
	item := WorkItem{ID: issue.ID, Identifier: issue.Identifier, Title: issue.Title, URL: issue.URL, RepoPath: repoPath, PlanDoc: planDoc, BranchName: branch, Attachment: attachmentURL, PlannedBody: issue.Description}
	log.Printf("pick_work selected=%s repo=%s", item.Identifier, item.RepoPath)
	return item, nil
}

func (a *Activities) ClaimWork(in RunInput, item WorkItem) error {
	apiKey := os.Getenv("LINEAR_API_KEY")
	state := in.InProgressState
	if state == "" {
		state = "In Progress"
	}
	return linearUpdateIssueState(apiKey, in.TeamKey, item.ID, state)
}

func (a *Activities) PrepareWorktree(in RunInput, item WorkItem) (WorkItem, error) {
	source := item.RepoPath
	if source == "" {
		return item, errors.New("repo_path is empty")
	}
	worktreePath := filepath.Join(os.TempDir(), "mw-worktrees", fmt.Sprintf("%s-%d", item.Identifier, time.Now().UnixNano()))
	if err := os.MkdirAll(filepath.Dir(worktreePath), 0755); err != nil {
		return item, err
	}
	cmd := exec.Command("git", "worktree", "add", "-B", item.BranchName, worktreePath, in.BaseBranch)
	cmd.Dir = source
	if out, err := cmd.CombinedOutput(); err != nil {
		return item, fmt.Errorf("git worktree add failed: %w: %s", err, string(out))
	}
	item.SourceRepoPath = source
	item.WorktreePath = worktreePath
	item.RepoPath = worktreePath
	log.Printf("prepared worktree=%s branch=%s", worktreePath, item.BranchName)
	return item, nil
}

func (a *Activities) Implement(in RunInput, item WorkItem, reviewComments string) error {
	if in.Model == "" {
		in.Model = "sonnet"
	}
	prompt := "Implement the plan in this repo."
	if reviewComments != "" {
		prompt += " Also address prior review comments:\n\n" + reviewComments
	}
	prompt += "\n\nPlan:\n" + item.PlanDoc + "\n\nDo not open a PR in this step."
	_, err := runClaude(item.RepoPath, in.Model, true, prompt)
	return err
}

func (a *Activities) Review(in RunInput, item WorkItem) (ReviewResult, error) {
	prompt := "Use Claude /pr-review in this repository. REQUIRED OUTPUT: first non-empty line exactly PASS or FAIL."
	out, err := runClaude(item.RepoPath, "opus", false, prompt)
	if err != nil {
		return ReviewResult{}, err
	}
	verdict := firstNonEmptyLine(out)
	if verdict != "PASS" && verdict != "FAIL" {
		return ReviewResult{}, fmt.Errorf("review output must start with PASS or FAIL, got: %q", verdict)
	}
	return ReviewResult{Verdict: verdict, Body: out}, nil
}

func (a *Activities) DraftPR(in RunInput, item WorkItem) (PRDraft, error) {
	if in.Model == "" {
		in.Model = "sonnet"
	}
	prompt := "Write pull request title and body for this work. Return JSON only with keys title and body."
	out, err := runClaude(item.RepoPath, in.Model, false, prompt)
	if err != nil {
		return PRDraft{}, err
	}
	return parsePRDraft(out)
}

func (a *Activities) PreparePRBranch(in RunInput, item WorkItem) error {
	checkout := exec.Command("git", "checkout", item.BranchName)
	checkout.Dir = item.RepoPath
	if out, err := checkout.CombinedOutput(); err != nil {
		return fmt.Errorf("git checkout failed: %w: %s", err, string(out))
	}
	add := exec.Command("git", "add", "-A")
	add.Dir = item.RepoPath
	if out, err := add.CombinedOutput(); err != nil {
		return fmt.Errorf("git add failed: %w: %s", err, string(out))
	}
	check := exec.Command("git", "diff", "--cached", "--quiet")
	check.Dir = item.RepoPath
	if err := check.Run(); err == nil {
		return errors.New("no staged changes to commit")
	}
	commit := exec.Command("git", "commit", "-m", fmt.Sprintf("%s: implementation updates", item.Identifier))
	commit.Dir = item.RepoPath
	if out, err := commit.CombinedOutput(); err != nil {
		return fmt.Errorf("git commit failed: %w: %s", err, string(out))
	}
	push := exec.Command("git", "push", "-u", "origin", item.BranchName)
	push.Dir = item.RepoPath
	if out, err := push.CombinedOutput(); err != nil {
		return fmt.Errorf("git push failed: %w: %s", err, string(out))
	}
	return nil
}

func (a *Activities) OpenPR(in RunInput, item WorkItem, draft PRDraft) (string, error) {
	cmd := exec.Command("gh", "pr", "create", "--base", in.BaseBranch, "--head", item.BranchName, "--title", draft.Title, "--body", draft.Body)
	cmd.Dir = item.RepoPath
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("gh pr create failed: %w: %s", err, string(out))
	}
	url := string(out)
	url = firstNonEmptyLine(url)
	if url == "" {
		return "", errors.New("gh pr create returned empty URL")
	}
	return url, nil
}

func (a *Activities) Finalize(in RunInput, item WorkItem, prURL string) error {
	defer func() {
		if item.WorktreePath != "" {
			cmd := exec.Command("git", "worktree", "remove", "--force", item.WorktreePath)
			if item.SourceRepoPath != "" {
				cmd.Dir = item.SourceRepoPath
			}
			if out, err := cmd.CombinedOutput(); err != nil {
				log.Printf("warning: failed to cleanup worktree %s: %v: %s", item.WorktreePath, err, string(out))
			}
		}
	}()
	if in.DryRun {
		log.Printf("finalize dry_run=true ticket=%s", item.Identifier)
		return nil
	}
	apiKey := os.Getenv("LINEAR_API_KEY")
	state := in.InReviewState
	if state == "" {
		state = "In Review"
	}
	if err := linearUpdateIssueState(apiKey, in.TeamKey, item.ID, state); err != nil {
		return err
	}
	return linearCommentPR(apiKey, item.ID, prURL)
}
