package modelstudy

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"slices"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrecords"
)

const (
	problemsLeft = "problems_left"
	complexity   = "complexity"
	asked        = "asked"
	dropped      = "dropped"
)

// Plan is what the judging reads of the study's protocol.
type Plan struct {
	Cells []Cell `json:"cells"`
	Trial struct {
		Tasks []string `json:"tasks"`
		Cells []string `json:"cells"`
		// LeastLeft is how many problems of Coach's kinds the cheaper model has to leave in the trial.
		LeastLeft int `json:"least_left"`
		// FewestTasks is how many tasks need a measured session in every cell of the plan.
		FewestTasks int `json:"fewest_tasks"`
	} `json:"trial"`
	Main struct {
		Cells     []string          `json:"cells"`
		Tasks     int               `json:"tasks"`
		Repeats   int               `json:"repeats"`
		Questions map[string]string `json:"questions"`
	} `json:"main"`
	Judging Judging          `json:"judging"`
	Prices  map[string]Price `json:"prices_per_million_tokens"`

	sha256 string
}

type Cell struct {
	ID    string `json:"id"`
	Model string `json:"model"`
	Rules bool   `json:"rules"`
}

// Judging has the numbers that decide, so that they are fixed and published with the plan.
type Judging struct {
	Stronger string `json:"stronger"`
	Cheaper  string `json:"cheaper"`
	// NeedRules are the kinds of problem that are no mistake in a project that has not written its rules down.
	NeedRules        []string `json:"need_rules"`
	ProblemsMargin   float64  `json:"problems_margin"`
	ComplexityMargin float64  `json:"complexity_margin"`
	Level            float64  `json:"level"`
	FewestRepeats    int      `json:"fewest_repeats"`
}

// ReadPlan reads the protocol and refuses one that leaves a number out.
func ReadPlan(path string) (Plan, error) {
	var plan Plan
	data, err := os.ReadFile(path)
	if err != nil {
		return plan, err
	}
	if err := json.Unmarshal(data, &plan); err != nil {
		return plan, fmt.Errorf("%s: %w", path, err)
	}
	plan.sha256 = reviewrecords.SHA256(data)
	j := plan.Judging
	if j.Stronger == "" || j.Cheaper == "" || j.ProblemsMargin <= 0 || j.ComplexityMargin <= 1 || j.Level <= 0 || j.Level >= 1 || j.FewestRepeats < 1 || plan.Trial.LeastLeft < 1 || plan.Trial.FewestTasks < 2 {
		return plan, errors.New("the plan does not state every number that decides")
	}
	return plan, nil
}

func (p Plan) cell(id string) (Cell, bool) {
	i := slices.IndexFunc(p.Cells, func(cell Cell) bool { return cell.ID == id })
	if i < 0 {
		return Cell{}, false
	}
	return p.Cells[i], true
}

// pair is the cheaper and the stronger model with the same setting of the rules.
func (p Plan) pair(rules bool) ([]string, error) {
	pair := []string{"", ""}
	for _, cell := range p.Cells {
		if cell.Rules != rules {
			continue
		}
		switch cell.Model {
		case p.Judging.Cheaper:
			pair[0] = cell.ID
		case p.Judging.Stronger:
			pair[1] = cell.ID
		}
	}
	if slices.Contains(pair, "") {
		return nil, fmt.Errorf("the plan has no cell for both models with rules=%t", rules)
	}
	return pair, nil
}

// decided says why the plan is not one that the main runs can be judged by. The order of the two cells matters: the
// first is the cheaper model, and the other way round the answer would be to another question.
func (p Plan) decided() error {
	if len(p.Main.Cells) != 2 {
		return errors.New("the plan does not name the two cells of the main runs")
	}
	first, _ := p.cell(p.Main.Cells[0])
	if pair, err := p.pair(first.Rules); err != nil || !slices.Equal(pair, p.Main.Cells) {
		return errors.New("main.cells does not name the cheaper and then the stronger model with the same setting of the rules")
	}
	for _, name := range []string{problemsLeft, complexity} {
		if state := p.Main.Questions[name]; state != asked && state != dropped {
			return fmt.Errorf("the plan does not say whether it asks %s", name)
		}
	}
	return nil
}
