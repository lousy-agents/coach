package reviewgrade_test

import (
	"os"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewgrade"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrecords"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewtasks"
)

// hookSession is the record of an author session in which the code was as in before when the hook first ran.
func hookSession(task reviewtasks.Task, before, end workspace) reviewrecords.Record {
	record := recordOf(task, before, end)
	record.Step, record.Reviewer = "author_with_hook", nil
	author, runs := record.Processes[0], 1
	author.Role, author.ExpectedHookRuns = "author", &runs
	author.CoachRuns = []reviewrecords.CoachRun{{
		Trigger: "hook", StartedAt: author.StartedAt, DurationMS: reviewrecords.Known[int64](1), ExitCode: reviewrecords.Known[int64](0),
	}}
	record.Processes = []reviewrecords.Process{author}
	return record
}

var _ = Describe("a session with the hook", func() {
	It("is graded as the code was before the hook first ran too (R65)", func() {
		task := sampleTask("go-sample")
		solved := workspaceOf(task, reviewtasks.Variant{Solution: true})

		grades := gradeOnHost(task, hookSession(task, allProblems(task), solved))

		Expect(grades.BeforeHook).NotTo(BeNil())
		Expect(grades.BeforeHook.RequestCompleted).To(Equal(reviewrecords.Known(false)))
		Expect(grades.BeforeHook.NothingBroken).To(Equal(reviewrecords.Known(true)))
		Expect(grades.RequestCompleted).To(Equal(reviewrecords.Known(true)))
	})

	It("is graded against the project without rules when it ran in one (R65)", func() {
		task, err := reviewtasks.Load(filepath.Join("..", "..", "..", "fixtures", "review", "go", "go-01"))
		Expect(err).NotTo(HaveOccurred())
		tree := allProblems(task.WithoutRules())
		record := hookSession(task, tree, tree)
		record.Task.Rules, record.Task.SHA256 = "absent", tree.treeHash()

		Expect(presence(gradeOnHost(task, record), "review")).To(And(Not(BeEmpty()), HaveEach("true")))
	})
})

var _ = Describe("coach-eval review-grade --before-hook-only", func() {
	It("says nothing of what the hook changed (R65)", func() {
		standInDocker(runInMount)
		at, held := filepath.Join(GinkgoT().TempDir(), "raw"), GinkgoT().TempDir()
		task := sampleTask("ts-sample")
		record := hookSession(task, allProblems(task), workspaceOf(task, reviewtasks.Variant{Solution: true}))
		args := append(common(tasksRoot())[:6], "--records", at, "--held", held, "--before-hook-only")
		protocol, err := os.ReadFile(args[3])
		Expect(err).NotTo(HaveOccurred())
		record.Protocol.SHA256 = reviewrecords.SHA256(protocol)
		_, err = reviewrecords.Store{Dir: at, HeldDir: held, Known: []string{"sample-host"}}.Write(record)
		Expect(err).NotTo(HaveOccurred())

		Expect(runCommand(reviewGrade, args...).code).To(Equal(reviewgrade.CommandOK))

		data, err := os.ReadFile(filepath.Join(at, record.Name()+".grades.1.json"))
		Expect(err).NotTo(HaveOccurred())
		grades, err := reviewrecords.DecodeGrades(data)
		Expect(err).NotTo(HaveOccurred())
		Expect(presence(grades, "review")).To(HaveEach("true"))
		Expect(presence(grades, "end")).To(HaveEach("unknown"))
		Expect(grades.BeforeHook.NothingBroken).To(Equal(reviewrecords.Known(true)))
		Expect(grades.RequestCompleted).To(Equal(reviewrecords.Unknown[bool]("not_graded")))
		Expect(grades.Findings).To(BeEmpty())
	})
})
