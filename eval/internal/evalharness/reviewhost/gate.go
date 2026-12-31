package reviewhost

import (
	"context"
	"time"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrun"
)

const (
	unknownReset = 30 * time.Minute
	afterReset   = time.Minute
	offlineWait  = time.Minute
)

// mayRun holds the next block back until it may start, and returns an error when no further block may.
func (s *session) mayRun(ctx context.Context, runs int) error {
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := s.withinCaps(runs); err != nil {
			return err
		}
		wait, err := s.planPause()
		if err != nil {
			return err
		}
		if wait > 0 {
			s.say("The plan's usage is at the pause level. The next block starts in %s", wait.Round(time.Minute))
		} else if s.offline(ctx) {
			wait = offlineWait
		}
		if wait == 0 {
			return nil
		}
		if err := s.Sleep(ctx, wait); err != nil {
			return err
		}
	}
}

func (s *session) withinCaps(runs int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	caps, now := s.Permission.Caps, s.Now()
	trials, tokens := s.state.spent()
	switch {
	case !now.Before(s.Permission.expiry()):
		return &stopped{code: "permission_expired", text: "the owner's permission has expired"}
	case trials+runs > caps.Trials:
		return &stopped{code: "trials_cap", text: "the next block would pass the permitted number of trials"}
	case tokens >= caps.TokensTotal:
		return &stopped{code: "tokens_cap", text: "the permitted number of tokens is used up"}
	case s.hoursLeft(now) <= 0:
		return &stopped{code: "run_hours_cap", text: "the permitted run hours are used up"}
	}
	return nil
}

// hoursLeft needs s.mu. Hours count while at least one block runs, not while the runner waits.
func (s *session) hoursLeft(now time.Time) time.Duration {
	used := time.Duration(s.state.ActiveSeconds * float64(time.Second))
	if s.running > 0 {
		used += now.Sub(s.activeSince)
	}
	return time.Duration(s.Permission.Caps.RunHours*float64(time.Hour)) - used
}

func (s *session) planPause() (time.Duration, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.limits.Rejected && s.limits.Used < s.Permission.PauseAtPlanUsage {
		return 0, nil
	}
	now, resets := s.Now(), s.limits.ResetsAt
	if resets.IsZero() {
		resets = now.Add(unknownReset)
	}
	if !resets.Before(s.Permission.expiry()) {
		return 0, &stopped{code: "plan_usage", text: "the plan's usage is at the pause level, and its window resets only after the permission expires"}
	}
	s.limits = reviewrun.Limits{}
	return max(0, resets.Sub(now)) + afterReset, nil
}

func (s *session) offline(ctx context.Context) bool {
	s.mu.Lock()
	check := s.checkOnline
	s.mu.Unlock()
	if !check {
		return false
	}
	if !s.Online(ctx) {
		s.say("Anthropic or Docker cannot be reached. The next block waits")
		return true
	}
	s.mu.Lock()
	s.checkOnline = false
	s.mu.Unlock()
	return false
}
