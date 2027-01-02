package modelstudy_test

import (
	"fmt"

	"github.com/lousy-agents/coach/eval/internal/evalharness/modelstudy"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewquality"
)

// plan is a small one: the trial's rule needs 2 problems left, and the main runs have 6 tasks and 3 repeats.
func plan() modelstudy.Plan {
	var plan modelstudy.Plan
	plan.Cells = []modelstudy.Cell{
		{ID: "opus_rules", Model: "opus", Rules: true}, {ID: "opus_no-rules", Model: "opus"},
		{ID: "sonnet_rules", Model: "sonnet", Rules: true}, {ID: "sonnet_no-rules", Model: "sonnet"},
	}
	plan.Main.Tasks, plan.Main.Repeats = 6, 3
	plan.Main.Cells = []string{"sonnet_rules", "opus_rules"}
	plan.Main.Questions = map[string]string{"problems_left": "asked", "complexity": "asked"}
	plan.Trial.Tasks = []string{"t1", "t2"}
	plan.Trial.Cells = []string{"sonnet_rules", "sonnet_no-rules", "opus_no-rules"}
	plan.Trial.LeastLeft, plan.Trial.FewestTasks = 2, 2
	plan.Judging = modelstudy.Judging{
		Stronger: "opus", Cheaper: "sonnet", NeedRules: []string{"forbidden_import", "skipped_layer"},
		ProblemsMargin: 0.10, ComplexityMargin: 1.10, Level: 0.975, FewestRepeats: 2,
	}
	return plan
}

// session has one problem of each kind: one that Coach has a rule for, one that needs the project's rules, and another.
func session(task, cell string, repeat int, before, end modelstudy.State) modelstudy.Session {
	made := modelstudy.Session{Record: fmt.Sprintf("%s_%s.%d", task, cell, repeat), Task: task, Language: "go", Cell: cell, Repeat: repeat, Before: before, End: end}
	return made
}

func state(mutation, layer, boundary bool, cognitive int) modelstudy.State {
	yes, dollars, seconds := true, 0.5, 60.0
	return modelstudy.State{
		Problems: []modelstudy.Problem{
			{ID: "p1", Class: "parameter_mutation", CoachRule: true, Left: &mutation},
			{ID: "p2", Class: "forbidden_import", CoachRule: true, Left: &layer},
			{ID: "p3", Class: "wrong_boundary_condition_or_argument", Left: &boundary},
		},
		RequestCompleted: &yes, NothingBroken: &yes, Quality: &reviewquality.Quality{Functions: 1, Cognitive: cognitive, Lines: 10}, Dollars: &dollars, Seconds: &seconds,
	}
}
