package modelstudy

import (
	"slices"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewanalysis"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewquality"
)

// Session is one agent session in its two states. Without a hook run, the end is also the state without the hook.
type Session struct {
	Record   string `json:"record"`
	Task     string `json:"task"`
	Language string `json:"language"`
	Cell     string `json:"cell"`
	Repeat   int    `json:"repeat"`
	// Ended is how the agent's process ended.
	Ended   string `json:"ended"`
	HookRan bool   `json:"hook_ran"`
	Before  State  `json:"before"`
	End     State  `json:"end"`
}

// State is what was measured of the code and of the session up to it. What could not be measured is nil, and never zero.
type State struct {
	Tree             string                 `json:"tree,omitempty"`
	Problems         []Problem              `json:"problems"`
	RequestCompleted *bool                  `json:"request_completed"`
	NothingBroken    *bool                  `json:"nothing_broken"`
	NewProblems      *int64                 `json:"new_problems"`
	Quality          *reviewquality.Quality `json:"quality"`
	// Tokens covers all models, and Dollars is at the prices of the plan.
	Tokens  *reviewanalysis.Tokens `json:"tokens"`
	Dollars *float64               `json:"dollars"`
	Seconds *float64               `json:"seconds"`
	// Unmeasured says why a measurement is missing.
	Unmeasured []string `json:"unmeasured,omitempty"`
}

// Problem is a planted one. Left is nil when nobody can tell whether it is still there.
type Problem struct {
	ID        string `json:"id"`
	Class     string `json:"class"`
	CoachRule bool   `json:"coach_rule"`
	Left      *bool  `json:"left"`
}

func (s State) measured() bool {
	return s.Problems != nil || s.Quality != nil || s.Tokens != nil || s.RequestCompleted != nil || s.Seconds != nil
}

// left is the share of the chosen problems that are still there, or nil without one that can be told.
func (s State) left(chosen func(Problem) bool) *float64 {
	known, there := 0.0, 0.0
	for _, problem := range s.Problems {
		if problem.Left == nil || !chosen(problem) {
			continue
		}
		known++
		if *problem.Left {
			there++
		}
	}
	if known == 0 {
		return nil
	}
	share := there / known
	return &share
}

func (s State) cognitive() *float64 {
	if s.Quality == nil {
		return nil
	}
	total := float64(s.Quality.Cognitive)
	return &total
}

// needsRules says of a problem whether it is a mistake only because the project wrote a rule against it.
func (p Plan) needsRules(problem Problem) bool {
	return slices.Contains(p.Judging.NeedRules, problem.Class)
}

// counts are the problems that count in a cell.
func (p Plan) counts(cell string) func(Problem) bool {
	found, _ := p.cell(cell)
	return func(problem Problem) bool { return found.Rules || !p.needsRules(problem) }
}
