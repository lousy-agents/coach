package reviewgrade_test

import (
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrecords"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewtasks"
)

// hookRecord is an author session in which the hook showed the messages, and the agent ran Coach once itself.
func hookRecord(task reviewtasks.Task, tree workspace, messages ...string) reviewrecords.Record {
	GinkgoHelper()
	record := recordOf(task, tree, tree)
	record.Step, record.Reviewer = "author_with_hook", nil
	author := record.Processes[0]
	author.Role = "author"
	run := func(trigger, output string) reviewrecords.CoachRun {
		return reviewrecords.CoachRun{
			Trigger: trigger, StartedAt: author.StartedAt.Add(time.Second), DurationMS: reviewrecords.Known[int64](5),
			ExitCode: reviewrecords.Known[int64](2), Output: output,
		}
	}
	author.CoachRuns = []reviewrecords.CoachRun{run("agent", "- complexity.cognitive_complexity (high) internal/service/rate.go:4, Rate: the agent's own run.\n")}
	for _, message := range messages {
		author.CoachRuns = append(author.CoachRuns, run("hook", message))
	}
	record.Processes = []reviewrecords.Process{author}
	return record
}

func marks(grades reviewrecords.Grades) []string {
	marks := []string{}
	for i, finding := range grades.Findings {
		Expect(finding.Position).To(Equal(i + 1))
		mark := finding.Mark
		if finding.Problem != nil {
			mark += " " + *finding.Problem
		}
		marks = append(marks, mark)
	}
	return marks
}

var _ = Describe("the findings that a review reported", func() {
	It("keep their places when a line cannot be read, and that line matches nothing (R19)", func() {
		task := sampleTask("go-sample")
		tree := allProblems(task)
		lines := []string{"I found this:", findingLine("internal/service/total.go", 7, "error_handling", "The error is dropped.")}

		grades := gradeWith(exiting(0), task, recordOf(task, tree, tree, lines...))

		Expect(marks(grades)).To(Equal([]string{"unconfirmed", "matched p3"}))
	})

	It("are matched in the tree that was reviewed, not in the planted one or the last one (R19)", func() {
		task := sampleTask("go-sample")
		moved := "// one\n// two\n// three\n// four\n// five\n// six\n// seven\n// eight\n// nine\n// ten\n// eleven\n// twelve\n\npackage service"
		reviewed := allProblems(task).replace("internal/service/total.go", "package service", moved)
		line := findingLine("internal/service/total.go", 20, "error_handling", "The error is dropped.")

		grades := gradeWith(exiting(0), task, recordOf(task, reviewed, allProblems(task), line))

		Expect(marks(grades)).To(Equal([]string{"matched p3"}))
	})

	It("are those of the hook's messages in a step that has the hook, counted on across messages (R19)", func() {
		task := sampleTask("go-sample")
		record := hookRecord(task, allProblems(task),
			"coach found 2 new finding(s).\n- complexity.cognitive_complexity (high) internal/service/rate.go:4, Rate: is complex.\n- state.unrelated_rule (low) internal/api/api.go:2, Show: something.\n",
			"coach found 1 new finding(s).\n- architecture.layer_violation (advisory) internal/api/known.go:3, internal/api->internal/store: imports.\n",
		)

		grades := gradeWith(exiting(0), task, record)

		Expect(marks(grades)).To(Equal([]string{"matched p2", "unconfirmed", "matched p1"}))
	})

	It("of a later hook run are matched by the function they name when their lines have moved on (R19)", func() {
		task := sampleTask("go-sample")
		tree := allProblems(task)
		record := hookRecord(task, tree, "- complexity.cognitive_complexity (high) internal/service/rate.go:44, Rate: is complex.\n- complexity.cognitive_complexity (high) internal/service/rate.go:44, Other: is complex.\n")

		Expect(marks(gradeWith(exiting(0), task, record))).To(Equal([]string{"matched p2", "unconfirmed"}))
	})

	It("match no problem in a task where none was planted (R19)", func() {
		task := sampleTask("go-sample")
		lines := perfectReview(task)
		task.HasProblems = false
		clean := workspaceOf(task, reviewtasks.Variant{})

		grades := gradeWith(exiting(0), task, recordOf(task, clean, clean, lines...))

		Expect(grades.Problems).To(BeEmpty())
		Expect(grades.Findings).To(HaveEach(HaveField("Mark", "unconfirmed")))
	})
})
