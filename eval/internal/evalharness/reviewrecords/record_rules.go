package reviewrecords

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
)

// stepRoles lists the processes of each step in order (design section 3). A step that is not here runs none.
var stepRoles = map[string][]string{
	"author": {"author"}, "author_with_hook": {"author"}, "coach_tool": {"review_and_act"},
	"blind": {"review", "act"}, "coach_hook_then_blind": {"review", "act"}, "coach_tool_then_blind": {"review", "act"},
}

// checkRecord checks what the schema cannot say: how parts of a record have to agree.
func checkRecord(record Record) error {
	problems := []error{checkRoles(record), checkTrees(record), checkTimes(record.StartedAt, record.EndedAt)}
	if (record.Reviewer != nil) != strings.HasSuffix(record.Step, "blind") {
		problems = append(problems, errors.New("reviewer names the blind reviewer, in exactly the steps that have one"))
	}
	for i, process := range record.Processes {
		for _, err := range checkProcess(process) {
			problems = append(problems, fmt.Errorf("processes[%d].%w", i, err))
		}
	}
	return errors.Join(problems...)
}

// checkRoles keeps "it did not run" apart from "it was not recorded": a completed step has all its processes, except
// that a review which found nothing needs no act turn.
func checkRoles(record Record) error {
	want, got := stepRoles[record.Step], []string{}
	for _, process := range record.Processes {
		got = append(got, process.Role)
	}
	findings, known := record.Findings.Value()
	nothingToActOn := known && len(findings) == 0 && len(got) > 0
	mayBeShorter := record.Exit.Reason != "completed" || nothingToActOn
	if slices.Equal(got, want) || mayBeShorter && len(got) < len(want) && slices.Equal(got, want[:len(got)]) {
		return nil
	}
	return fmt.Errorf("processes: step %s, exit %s, runs %v, not %v", record.Step, record.Exit.Reason, want, got)
}

func checkTrees(record Record) error {
	var moments []string
	for _, tree := range record.Trees {
		if slices.Contains(moments, tree.At) {
			return fmt.Errorf("trees: %s is recorded twice", tree.At)
		}
		moments = append(moments, tree.At)
	}
	if record.Exit.Reason != "completed" {
		return nil
	}
	if !slices.Contains(moments, "end") {
		return errors.New("trees: a completed step has an end tree")
	}
	if len(stepRoles[record.Step]) > 0 && record.Step != "author" && record.Step != "author_with_hook" && !slices.Contains(moments, "review") {
		return errors.New("trees: a completed review has the tree it saw")
	}
	return nil
}

func checkTimes(started, ended time.Time) error {
	if started.IsZero() {
		return errors.New("started_at is not set")
	}
	if ended.Before(started) {
		return errors.New("ended_at is before started_at")
	}
	return nil
}
