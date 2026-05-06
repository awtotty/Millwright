package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"sort"
	"strings"
)

type linearIssue struct {
	ID          string
	Identifier  string
	Title       string
	URL         string
	Priority    float64
	Description string
	Attachments []struct {
		URL string `json:"url"`
	}
}

func linearPickIssue(apiKey string, in RunInput) (linearIssue, error) {
	if in.Ticket != "" {
		q := `query($identifier:String!){ issue(id: $identifier){ id identifier title url priority description attachments(first:20){ nodes{ url } } } }`
		var resp struct {
			Issue *struct {
				ID          string  `json:"id"`
				Identifier  string  `json:"identifier"`
				Title       string  `json:"title"`
				URL         string  `json:"url"`
				Priority    float64 `json:"priority"`
				Description string  `json:"description"`
				Attachments struct {
					Nodes []struct{ URL string `json:"url"` } `json:"nodes"`
				} `json:"attachments"`
			} `json:"issue"`
		}
		if err := linearGraphQL(apiKey, q, map[string]any{"identifier": in.Ticket}, &resp); err != nil {
			return linearIssue{}, err
		}
		if resp.Issue == nil {
			return linearIssue{}, fmt.Errorf("ticket not found: %s", in.Ticket)
		}
		return linearIssue{ID: resp.Issue.ID, Identifier: resp.Issue.Identifier, Title: resp.Issue.Title, URL: resp.Issue.URL, Priority: resp.Issue.Priority, Description: resp.Issue.Description, Attachments: resp.Issue.Attachments.Nodes}, nil
	}
	q := `query($teamKey:String!,$stateName:String!){ issues(first:50, filter:{ team:{key:{eq:$teamKey}}, state:{name:{eq:$stateName}}}){ nodes{ id identifier title url priority description attachments(first:20){ nodes{ url } } } } }`
	var resp struct {
		Issues struct {
			Nodes []struct {
				ID          string  `json:"id"`
				Identifier  string  `json:"identifier"`
				Title       string  `json:"title"`
				URL         string  `json:"url"`
				Priority    float64 `json:"priority"`
				Description string  `json:"description"`
				Attachments struct {
					Nodes []struct{ URL string `json:"url"` } `json:"nodes"`
				} `json:"attachments"`
			} `json:"nodes"`
		} `json:"issues"`
	}
	if err := linearGraphQL(apiKey, q, map[string]any{"teamKey": in.TeamKey, "stateName": in.PlannedState}, &resp); err != nil {
		return linearIssue{}, err
	}
	if len(resp.Issues.Nodes) == 0 {
		return linearIssue{}, errors.New("no planned issues found")
	}
	sort.Slice(resp.Issues.Nodes, func(i, j int) bool { return resp.Issues.Nodes[i].Priority > resp.Issues.Nodes[j].Priority })
	n := resp.Issues.Nodes[0]
	return linearIssue{ID: n.ID, Identifier: n.Identifier, Title: n.Title, URL: n.URL, Priority: n.Priority, Description: n.Description, Attachments: n.Attachments.Nodes}, nil
}

func linearExtractPlan(apiKey string, issue linearIssue) (string, string, error) {
	if len(issue.Attachments) > 0 && issue.Attachments[0].URL != "" {
		u := issue.Attachments[0].URL
		if s, err := fetchURL(u, ""); err == nil && strings.TrimSpace(s) != "" {
			return s, u, nil
		}
		if s, err := fetchURL(u, apiKey); err == nil && strings.TrimSpace(s) != "" {
			return s, u, nil
		}
	}
	desc := issue.Description
	if link := firstMarkdownLink(desc); link != "" {
		if s, err := fetchURL(link, ""); err == nil && strings.TrimSpace(s) != "" {
			return s, link, nil
		}
		if s, err := fetchURL(link, apiKey); err == nil && strings.TrimSpace(s) != "" {
			return s, link, nil
		}
	}
	if strings.TrimSpace(desc) == "" {
		return "", "", errors.New("no readable plan found in attachments or description")
	}
	return desc, "", nil
}

func parseRepoPath(plan string) (string, error) {
	re := regexp.MustCompile(`(?im)^\s*(repo_path|repo|repository)\s*:\s*(.+?)\s*$`)
	m := re.FindStringSubmatch(plan)
	if len(m) < 3 {
		return "", errors.New("plan must include repo_path:/repo:/repository: line")
	}
	p := strings.Trim(strings.TrimSpace(m[2]), "`\"'")
	if p == "" {
		return "", errors.New("repo path is empty")
	}
	return p, nil
}

func linearUpdateIssueState(apiKey, teamKey, issueID, stateName string) error {
	stateID, err := linearResolveStateID(apiKey, teamKey, stateName)
	if err != nil {
		return err
	}
	q := `mutation($issueId:String!,$stateId:String!){ issueUpdate(id:$issueId, input:{stateId:$stateId}){ success } }`
	var out struct{ IssueUpdate struct{ Success bool `json:"success"` } `json:"issueUpdate"` }
	if err := linearGraphQL(apiKey, q, map[string]any{"issueId": issueID, "stateId": stateID}, &out); err != nil {
		return err
	}
	if !out.IssueUpdate.Success {
		return errors.New("issueUpdate returned success=false")
	}
	return nil
}

func linearResolveStateID(apiKey, teamKey, stateName string) (string, error) {
	q := `query($teamKey:String!){ teams(filter:{key:{eq:$teamKey}}){ nodes{ states{ nodes{ id name } } } } }`
	var out struct {
		Teams struct {
			Nodes []struct {
				States struct {
					Nodes []struct {
						ID   string `json:"id"`
						Name string `json:"name"`
					} `json:"nodes"`
				} `json:"states"`
			} `json:"nodes"`
		} `json:"teams"`
	}
	if err := linearGraphQL(apiKey, q, map[string]any{"teamKey": teamKey}, &out); err != nil {
		return "", err
	}
	if len(out.Teams.Nodes) == 0 {
		return "", errors.New("team not found")
	}
	for _, s := range out.Teams.Nodes[0].States.Nodes {
		if s.Name == stateName {
			return s.ID, nil
		}
	}
	return "", fmt.Errorf("state not found: %s", stateName)
}

func linearCommentPR(apiKey, issueID, prURL string) error {
	q := `mutation($issueId:String!,$body:String!){ commentCreate(input:{issueId:$issueId, body:$body}){ success } }`
	var out struct{ CommentCreate struct{ Success bool `json:"success"` } `json:"commentCreate"` }
	if err := linearGraphQL(apiKey, q, map[string]any{"issueId": issueID, "body": "PR opened: " + prURL}, &out); err != nil {
		return err
	}
	if !out.CommentCreate.Success {
		return errors.New("commentCreate returned success=false")
	}
	return nil
}

func linearGraphQL(apiKey, query string, vars map[string]any, out any) error {
	payload, _ := json.Marshal(map[string]any{"query": query, "variables": vars})
	req, _ := http.NewRequest(http.MethodPost, "https://api.linear.app/graphql", bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", apiKey)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	body, _ := io.ReadAll(res.Body)
	var env struct {
		Data   json.RawMessage `json:"data"`
		Errors []struct {
			Message string `json:"message"`
		} `json:"errors"`
	}
	if err := json.Unmarshal(body, &env); err != nil {
		return err
	}
	if len(env.Errors) > 0 {
		return errors.New(env.Errors[0].Message)
	}
	if out == nil {
		return nil
	}
	return json.Unmarshal(env.Data, out)
}
