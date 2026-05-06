package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"go.temporal.io/sdk/client"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: go run ./examples/pure-temporal-workpool <worker|run|poller> [flags]")
		os.Exit(2)
	}
	cmd := os.Args[1]
	fs := flag.NewFlagSet(cmd, flag.ExitOnError)
	addr := fs.String("address", "localhost:7233", "Temporal address")
	ns := fs.String("namespace", "default", "Temporal namespace")
	tq := fs.String("task-queue", "factory-linear-planned-to-pr", "Task queue")
	factory := fs.String("factory", "linear-planned-to-pr", "Factory name")
	ticket := fs.String("ticket", "", "Ticket identifier override (e.g. ENG-695)")
	team := fs.String("team", "ENG", "Linear team key")
	planned := fs.String("planned-state", "Planned", "Planned state")
	inProgress := fs.String("in-progress-state", "In Progress", "In-progress state")
	inReview := fs.String("in-review-state", "In Review", "In-review state")
	base := fs.String("base-branch", "main", "Base branch")
	model := fs.String("model", "sonnet", "Claude model")
	dry := fs.Bool("dry-run", true, "Dry run (skip PR open + final Linear updates)")
	interval := fs.Duration("interval", 2*time.Minute, "Poll interval")
	_ = fs.Parse(os.Args[2:])

	cfg := client.Options{HostPort: *addr, Namespace: *ns}
	in := RunInput{FactoryName: *factory, Ticket: *ticket, TeamKey: *team, PlannedState: *planned, InProgressState: *inProgress, InReviewState: *inReview, BaseBranch: *base, DryRun: *dry, Model: *model}

	switch cmd {
	case "worker":
		if err := runWorker(cfg, *tq); err != nil {
			log.Fatal(err)
		}
	case "run":
		if err := startRun(cfg, *tq, in); err != nil {
			log.Fatal(err)
		}
	case "poller":
		if err := runPoller(cfg, *tq, in, *interval); err != nil {
			log.Fatal(err)
		}
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n", cmd)
		os.Exit(2)
	}
}
