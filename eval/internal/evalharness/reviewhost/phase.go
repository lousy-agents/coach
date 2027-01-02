package reviewhost

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"time"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrecords"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrun"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewtasks"
)

// blocks are a phase's units of work, which start again whole when a fault breaks them, and how one of them runs.
type blocks struct {
	phase    string
	order    []string
	runs     int
	parallel int
	// tokens is the most that one of its agent processes may use.
	tokens int64
	// lastStart and stopOpen end the phase early. They are zero in a phase without an end of its own.
	lastStart, stopOpen time.Time
	// keep is what the phase leaves of the permission for the labelling.
	keep struct {
		trials int
		tokens int64
		time   time.Duration
	}
	run func(ctx context.Context, block string, attempt int) (spent, error)
}

// reserve is the most that a try can use. It counts as used from the start of the try, until its end says better.
func (b blocks) reserve() int64 { return int64(b.runs) * b.tokens }

// spent is what a try used: the agent processes it started, and their tokens.
type spent struct {
	trials int
	tokens int64
	// records are those of the try, for the count of the pilot's budget.
	records []Record
}

func (s *session) blocksOf(phase string, protocol Protocol, tasks []reviewtasks.Task) (blocks, error) {
	byID := map[string]reviewtasks.Task{}
	for _, task := range tasks {
		byID[task.ID] = task
	}
	order := slices.DeleteFunc(protocol.seededOrder(s.Tasks), func(id string) bool { _, in := byID[id]; return !in })
	if phase == phasePilot {
		order = reviewrun.BlockOrder(slices.Collect(maps.Keys(byID)), protocol.Seeds.Order)
	}
	runs, err := reviewrun.ModelRuns(protocol.Arms)
	most := min(s.Permission.Caps.TokensPerRun, s.allowed(phase, protocol.Budget).TokensPerRun)
	b := blocks{
		phase: phase, order: order, runs: runs, parallel: protocol.ParallelRuns,
		tokens: most,
		run: func(ctx context.Context, block string, attempt int) (spent, error) {
			var used spent
			err := s.RunBlock(ctx, s.settings(phase, protocol), reviewrun.Block{Task: byID[block], Attempt: attempt}, s.heard, func(record Record) error {
				used.trials += len(record.Processes)
				used.tokens += tokensOf(record, most)
				s.heardAnswer(record)
				used.records = append(used.records, record)
				_, err := s.store(phase).Write(record)
				if err != nil {
					err = errors.Join(err, s.keepUnsaved(phase, record))
				}
				return err
			})
			return used, err
		},
	}
	if phase == phaseConfirmatory {
		b.lastStart, b.stopOpen = protocol.Clock.LastStart, protocol.Clock.StopOpenRuns
		b.keep.trials, b.keep.tokens, b.keep.time = labelCalls, labelCalls*labelTokens, labelTime
	}
	return b, err
}

// phase runs every block that is not finished or failed yet. A block that breaks lets all others go first.
func (s *session) phase(ctx context.Context, b blocks) error {
	s.mu.Lock()
	waiting := s.state.open(b.phase, b.order)
	s.mu.Unlock()
	width := max(1, min(b.parallel, s.Permission.Caps.ParallelRuns, s.Capacity))
	ended := make(chan string)
	running := 0
	var fatal error
	for running > 0 || (len(waiting) > 0 && fatal == nil) {
		if fatal == nil && len(waiting) > 0 && running < width {
			err := s.mayRun(ctx, b)
			if fatal = err; errors.Is(err, errNotYet) {
				fatal = nil
			}
			if err == nil {
				block := waiting[0]
				waiting = waiting[1:]
				running++
				// The reserve is taken here, before the next block asks what is left.
				go func(number int, left time.Duration, err error) { ended <- s.try(ctx, b, block, number, left, err) }(s.reserve(b, block))
			}
			// A running block that has just ended is heard below, and after it the next one may start.
			if !errors.Is(err, errNotYet) || running == 0 {
				continue
			}
		}
		block := <-ended
		running--
		s.mu.Lock()
		attempts, loginWorked := s.state.attempts(b.phase, block), s.state.LoginWorked
		s.mu.Unlock()
		if attempts[len(attempts)-1].Outcome == outcomeLogin && !loginWorked {
			fatal = errors.Join(fatal, &stopped{code: outcomeLogin, text: "Anthropic refused the login", err: reviewrun.ErrLogin})
		}
		if blockStatus(attempts) == statusUnfinished {
			waiting = append(waiting, block)
		}
	}
	return fatal
}

// reserve notes a new try and what it may use. It returns the try's number and its longest time.
func (s *session) reserve(b blocks, block string) (number int, left time.Duration, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	started := s.Now()
	number = s.state.begin(b.phase, block, started, b.runs, b.reserve())
	s.countHours(started)
	s.running++
	left = min(s.hoursLeft(started)-b.keep.time, s.Permission.expiry().Sub(started))
	if !b.stopOpen.IsZero() {
		left = min(left, b.stopOpen.Sub(started))
	}
	return number, left, s.save()
}

