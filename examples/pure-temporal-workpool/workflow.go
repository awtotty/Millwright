package main

import (
	"errors"
	"time"

	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"
)

func FactoryWorkflow(ctx workflow.Context, in RunInput) error {
	ao := workflow.ActivityOptions{
		StartToCloseTimeout: 2 * time.Hour,
		RetryPolicy: &temporal.RetryPolicy{
			MaximumAttempts: 2,
			InitialInterval: 2 * time.Second,
		},
	}
	ctx = workflow.WithActivityOptions(ctx, ao)

	var item WorkItem
	if err := workflow.ExecuteActivity(ctx, "pick_work", in).Get(ctx, &item); err != nil {
		return err
	}
	if err := workflow.ExecuteActivity(ctx, "claim_work", in, item).Get(ctx, nil); err != nil {
		return err
	}
	if err := workflow.ExecuteActivity(ctx, "prepare_worktree", in, item).Get(ctx, &item); err != nil {
		return err
	}

	reviewComments := ""
	for i := 0; i < 3; i++ {
		if err := workflow.ExecuteActivity(ctx, "implement", in, item, reviewComments).Get(ctx, nil); err != nil {
			return err
		}
		var review ReviewResult
		if err := workflow.ExecuteActivity(ctx, "review", in, item).Get(ctx, &review); err != nil {
			return err
		}
		if review.Verdict == "PASS" {
			break
		}
		reviewComments = review.Body
		if i == 2 {
			return errors.New("max review iterations exceeded")
		}
	}

	var draft PRDraft
	if err := workflow.ExecuteActivity(ctx, "draft_pr", in, item).Get(ctx, &draft); err != nil {
		return err
	}
	prURL := ""
	if !in.DryRun {
		if err := workflow.ExecuteActivity(ctx, "prepare_pr_branch", in, item).Get(ctx, nil); err != nil {
			return err
		}
		if err := workflow.ExecuteActivity(ctx, "open_pr", in, item, draft).Get(ctx, &prURL); err != nil {
			return err
		}
	}
	return workflow.ExecuteActivity(ctx, "finalize", in, item, prURL).Get(ctx, nil)
}
