package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"go.temporal.io/sdk/activity"
	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/worker"
	"go.temporal.io/sdk/workflow"
)

func runWorker(cfg client.Options, taskQueue string) error {
	c, err := client.Dial(cfg)
	if err != nil {
		return err
	}
	defer c.Close()

	w := worker.New(c, taskQueue, worker.Options{})
	a := &Activities{}
	w.RegisterWorkflowWithOptions(FactoryWorkflow, workflow.RegisterOptions{Name: WorkflowName})
	w.RegisterActivityWithOptions(a.PickWork, activity.RegisterOptions{Name: "pick_work"})
	w.RegisterActivityWithOptions(a.ClaimWork, activity.RegisterOptions{Name: "claim_work"})
	w.RegisterActivityWithOptions(a.PrepareWorktree, activity.RegisterOptions{Name: "prepare_worktree"})
	w.RegisterActivityWithOptions(a.Implement, activity.RegisterOptions{Name: "implement"})
	w.RegisterActivityWithOptions(a.Review, activity.RegisterOptions{Name: "review"})
	w.RegisterActivityWithOptions(a.DraftPR, activity.RegisterOptions{Name: "draft_pr"})
	w.RegisterActivityWithOptions(a.PreparePRBranch, activity.RegisterOptions{Name: "prepare_pr_branch"})
	w.RegisterActivityWithOptions(a.OpenPR, activity.RegisterOptions{Name: "open_pr"})
	w.RegisterActivityWithOptions(a.Finalize, activity.RegisterOptions{Name: "finalize"})
	if err := w.Start(); err != nil {
		return err
	}
	log.Printf("worker started queue=%s", taskQueue)
	ch := make(chan os.Signal, 1)
	signal.Notify(ch, syscall.SIGINT, syscall.SIGTERM)
	<-ch
	w.Stop()
	return nil
}

func startRun(cfg client.Options, taskQueue string, in RunInput) error {
	c, err := client.Dial(cfg)
	if err != nil {
		return err
	}
	defer c.Close()
	wid := fmt.Sprintf("%s-%d", strings.ReplaceAll(in.FactoryName, "/", "-"), time.Now().UnixNano())
	we, err := c.ExecuteWorkflow(context.Background(), client.StartWorkflowOptions{ID: wid, TaskQueue: taskQueue}, WorkflowName, in)
	if err != nil {
		return err
	}
	log.Printf("started workflow id=%s run_id=%s", we.GetID(), we.GetRunID())
	return nil
}

func runPoller(cfg client.Options, taskQueue string, in RunInput, interval time.Duration) error {
	log.Printf("poller started queue=%s interval=%s factory=%s", taskQueue, interval, in.FactoryName)
	t := time.NewTicker(interval)
	defer t.Stop()
	ch := make(chan os.Signal, 1)
	signal.Notify(ch, syscall.SIGINT, syscall.SIGTERM)
	for {
		select {
		case <-t.C:
			clone := in
			clone.Ticket = ""
			_ = startRun(cfg, taskQueue, clone)
		case <-ch:
			return nil
		}
	}
}
