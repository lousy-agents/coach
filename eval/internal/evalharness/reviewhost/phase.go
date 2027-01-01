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
	// lastStart and stopOpen end the phase early. They are zero in a phase without an end of its own.
	lastStart, stopOpen time.Time
	// keep is what the phase leaves of the permission for the labelling.
	keep struct {
		trials int
		time   time.Duration
	}
	run func(ctx context.Context, block string, attempt int) (spent, error)
}

// spent is what a try used: the agent processes it started, and their tokens.
type spent struct {
	trials int
	tokens int64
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
	b := blocks{
		phase: phase, order: order, runs: runs, parallel: protocol.ParallelRuns,
		run: func(ctx context.Context, block string, attempt int) (spent, error) {
			var used spent
			err := s.RunBlock(ctx, s.settings(phase, protocol), reviewrun.Block{Task: byID[block], Attempt: attempt}, s.heard, func(record Record) error {
				used.trials += len(record.Processes)
				used.tokens += tokensOf(record, s.Permission.Caps.TokensPerRun)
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
		b.keep.trials, b.keep.time = labelCalls, labelTime
	}
	return b, err
}

// phase runs every block that is not finished or failed yet. A block that breaks is the next one to run again.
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
			if fatal = s.mayRun(ctx, b); fatal == nil {
				block := waiting[0]
				waiting = waiting[1:]
				running++
				go func() { ended <- s.try(ctx, b, block) }()
			}
			continue
		}
		block := <-ended
		running--
		s.progress(ctx, b)
		s.mu.Lock()
		attempts := s.state.attempts(b.phase, block)
		s.mu.Unlock()
		if attempts[len(attempts)-1].Outcome == outcomeLogin {
			fatal = errors.Join(fatal, &stopped{code: outcomeLogin, text: "Anthropic refused the login", err: reviewrun.ErrLogin})
		}
		if blockStatus(attempts) == statusUnfinished {
			waiting = append([]string{block}, waiting...)
		}
	}
	return fatal
}

// try runs a block once and saves how it ended.
func (s *session) try(ctx context.Context, b blocks, block string) string {
	s.mu.Lock()
	started := s.Now()
	number := s.state.begin(b.phase, block, started, b.runs)
	if s.running++; s.running == 1 {
		s.activeSince = started
	}
	err := s.save()
	left := min(s.hoursLeft(started)-b.keep.time, s.Permission.expiry().Sub(started))
	if !b.stopOpen.IsZero() {
		left = min(left, b.stopOpen.Sub(started))
	}
	s.mu.Unlock()

	var used spent
	if err == nil {
		limited, stop := context.WithTimeout(ctx, left)
		used, err = b.run(limited, block, number)
		stop()
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.Now()
	if s.running--; s.running == 0 {
		s.state.ActiveSeconds += now.Sub(s.activeSince).Seconds()
	}
	last := &s.state.Blocks[b.phase][block][number-1]
	last.EndedAt, last.Tokens = &now, used.tokens
	last.Outcome, last.Step = outcomeOf(err)
	if err != nil {
		last.Trials = min(last.Trials, used.trials+1)
		s.checkOnline = true
		s.say("Block %s, try %d of %d, broke: %s", block, number, mostAttempts, last.Outcome)
		s.note(block, number, err)
	}
	if err := s.save(); err != nil {
		s.say("The state could not be saved: %v", err)
	}
	return block
}

func outcomeOf(err error) (outcome, step string) {
	broken, is := reviewrun.IsBroken(err)
	switch {
	case err == nil:
		return outcomeFinished, ""
	case errors.Is(err, reviewrun.ErrLogin):
		return outcomeLogin, ""
	case is:
		return broken.Reason, broken.Step
	default:
		return outcomeHarness, ""
	}
}

func (s *session) settings(phase string, protocol Protocol) reviewrun.Settings {
	caps := s.Permission.Caps
	return reviewrun.Settings{
		RunID: s.state.RunID, Phase: phase, Protocol: reviewrecords.Protocol{ID: protocol.ProtocolID, SHA256: protocol.SHA256},
		Versions: s.Versions, Arms: protocol.Arms, Seed: protocol.Seeds.Order, Marker: protocol.Publication.MarkerString,
		Prompts: s.Prompts, Token: s.Token, Now: s.Now,
		Caps: reviewrun.Caps{Tokens: caps.TokensPerRun, Turns: caps.TurnsPerRun, Timeout: time.Duration(caps.TimeoutSeconds) * time.Second},
	}
}

func (s *session) heard(limits reviewrun.Limits) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.limits = limits
}

// progress publishes and prints how many blocks have ended. It never says anything about an arm.
func (s *session) progress(ctx context.Context, b blocks) {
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
