package evalfreshclone

import (
	"fmt"
	"io"
)

// Ratio counts the runs that ended in a report, one clear next action or a refusal with one remedy.
func (r Report) Ratio() (ended, total int) {
	for _, run := range r.Runs {
		if run.Verdict.Outcome != OutcomeFailure {
			ended++
		}
	}
	return ended, len(r.Runs)
}

// Write prints each run, the captured output of every failure, and the ratio.
func (r Report) Write(w io.Writer) {
	for _, run := range r.Runs {
		fmt.Fprintf(w, "%s %s %s\n", run.Repo, run.Check, run.Verdict.Outcome)
	}
	for _, run := range r.Runs {
		if run.Verdict.Outcome != OutcomeFailure {
			continue
		}
		fmt.Fprintf(w, "\nFAILURE %s %s: %s\n%s\n", run.Repo, run.Check, run.Verdict.Reason, run.Captured)
	}
	for _, run := range r.Runs {
		if run.Verdict.Outcome == OutcomeRefusal {
			fmt.Fprintf(w, "\nREFUSAL %s %s: %s\n", run.Repo, run.Check, run.Verdict.Reason)
		}
	}
	ended, total := r.Ratio()
	fmt.Fprintf(w, "\nratio: %d/%d runs ended in a report, one clear next action or a refusal\n", ended, total)
}
