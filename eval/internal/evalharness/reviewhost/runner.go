package reviewhost

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"sync"
	"time"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrecords"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrun"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewtasks"
)

type (
	Record = reviewrecords.Record
	// Keep saves the record of one step.
	Keep = func(Record) error
)

// Runner has everything the whole study needs, fixed before it starts.
type Runner struct {
	// Study is the first one when it is not set.
	Study      Study
	Home       Home
	Commit     string
	Permission Permission
	Draft      Protocol
	Tasks      []reviewtasks.Task
	// TaskTrees has the hash of each confirmatory task's start tree, by language and task.
	TaskTrees map[string]map[string]string
	// TreesWithoutRules has the same of the tasks in a project without written rules.
	TreesWithoutRules map[string]map[string]string
	KeysSHA256        string
	// Unchanged says whether the tasks on disk are still the ones the runner started with.
	Unchanged func() bool
	Rehash    func() (reviewtasks.Hashes, error)
	Prompts   reviewrun.Prompts
	Versions  reviewrecords.Versions
	Token     reviewrun.Secret
	Known     []string
	Remotes   Remotes
	// Capacity is how many blocks this computer can run side by side.
	Capacity int
	// Locked means that the caller holds the home's lock.
	Locked bool
	// PilotOnly ends the run after the pilot.
	PilotOnly bool

	RunBlock func(ctx context.Context, settings reviewrun.Settings, block reviewrun.Block, limits func(reviewrun.Limits), keep func(reviewrecords.Record) error) error
	// Draw draws the findings that the labelling agents see, and Label asks one of them.
	Draw        func(ctx context.Context, records []reviewrecords.Record, tasks []reviewtasks.Task, seed string) (Sample, error)
	Label       func(ctx context.Context, settings reviewrun.Settings, prompt string, limits func(reviewrun.Limits)) (reviewrun.Answer, error)
	LabelPrompt string
	Now         func() time.Time
	Sleep       func(ctx context.Context, d time.Duration) error
	// Tidy removes what an interrupted run left behind. It runs only while no other runner does.
	Tidy func(ctx context.Context) error
	// Online says whether a block can run: Anthropic can be reached and Docker answers.
	Online func(ctx context.Context) bool
	Say    io.Writer
}

// session is one start of the runner.
type session struct {
	*Runner
	mu          sync.Mutex // guards the fields below
	state       state
	limits      reviewrun.Limits
	checkOnline bool
	running     int
	activeSince time.Time
	// troubles counts the tries in a row that broke, whatever their block, and notBefore is when the next may start.
	// broken are the blocks in question.
	troubles  int
	broken    map[string]bool
	notBefore time.Time
	// earlier is what runs that --fresh put aside have used of the same permission.
	earlier state

	publishing sync.Mutex
	// reporting keeps an older count from being pushed after a newer one.
	reporting sync.Mutex
}

// Start runs the study from where it stands to its end. It returns nil when every block is finished or failed and the
// records are pushed.
func (r *Runner) Start(ctx context.Context) error {
	if !r.Locked {
		release, err := r.Home.Lock()
		if err != nil {
			return err
		}
		defer release()
	}
	if r.Tidy != nil {
		if err := r.Tidy(ctx); err != nil {
			return err
		}
	}
	s := &session{Runner: r}
	if err := s.load(); err != nil {
		return err
	}
	if _, err := s.store(phasePilot).Scan([]byte("{}")); err != nil {
		return fmt.Errorf("the privacy scan cannot run, see %s: %w", r.Home.TermsFile(), err)
	}
	err := s.run(ctx)
	if err != nil && ctx.Err() == nil {
		var stop *stopped
		if !errors.As(err, &stop) {
			stop = &stopped{code: "error"}
		}
		s.say("Stopped: %v", err)
		err = errors.Join(err, s.publishSurely(ctx, status{State: "stopped", Reasons: []string{stop.code}}))
	}
	return err
}

// stopped is a reason to end the run before its last block. Its code is published, its text is not.
type stopped struct {
	code string
	text string
	err  error
}

func (s *stopped) Error() string { return s.text }
func (s *stopped) Unwrap() error { return s.err }

