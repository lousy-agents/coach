package reviewrun

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrecords"
)

var (
	errTokenCap   = errors.New("the token cap was reached")
	errTimeout    = errors.New("the time limit was reached")
	errPaidUsage  = errors.New("the plan's limit was reached and paid usage began")
	exitCompleted = "completed"
	exitHarness   = "harness_error"
	exitUsage     = "usage_limit"
)

// agentRun is one finished agent process.
type agentRun struct {
	started, ended time.Time
	stream         *stream
	exit           reviewrecords.Exit
	// cause says more about a harness fault than the record's exit reason does.
	cause error
}

// runAgent starts the coding agent in a box and reads its events until it ends or reaches a cap. The credential goes in
// on standard input, ahead of the prompt, so that no command line and no container setting ever holds it.
func runAgent(ctx context.Context, settings Settings, box Box, kind Kind, resume, prompt string, limits func(Limits)) agentRun {
	return startAgent(ctx, settings, box, commandLine(settings, kind, resume), prompt, limits)
}

func startAgent(ctx context.Context, settings Settings, box Box, args []string, prompt string, limits func(Limits)) agentRun {
	ctx, stop := context.WithCancelCause(ctx)
	defer stop(nil)
	timer := time.AfterFunc(settings.Caps.Timeout, func() { stop(errTimeout) })
	defer timer.Stop()

	run := agentRun{started: settings.Now()}
	run.stream = newStream(settings.Now, func(s *stream) {
		if s.limits != nil {
			limits(s.limits.limits())
			if s.limits.IsUsingOverage {
				stop(errPaidUsage)
			}
		}
		if s.tokens() > settings.Caps.Tokens {
			stop(errTokenCap)
		}
	})
	code, err := box.Exec(ctx, Command{
		Args: args, Stdin: strings.NewReader(settings.Token.Reveal() + "\n" + prompt), Stdout: run.stream,
	})
	run.ended = settings.Now()
	run.exit, run.cause = classify(context.Cause(ctx), code, err, run.stream)
	return run
}

// classify tells the method's own failures, which are results, from faults of the harness, the network or the plan's
// limits, after which the block starts again (design, section 9).
func classify(stopped error, code ExitCode, err error, s *stream) (reviewrecords.Exit, error) {
	exit := func(reason string) reviewrecords.Exit {
		if !code.Known {
			return reviewrecords.Exit{Reason: reason, Code: reviewrecords.Unknown[int64]("ended_by_signal")}
		}
		return reviewrecords.Exit{Reason: reason, Code: reviewrecords.Known(code.Code)}
	}
	finished := s.result != nil && !s.result.IsError && s.result.Subtype == "success"
	switch {
	case finished && s.result.StopReason == "refusal":
		return exit("refused"), nil
	case finished:
		return exit(exitCompleted), nil
	case errors.Is(stopped, errTokenCap):
		return exit("token_cap"), nil
	case errors.Is(stopped, errTimeout):
		return exit("timeout"), nil
	case errors.Is(stopped, errPaidUsage):
		return exit(exitUsage), stopped
	case stopped != nil:
		return exit(exitHarness), stopped
	case err != nil:
		return exit(exitHarness), err
	case s.result == nil:
		return exit("crashed"), nil
	}
	return failedResult(exit, s)
}

// ErrLogin means that Anthropic refused the login. Every later run would fail the same way.
var ErrLogin = errors.New("Anthropic refused the login token")

// ErrAPI means that Anthropic's API failed, or that the network to it did.
var ErrAPI = errors.New("the API failed")

func failedResult(exit func(string) reviewrecords.Exit, s *stream) (reviewrecords.Exit, error) {
	status := 0
	if s.result.APIErrorStatus != nil {
		status = *s.result.APIErrorStatus
	}
	switch {
	case s.result.Subtype == "error_max_turns":
		return exit("turn_cap"), nil
	case status == 401 || status == 403:
		return exit(exitHarness), ErrLogin
	case status == 429 || s.limits != nil && s.limits.Status == "rejected":
		return exit(exitUsage), errors.New("the plan's usage limit was reached")
	case s.result.TerminalReason == "api_error":
		return exit(exitHarness), fmt.Errorf("%w with status %d", ErrAPI, status)
	}
	return exit("crashed"), nil
}

// tokens is what the process has used so far, all kinds together, as the caps count them.
func (s *stream) tokens() int64 {
	var total int64
	for _, call := range s.calls {
		tokens := call.Tokens
		for _, kind := range []reviewrecords.Measured[int64]{tokens.UncachedInput, tokens.CacheWrite, tokens.CacheRead, tokens.Output} {
			count, _ := kind.Value()
			total += count
		}
	}
	return total
}

// Limits is what the agent last heard about the plan's usage: how full its fullest window is, and when that resets.
type Limits struct {
	Used     float64
	ResetsAt time.Time
	Rejected bool
}

func (r rateLimitInfo) limits() Limits {
	limits := Limits{Rejected: r.Status == "rejected"}
	if r.ResetsAt > 0 {
		limits.ResetsAt = time.Unix(r.ResetsAt, 0).UTC()
	}
	for _, window := range r.UnifiedWindows {
		if window.Utilization > limits.Used {
			limits.Used, limits.ResetsAt = window.Utilization, time.Unix(window.ResetsAt, 0).UTC()
		}
	}
	return limits
}

func itoa(n int) string { return strconv.Itoa(n) }
