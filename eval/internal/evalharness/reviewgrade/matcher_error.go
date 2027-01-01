package reviewgrade

import (
	"fmt"
	"slices"

	"github.com/lousy-agents/coach/eval/internal/evalgrade/findingmatch"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewtasks"
)

// ConstructedFinding is a finding written with a known answer: the planted problem it is about, or none.
type ConstructedFinding struct {
	Task    string               `json:"task"`
	About   *string              `json:"about"`
	Kind    string               `json:"kind"`
	Finding findingmatch.Finding `json:"finding"`
}

// MatcherError compares the matcher's decisions with the known answers. The findings are constructed, so it says which
// mistakes the matcher makes and not how often reviewers cause them.
type MatcherError struct {
	Findings int `json:"findings"`
	// About is how many findings are about a planted problem.
	About            int          `json:"about_a_problem"`
	Place            MatcherCount `json:"place"`
	PlaceAndCategory MatcherCount `json:"place_and_category"`
}

// MatcherCount counts wrong decisions. False is a match with a problem that the finding is not about, and Missed is a
// finding about a problem that was not matched with it. A match with the wrong problem counts in both.
type MatcherCount struct {
	False  int `json:"false_matches"`
	Missed int `json:"missed"`
}

// MeasureMatcher decides each constructed finding on the planted tree of its task.
func MeasureMatcher(rules findingmatch.Rules, tasks []reviewtasks.Task, constructed []ConstructedFinding) (MatcherError, error) {
	measured := MatcherError{Findings: len(constructed)}
	for _, made := range constructed {
		i := slices.IndexFunc(tasks, func(task reviewtasks.Task) bool { return task.ID == made.Task })
		if i < 0 {
			return MatcherError{}, fmt.Errorf("a constructed finding is for task %q, which is not given", made.Task)
		}
		key, err := tasks[i].Key()
		if err != nil {
			return MatcherError{}, err
		}
		mark := findingmatch.Match(rules, key, findingmatch.Unchanged, []findingmatch.Finding{made.Finding})[0]
		if made.About != nil {
			measured.About++
		}
		measured.Place.count(made.About, mark.Problem, mark.Kind == findingmatch.Matched)
		measured.PlaceAndCategory.count(made.About, mark.Problem, mark.Kind == findingmatch.Matched && mark.CategoryAgrees)
	}
	return measured, nil
}

func (c *MatcherCount) count(about *string, problem string, matched bool) {
	right := about != nil && *about == problem
	if matched && !right {
		c.False++
	}
	if about != nil && !(matched && right) {
		c.Missed++
	}
}
