package millwright

import (
	"fmt"
	"io"
	"time"
)

// StepLogger returns a StepFunc that writes step progress to w.
// Use millwright.StepLogger(os.Stderr) for the standard CLI progress output.
// Pass io.Discard to suppress progress output.
func StepLogger(w io.Writer) StepFunc {
	return func(event StepEvent) {
		switch event.Phase {
		case "running":
			fmt.Fprintf(w, "  RUN   %s %s\n", event.StepID, event.Uses)
		case "succeeded":
			fmt.Fprintf(w, "  OK    %s %s (%s)\n", event.StepID, event.Uses, event.Duration.Round(time.Millisecond))
		case "failed":
			fmt.Fprintf(w, "  FAIL  %s %s (%s): %s\n", event.StepID, event.Uses, event.Duration.Round(time.Millisecond), event.Error)
		case "skipped":
			fmt.Fprintf(w, "  SKIP  %s %s\n", event.StepID, event.Uses)
		}
	}
}
