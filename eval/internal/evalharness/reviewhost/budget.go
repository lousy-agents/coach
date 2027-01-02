package reviewhost

import (
	"errors"
	"fmt"
	"slices"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrecords"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrun"
)

// allowance is what one agent process is told that it may use, by its role, and the number of turns that stops it.
type allowance struct {
	Steps       map[string]int `json:"steps"`
	TurnsPerRun int            `json:"turns_per_run"`
	// TokensPerRun counts all tokens, also those read from the cache.
	TokensPerRun   int64 `json:"tokens_per_run"`
	TimeoutSeconds int   `json:"timeout_seconds"`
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
	if a.TokensPerRun <= 0 {
		return errors.New("the protocol's budget has no tokens_per_run")
	}
	if a.TimeoutSeconds <= 0 {
		return errors.New("the protocol's budget has no timeout_seconds")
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

// replies is how many steps a process took, in the sense of the prompts and of the CLI's hard stop. The CLI's num_turns
// is another number: it goes up with every tool result, and one reply can ask for several.
func replies(process reviewrecords.Process) int {
	count := 0
	for _, call := range process.Calls {
		if call.Agent == "main" {
			count++
		}
	}
	return count
}

func (u *budgetUse) add(budget Budget, step string, process reviewrecords.Process) {
	steps := replies(process)
	stated := budget.Steps[process.Role]
	if step == "author_with_hook" {
		// The fix pass that the hook starts belongs to the same process, and nothing tells the agent its budget.
		stated += budget.Steps["act"]
	}
	u.Processes++
	if steps >= stated {
		u.AtStated++
	}
	if steps > budget.NearStop || slices.Contains([]string{"turn_cap", "token_cap", "timeout"}, process.Exit.Reason) {
		u.NearStop++
	}
	u.Larger = u.NearStop > 0 || float64(u.AtStated) > budget.MostAtStated*float64(u.Processes)
}

// allowed is what every process of a phase gets.
func (s *session) allowed(phase string, budget Budget) allowance {
	return budget.pick(phase == phaseConfirmatory && s.larger())
}

func (b Budget) pick(larger bool) allowance {
	if larger {
		return b.Larger
	}
	return b.allowance
}

// covers says whether the owner's caps for one process are enough for the larger budget too. Otherwise the pilot could
// ask for a budget that the runs would then not get.
func (p Permission) covers(budget Budget) error {
	for _, limit := range []struct {
		name            string
		allowed, needed int64
	}{
		{"tokens_per_run", p.Caps.TokensPerRun, budget.Larger.TokensPerRun},
		{"turns_per_run", int64(p.Caps.TurnsPerRun), int64(budget.Larger.TurnsPerRun)},
		{"timeout_seconds", int64(p.Caps.TimeoutSeconds), int64(budget.Larger.TimeoutSeconds)},
	} {
		if limit.allowed < limit.needed {
			return fmt.Errorf("decision 15.15 allows %d %s, and the larger budget can need %d", limit.allowed, limit.name, limit.needed)
		}
	}
	return nil
}

// measurePilot needs s.mu. It counts a finished block, in the same save that notes the end of it. In a block that a
// fault broke, a process may have ended too early to say anything.
func (s *session) measurePilot(records []Record) {
	for _, record := range records {
		for _, process := range record.Processes {
			s.state.PilotBudget.add(s.Draft.Budget, record.Step, process)
		}
	}
}

func (s *session) larger() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.state.PilotBudget.Larger
}