func (s *session) load() error {
	saved, found, err := readState(s.Home.stateFile())
	if err != nil {
		return err
	}
	if !found {
		saved = state{Study: s.study().Name, Permission: s.Permission, RunID: "review-" + s.Now().UTC().Format("20060102-150405"), Commit: s.Commit, Draft: s.Draft.SHA256}
	}
	if saved.Commit != s.Commit || saved.Draft != s.Draft.SHA256 {
		return fmt.Errorf("the run on this computer was started by another version of the study (commit %.12s). Check that commit out to go on, or start a new run with --fresh", saved.Commit)
	}
	if s.earlier, err = s.Home.earlierRuns(s.Permission); err != nil {
		return err
	}
	s.state = saved
	return s.save()
}

func (s *session) run(ctx context.Context) error {
	s.say("Pilot")
	pilot, err := s.blocksOf(phasePilot, s.Draft, s.Draft.pilotOf(s.Tasks))
	if err != nil {
		return err
	}
	if err := s.phase(ctx, pilot); err != nil {
		return err
	}
	if s.PilotOnly {
		return s.publishSurely(ctx, status{State: "pilot_done"})
	}
	if err := s.pilotFinished(ctx, pilot); err != nil {
		return err
	}
	if err := s.publishSurely(ctx, status{State: "pilot_done"}); err != nil && ctx.Err() == nil {
		s.say("%v. It is tried again while the runner waits", err)
	}
	protocol, tasks, err := s.released(ctx)
	if err != nil {
		return err
	}
	s.say("The frozen protocol was accepted")
	blocks, err := s.blocksOf(phaseConfirmatory, protocol, tasks)
	if err != nil {
		return err
	}
	end := status{State: "done"}
	if err := s.phase(ctx, blocks); err != nil {
		var early *stopped
		if !errors.As(err, &early) || early.code == outcomeLogin {
			return err
		}
		s.say("No further block starts: %v", err)
		end.Reasons = []string{early.code}
	}
	if err := s.publishSurely(ctx, status{State: phaseLabelling}); err != nil {
		if ctx.Err() != nil {
			return err
		}
		s.say("%v. It is tried again after the labelling", err)
	}
	if !protocol.hasCells() {
		if err := s.labelling(ctx, protocol, tasks); err != nil {
			if ctx.Err() != nil {
				return err
			}
			s.say("The labelling is not complete: %v", err)
			end.Reasons = append(end.Reasons, "labels_incomplete")
		}
	}
	if err := s.publishSurely(ctx, end); err != nil {
		return err
	}
	s.say("Done. The records are pushed")
	return nil
}

const pilotUnfinished = "pilot_unfinished"

// pilotFinished ends the run when a pilot block failed for good. Half a pilot can say neither which budget the runs
// need nor how many of them fit.
func (s *session) pilotFinished(ctx context.Context, pilot blocks) error {
	s.mu.Lock()
	_, failed := s.state.count(pilot.phase, pilot.order)
	s.mu.Unlock()
	if failed == 0 {
		return nil
	}
	end := &stopped{code: pilotUnfinished, text: "a pilot block never finished, so no confirmatory run may start. Once its cause is repaired, a new run with --fresh can"}
	return errors.Join(end, s.publishSurely(ctx, status{State: "stopped", Reasons: []string{end.code}}))
}

func (s *session) say(format string, args ...any) {
	_, _ = fmt.Fprintf(s.Say, "%s %s\n", s.Now().Local().Format("Jan 2 15:04"), fmt.Sprintf(format, args...))
}

// save needs s.mu, or a session that nothing else uses yet.
func (s *session) save() error {
	data, err := encodeJSON(s.state)
	if err != nil {
		return err
	}
	return replaceFile(s.Home.stateFile(), data)
}

func (s *session) store(phase string) reviewrecords.Store {
	return reviewrecords.Store{
		Dir: s.Home.path("records", phase), HeldDir: s.Home.held(phase),
		Known: append([]string{s.Token.Reveal()}, s.Known...), TermsFile: s.Home.TermsFile(),
	}
}

// keepUnsaved puts a record that the store refused where only the owner sees it, because it cannot be made again.
func (s *session) keepUnsaved(phase string, record Record) error {
	data, err := encodeJSON(record)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(s.Home.unsavedDir(), 0o700); err != nil {
		return err
	}
	return os.WriteFile(s.Home.path("held", "unsaved", phase+"."+record.Name()+".json"), data, 0o600)
}
