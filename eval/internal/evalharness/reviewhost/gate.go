package reviewhost

import (
	"context"
	"errors"
	"time"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrun"
)

const (
	unknownReset = 30 * time.Minute
	afterReset   = time.Minute
	offlineWait  = time.Minute
)

// mayRun holds the next block back until it may start, and returns an error when no further block may.
func (s *session) mayRun(ctx context.Context, b blocks) error {
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := s.withinCaps(b); err != nil {
			return err
		}
		wait, err := s.planPause(b)
		if err != nil {
			return err
		}
		if pause := s.pauseAfterTrouble(); pause > wait {
			s.say("Block after block broke. The next one starts in %s", pause.Round(time.Minute))
			wait = pause
		} else if wait > 0 {
			s.say("The plan's usage is at the pause level. The next block starts in %s", wait.Round(time.Minute))
		} else if s.offline(ctx) {
			wait = offlineWait
		}
		if wait == 0 {
			return nil
		}
		if !b.lastStart.IsZero() {
			wait = min(wait, max(time.Second, b.lastStart.Sub(s.Now())))
		}
		if err := s.Sleep(ctx, wait); err != nil {
			return err
		}
	}
}

// Pauses are between a broken try and the next, for each one that broke in a row. In an outage of Anthropic, the
// network or the login they stretch the tries of all blocks over hours, so that it costs no block all of its tries.
// A fault of another kind in two blocks or more may be this computer's. One in a single block is its own, and the
// others do not wait for it.
var (
	outagePauses = []time.Duration{time.Minute, 5 * time.Minute, 15 * time.Minute, 30 * time.Minute}
	faultPauses  = []time.Duration{time.Minute, 2 * time.Minute, 5 * time.Minute}
)

func (s *session) pauseAfterTrouble() time.Duration {
	s.mu.Lock()
	defer s.mu.Unlock()
	return max(0, s.notBefore.Sub(s.Now()))
}

// heardTrouble needs s.mu.
func (s *session) heardTrouble(block string, err error) {
	if err == nil {
		s.troubles, s.broken, s.notBefore = 0, nil, time.Time{}
		return
	}
	if s.broken == nil {
		s.broken = map[string]bool{}
	}
	s.broken[block] = true
	pauses := faultPauses
	if reviewrun.IsOutage(err) {
		pauses = outagePauses
	} else if len(s.broken) < 2 {
		return
	}
	s.notBefore = s.Now().Add(pauses[min(s.troubles, len(pauses)-1)])
	s.troubles++
}

// errNotYet means that a running block holds tokens that the next one may need.
var errNotYet = errors.New("the next block waits for the end of a running one")

func (s *session) withinCaps(b blocks) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	caps, now := s.Permission.Caps, s.Now()
	trials, tokens := s.spent()
	switch {
	case !now.Before(s.Permission.expiry()):
		return &stopped{code: "permission_expired", text: "the owner's permission has expired"}
	case !b.lastStart.IsZero() && !now.Before(b.lastStart):
		return afterLastStart()
	case trials+b.runs+b.keep.trials > caps.Trials:
		return &stopped{code: "trials_cap", text: "the next block would pass the permitted number of trials"}
	case tokens+b.reserve()+b.keep.tokens > caps.TokensTotal && s.running > 0:
		return errNotYet
	case tokens+b.reserve()+b.keep.tokens > caps.TokensTotal:
		return &stopped{code: "tokens_cap", text: "the next block could pass the permitted number of tokens"}
	case s.hoursLeft(now) <= b.keep.time:
		return &stopped{code: "run_hours_cap", text: "the permitted run hours are used up"}
	}
	return nil
}

func afterLastStart() error {
	return &stopped{code: "last_start", text: "the protocol's time for the last start has passed"}
}

// spent needs s.mu. It covers this run, and earlier ones under the same permission.
func (s *session) spent() (trials int, tokens int64) {
	trials, tokens = s.state.spent()
	before, beforeTokens := s.earlier.spent()
	return trials + before, tokens + beforeTokens
}

// hoursLeft needs s.mu. Hours count while at least one block runs, not while the runner waits.
func (s *session) hoursLeft(now time.Time) time.Duration {
	used := time.Duration((s.state.ActiveSeconds + s.earlier.ActiveSeconds) * float64(time.Second))
	if s.running > 0 {
		used += now.Sub(s.activeSince)
	}
	return time.Duration(s.Permission.Caps.RunHours*float64(time.Hour)) - used
}

func (s *session) planPause(b blocks) (time.Duration, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.limits.Rejected && s.limits.Used < s.Permission.PauseAtPlanUsage {
		return 0, nil
	}
	now, resets := s.Now(), s.limits.ResetsAt
	if resets.IsZero() {
		resets = now.Add(unknownReset)
	}
	if !b.lastStart.IsZero() && !resets.Before(b.lastStart) {
		return 0, afterLastStart()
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
