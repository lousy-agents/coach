package recordedblocks

import (
	"slices"
	"strings"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewanalysis"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrecords"
)

// result adds up an arm's steps. The last step's end tree is the arm's, and its first review saw the problems first.
func (a *attempt) result(arm string) reviewanalysis.Result {
	steps := arms[arm]
	last := a.steps[steps[len(steps)-1]]
	zero := 0.0
	result := reviewanalysis.Result{
		Exit: "completed", Completed: flag(last.grades.RequestCompleted), NothingBroken: flag(last.grades.NothingBroken),
		Milliseconds: &zero, Tokens: &reviewanalysis.Tokens{},
	}
	for _, step := range steps {
		record := a.steps[step]
		if result.Exit == "completed" {
			result.Exit = exitOf(record.Record)
		}
		if step != "author" {
			added := added(record.Record)
			result.Milliseconds = plus(result.Milliseconds, added.milliseconds)
			result.Tokens = result.Tokens.Plus(added.tokens)
		}
		for _, finding := range record.grades.Findings {
			result.Findings.Count(finding.Mark)
		}
	}
	result.UncachedTokens, result.TotalTokens = result.Tokens.Uncached(), result.Tokens.Total()
	result.Problems = a.problems(steps)
	return result
}

// exitOf names a failure that the CLI's own exit does not show. A session that was cut short may have ended before its
// hook could run, so there the exit itself is the reason.
func exitOf(record reviewrecords.Record) string {
	_, listed := record.Findings.Value()
	switch {
	case record.Exit.Reason != "completed":
		return record.Exit.Reason
	case hookNeverRan(record.Processes):
		return "hook_did_not_run"
	case strings.HasPrefix(record.Step, "author") || listed:
		return record.Exit.Reason
	}
	return "no_findings_list"
}

func (a *attempt) problems(steps []string) []reviewanalysis.Problem {
	first, last := a.steps[steps[0]].grades, a.steps[steps[len(steps)-1]].grades
	var problems []reviewanalysis.Problem
	for _, planted := range last.Problems {
		problem := reviewanalysis.Problem{ID: planted.ID, Class: planted.Class, Inside: planted.CoachRules == "inside", AtEnd: flag(planted.Present["end"]), EndUnknown: planted.Present["end"].Reason()}
		for _, before := range first.Problems {
			if before.ID == planted.ID {
				problem.AtReview = flag(before.Present["review"])
			}
		}
		for _, step := range steps {
			for _, finding := range a.steps[step].grades.Findings {
				if finding.Problem != nil && *finding.Problem == planted.ID {
					problem.NamedByPlace = true
					problem.NamedByCategory = problem.NamedByCategory || finding.CategoryAgrees != nil && *finding.CategoryAgrees
				}
			}
		}
		problems = append(problems, problem)
	}
	return problems
}

func flag(measured reviewrecords.Measured[bool]) *bool {
	if value, known := measured.Value(); known {
		return &value
	}
	return nil
}

func plus(a, b *float64) *float64 {
	if a == nil || b == nil {
		return nil
	}
	total := *a + *b
	return &total
}

func hookNeverRan(processes []reviewrecords.Process) bool {
	return slices.ContainsFunc(processes, func(process reviewrecords.Process) bool {
		return *process.ExpectedHookRuns > 0 && hookRuns(process) == 0
	})
}

// hookRanUnexpectedly means that the harness gave an arm the hook of another one.
func hookRanUnexpectedly(processes []reviewrecords.Process) bool {
	return slices.ContainsFunc(processes, func(process reviewrecords.Process) bool {
		return *process.ExpectedHookRuns == 0 && hookRuns(process) > 0
	})
}
