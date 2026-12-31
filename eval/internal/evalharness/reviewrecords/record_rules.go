package reviewrecords

import (
	"errors"
	"fmt"
)

// parentSteps is what each step is built from (design section 3). A step that is not here has no parent.
var parentSteps = map[string]string{
	"none": "S0", "blind": "S0", "coach_tool": "S0", "self_review": "S0",
	"coach_hook": "S1", "coach_hook_then_blind": "S1", "coach_tool_then_blind": "coach_tool",
}

// checkRecord checks what the schema cannot say: how parts of a record have to agree.
func checkRecord(record Record) error {
	problems := []error{checkParent(record), checkProcessCount(record)}
	if record.EndedAt.Before(record.StartedAt) {
		problems = append(problems, errors.New("ended_at is before started_at"))
	}
	for i, process := range record.Processes {
		for _, err := range checkProcess(process) {
			problems = append(problems, fmt.Errorf("processes[%d].%w", i, err))
		}
	}
	for i, problem := range record.Grades.Problems {
		if !judgedOnEveryTree(problem, record.Trees) {
			problems = append(problems, fmt.Errorf("grades.problems[%d].present must name exactly the recorded trees", i))
		}
	}
	return errors.Join(problems...)
}

func checkParent(record Record) error {
	want := parentSteps[record.Step]
	got := ""
	if record.Parent != nil {
		got = record.Parent.Step
	}
	if got != want {
		return fmt.Errorf("parent: step %s is built from %q, not %q", record.Step, want, got)
	}
	return nil
}

// checkProcessCount keeps "nothing ran" apart from "nothing was recorded". The none and coach_hook arms add nothing to
// the session they end, and only a harness error or a usage limit can stop another step before its first process.
func checkProcessCount(record Record) error {
	addsNothing := record.Step == "none" || record.Step == "coach_hook"
	stoppedEarly := record.Exit.Reason == "harness_error" || record.Exit.Reason == "usage_limit"
	ran := len(record.Processes) > 0
	if addsNothing && ran {
		return fmt.Errorf("processes: step %s runs none", record.Step)
	}
	if !addsNothing && !ran && !stoppedEarly {
		return fmt.Errorf("processes: step %s exited %s without one", record.Step, record.Exit.Reason)
	}
	return nil
}

func judgedOnEveryTree(problem Problem, trees []Tree) bool {
	for _, tree := range trees {
		if _, judged := problem.Present[tree.At]; !judged {
			return false
		}
	}
	return len(problem.Present) == len(trees)
}
