package main

const WorkflowName = "pure.linear_to_pr.run"

type RunInput struct {
	FactoryName     string `json:"factory_name"`
	Ticket          string `json:"ticket,omitempty"`
	TeamKey         string `json:"team_key"`
	PlannedState    string `json:"planned_state"`
	InProgressState string `json:"in_progress_state"`
	InReviewState   string `json:"in_review_state"`
	BaseBranch      string `json:"base_branch"`
	DryRun          bool   `json:"dry_run"`
	Model           string `json:"model"`
}

type WorkItem struct {
	ID             string `json:"id"`
	Identifier     string `json:"identifier"`
	Title          string `json:"title"`
	URL            string `json:"url"`
	RepoPath       string `json:"repo_path"`
	SourceRepoPath string `json:"source_repo_path,omitempty"`
	WorktreePath   string `json:"worktree_path,omitempty"`
	PlanDoc        string `json:"plan_doc"`
	BranchName     string `json:"branch_name"`
	Attachment     string `json:"attachment_url,omitempty"`
	PlannedBody    string `json:"planned_body,omitempty"`
}

type ReviewResult struct {
	Verdict string `json:"verdict"`
	Body    string `json:"body"`
}

type PRDraft struct {
	Title string `json:"title"`
	Body  string `json:"body"`
}

type Activities struct{}