// try runs a block once and saves how it ended. It is called with what reserve returned.
func (s *session) try(ctx context.Context, b blocks, block string, number int, left time.Duration, err error) string {
	var used spent
	if err == nil {
		limited, stop := untilTime(ctx, left)
		used, err = b.run(limited, block, number)
		if err != nil && limited.Err() != nil {
			err = errors.Join(errStopped, err)
		}
		stop()
	}
	s.ended(b, block, number, used, err)
	// It is pushed here, because the loop that starts blocks may be waiting for hours.
	s.progress(ctx, b)
	return block
}

// errStopped means that the runner stopped a block itself: at the protocol's end, at the end of the permission, or for
// the owner. The block is unfinished, and it was not the block's fault.
var errStopped = errors.New("the runner stopped it")

// untilTime ends by the time of day. A timer alone stands still while the computer sleeps.
func untilTime(ctx context.Context, left time.Duration) (context.Context, context.CancelFunc) {
	ctx, stop := context.WithCancel(ctx)
	go func() {
		if sleepByTheClock(ctx, left) == nil {
			stop()
		}
	}()
	return ctx, stop
}

func (s *session) ended(b blocks, block string, number int, used spent, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.Now()
	s.countHours(now)
	s.running--
	last := &s.state.Blocks[b.phase][block][number-1]
	last.EndedAt, last.Tokens = &now, used.tokens
	last.Outcome, last.Step = outcomeOf(err)
	if last.Outcome != outcomeStopped {
		s.heardTrouble(block, err)
	}
	if b.phase == phasePilot && err == nil {
		s.measurePilot(used.records)
	}
	if err != nil {
		last.Trials = min(last.Trials, used.trials+1)
		s.checkOnline = true
		s.say("Block %s, try %d of %d, broke: %s", block, number, mostAttempts, last.Outcome)
		s.note(block, number, err)
	}
	if err := s.save(); err != nil {
		s.say("The state could not be saved: %v", err)
	}
}

func outcomeOf(err error) (outcome, step string) {
	broken, is := reviewrun.IsBroken(err)
	switch {
	case err == nil:
		return outcomeFinished, ""
	case errors.Is(err, errStopped):
		return outcomeStopped, ""
	case errors.Is(err, reviewrun.ErrLogin):
		return outcomeLogin, ""
	case is:
		return broken.Reason, broken.Step
	default:
		return outcomeHarness, ""
	}
}

func (s *session) settings(phase string, protocol Protocol) reviewrun.Settings {
	caps, allowed := s.Permission.Caps, s.allowed(phase, protocol.Budget)
	return reviewrun.Settings{
		RunID: s.state.RunID, Phase: phase, Protocol: reviewrecords.Protocol{ID: protocol.ProtocolID, SHA256: protocol.SHA256},
		Versions: s.Versions, Arms: protocol.Arms, Seed: protocol.Seeds.Order, Marker: protocol.Publication.MarkerString,
		Prompts: s.Prompts, Steps: allowed.Steps, Token: s.Token, Now: s.Now,
		Caps: reviewrun.Caps{Tokens: min(caps.TokensPerRun, allowed.TokensPerRun), Turns: min(caps.TurnsPerRun, allowed.TurnsPerRun), Timeout: time.Duration(min(caps.TimeoutSeconds, allowed.TimeoutSeconds)) * time.Second},
	}
}

func (s *session) heard(limits reviewrun.Limits) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.limits = limits
}

func (s *session) heardAnswer(record Record) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.state.LoginWorked = s.state.LoginWorked || slices.ContainsFunc(record.Processes, func(process reviewrecords.Process) bool {
		return process.Exit.Reason == outcomeCompleted
	})
	s.countHours(s.Now())
	if err := s.save(); err != nil {
		s.say("The state could not be saved: %v", err)
	}
}

// countHours needs s.mu. It is called often, so that a runner that dies loses little of the count.
func (s *session) countHours(now time.Time) {
	if s.running > 0 {
		s.state.ActiveSeconds += now.Sub(s.activeSince).Seconds()
	}
	s.activeSince = now
}

// progress publishes and prints how many blocks have ended. It never says anything about an arm.
func (s *session) progress(ctx context.Context, b blocks) {
	s.reporting.Lock()
	defer s.reporting.Unlock()
	s.mu.Lock()
	finished, failed := s.state.count(b.phase, b.order)
	s.mu.Unlock()
	s.say("%s: %d of %d blocks finished, %d failed", b.phase, finished, len(b.order), failed)
	report := status{State: b.phase, Finished: finished, Failed: failed, Blocks: len(b.order)}
	if err := s.publish(ctx, report); err != nil && ctx.Err() == nil {
		s.say("%v. The run goes on", err)
	}
}

func (s *session) note(block string, number int, err error) {
	path := s.Home.path("state", "faults.log")
	line := fmt.Sprintf("%s %s.%d %v\n", s.Now().UTC().Format(time.RFC3339), block, number, err)
	_ = appendFile(path, line)
}
