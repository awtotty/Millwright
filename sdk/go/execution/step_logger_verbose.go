package execution

import (
	"fmt"
	"io"
	"time"
)

// VerboseStepLogger returns a StepFunc with detailed lifecycle output.
func VerboseStepLogger(w io.Writer) StepFunc {
	return func(event StepEvent) {
		switch event.Phase {
		case "running":
			fmt.Fprintf(w, "  RUN   %s %s\n", event.StepID, event.Uses)
		case "provider_resolved":
			fmt.Fprintf(w, "  TRACE %s provider=%s %s\n", event.StepID, event.Provider, event.Reason)
		case "attempt_start":
			fmt.Fprintf(w, "  TRACE %s %s\n", event.StepID, event.Reason)
		case "attempt_ok":
			fmt.Fprintf(w, "  TRACE %s %s ok\n", event.StepID, event.Reason)
		case "attempt_failed":
			fmt.Fprintf(w, "  TRACE %s %s failed: %s\n", event.StepID, event.Reason, event.Error)
		case "succeeded":
			fmt.Fprintf(w, "  OK    %s %s (%s)\n", event.StepID, event.Uses, event.Duration.Round(time.Millisecond))
		case "failed":
			fmt.Fprintf(w, "  FAIL  %s %s (%s): %s\n", event.StepID, event.Uses, event.Duration.Round(time.Millisecond), event.Error)
		case "skipped":
			fmt.Fprintf(w, "  SKIP  %s %s\n", event.StepID, event.Uses)
		}
	}
}
