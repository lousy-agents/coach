package reviewhost

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrecords"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrun"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewtasks"
)

// blocks are a phase's blocks and how it runs them.
type blocks struct {
	phase    string
	protocol Protocol
	tasks    map[string]reviewtasks.Task
	order    []string
	runs     int
}

func (s *session) blocksOf(phase string, protocol Protocol, tasks []reviewtasks.Task) (blocks, error) {
	b := blocks{phase: phase, protocol: protocol, tasks: map[string]reviewtasks.Task{}}
	var ids []string
	for _, task := range tasks {
		ids = append(ids, task.ID)
		b.tasks[task.ID] = task
	}
	b.order = reviewrun.BlockOrder(ids, protocol.Seeds.Order)
	runs, err := reviewrun.ModelRuns(protocol.Arms)
	b.runs = runs
	return b, err
}

// phase runs every block that is not finished or failed yet. A block that breaks is the next one to run again.
func (s *session) phase(ctx context.Context, phase string, protocol Protocol, tasks []reviewtasks.Task) error {
	b, err := s.blocksOf(phase, protocol, tasks)
	if err != nil {
		return err
	}
	s.mu.Lock()
	waiting := s.state.open(phase, b.order)
	s.mu.Unlock()
	width := max(1, min(protocol.ParallelRuns, s.Permission.Caps.ParallelRuns, s.Capacity))
	ended := make(chan string)
	running := 0
	var fatal error
	for running > 0 || (len(waiting) > 0 && fatal == nil) {
		if fatal == nil && len(waiting) > 0 && running < width {
			if fatal = s.mayRun(ctx, b.runs); fatal == nil {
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
		attempts := s.state.attempts(phase, block)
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
	left := min(s.hoursLeft(started), s.Permission.expiry().Sub(started))
	s.mu.Unlock()

	processes, tokens := 0, int64(0)
	if err == nil {
		limited, stop := context.WithTimeout(ctx, left)
		err = s.RunBlock(limited, s.settings(b), reviewrun.Block{Task: b.tasks[block], Attempt: number}, s.heard, func(record Record) error {
			processes += len(record.Processes)
			tokens += tokensOf(record, s.Permission.Caps.TokensPerRun)
			_, err := s.store(b.phase).Write(record)
			if err != nil {
				err = errors.Join(err, s.keepUnsaved(b.phase, record))
			}
			return err
		})
		stop()
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.Now()
	if s.running--; s.running == 0 {
		s.state.ActiveSeconds += now.Sub(s.activeSince).Seconds()
	}
	last := &s.state.Blocks[b.phase][block][number-1]
	last.EndedAt, last.Tokens = &now, tokens
	last.Outcome, last.Step = outcomeOf(err)
	if err != nil {
		last.Trials = min(last.Trials, processes+1)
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

func (s *session) settings(b blocks) reviewrun.Settings {
	caps := s.Permission.Caps
	return reviewrun.Settings{
		RunID: s.state.RunID, Phase: b.phase, Protocol: reviewrecords.Protocol{ID: b.protocol.ProtocolID, SHA256: b.protocol.SHA256},
		Versions: s.Versions, Arms: b.protocol.Arms, Seed: b.protocol.Seeds.Order, Marker: b.protocol.Publication.MarkerString,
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
	if err := s.publish(ctx, report, false); err != nil && ctx.Err() == nil {
		s.say("%v. The run goes on", err)
	}
}

func (s *session) note(block string, number int, err error) {
	path := s.Home.path("state", "faults.log")
	line := fmt.Sprintf("%s %s.%d %v\n", s.Now().UTC().Format(time.RFC3339), block, number, err)
	_ = appendFile(path, line)
}
