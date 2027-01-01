package reviewhost

import (
	"errors"
	"fmt"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrecords"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrun"
)

// allowance is what one agent process is told that it may use, by its role, and the number of turns that stops it.
type allowance struct {
	Steps       map[string]int `json:"steps"`
	TurnsPerRun int            `json:"turns_per_run"`
	// TokensPerRun counts all tokens, also those read from the cache.
	TokensPerRun int64 `json:"tokens_per_run"`
}

// Budget is the protocol's allowance, and the larger one that the confirmatory runs get when the pilot shows that the
// first was short.
type Budget struct {
	allowance
	// NearStop is the number of turns that no pilot process may go over.
	NearStop int `json:"near_stop"`
	// MostAtStated is the share of the pilot processes that may use all the steps they were told.
	MostAtStated float64   `json:"most_at_stated"`
	Larger       allowance `json:"larger"`
}

func (b Budget) check() error {
	if b.NearStop <= 0 || b.MostAtStated <= 0 {
		return errors.New("the protocol's budget does not say when the pilot used too much of it")
	}
	return errors.Join(b.allowance.check(), b.Larger.check())
}

func (a allowance) check() error {
	if a.TurnsPerRun <= 0 {
		return errors.New("the protocol's budget has no turns_per_run")
	}
	for _, role := range reviewrun.Roles {
		if a.Steps[role] <= 0 {
			return fmt.Errorf("the protocol's budget has no steps for %s", role)
		}
	}
	return nil
}

// budgetUse counts all agent processes of the pilot together. Counts by arm would be a look at results.
type budgetUse struct {
	Processes int  `json:"processes"`
	AtStated  int  `json:"at_stated"`
	NearStop  int  `json:"near_stop"`
	Larger    bool `json:"larger"`
}

func (u *budgetUse) add(budget Budget, step string, process reviewrecords.Process) {
	turns, known := process.Turns.Value()
	if !known {
		turns = int64(len(process.Calls))
	}
	stated := budget.Steps[process.Role]
	if step == "author_with_hook" {
		// The fix pass that the hook starts belongs to the same process, and nothing tells the agent its budget.
		stated += budget.Steps["act"]
	}
	u.Processes++
	if turns >= int64(stated) {
		u.AtStated++
	}
	if turns > int64(budget.NearStop) || process.Exit.Reason == "turn_cap" {
		u.NearStop++
	}
	u.Larger = u.NearStop > 0 || float64(u.AtStated) > budget.MostAtStated*float64(u.Processes)
}

// measurePilot counts a finished block. In one that a fault broke, a process may have ended too early to say anything.
func (s *session) measurePilot(budget Budget, records []Record) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, record := range records {
		for _, process := range record.Processes {
			s.state.PilotBudget.add(budget, record.Step, process)
		}
	}
	if err := s.save(); err != nil {
		s.say("The state could not be saved: %v", err)
	}
}

func (s *session) larger() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.state.PilotBudget.Larger
}
