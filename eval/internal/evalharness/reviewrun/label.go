package reviewrun

import (
	"context"
	"errors"
	"slices"
	"time"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrecords"
)

// Answer is what a labelling agent said, and how its process ended.
type Answer struct {
	Text      string
	Exit      reviewrecords.Exit
	StartedAt time.Time
	EndedAt   time.Time
	// Tokens counts every kind together, for the caps.
	Tokens int64
}

// Label asks one new agent one question. It gets the prompt and no tools, in an empty box. It returns a *Broken error
// when a fault outside the agent ended it.
func Label(ctx context.Context, settings Settings, sandbox Sandbox, prompt string, limits func(Limits)) (Answer, error) {
	fault := func(reason string, err error) (Answer, error) {
		return Answer{}, &Broken{Step: "label", Reason: reason, Cause: err}
	}
	box, err := sandbox.Open(ctx, Plain)
	if err != nil {
		return fault(exitHarness, err)
	}
	run := startAgent(ctx, settings, box, withoutTools(commandLine(settings, Plain, "")), prompt, limits)
	if err := errors.Join(run.cause, box.Close()); err != nil {
		if run.cause == nil {
			return fault(exitHarness, err)
		}
		return fault(run.exit.Reason, err)
	}
	answer := Answer{Exit: run.exit, StartedAt: run.started, EndedAt: run.ended, Tokens: run.stream.tokens()}
	if run.stream.result != nil {
		answer.Text = run.stream.result.Result
	}
	return answer, nil
}

func withoutTools(args []string) []string {
	args = slices.Clone(args)
	args[slices.Index(args, "--tools")+1] = ""
	return args
}
