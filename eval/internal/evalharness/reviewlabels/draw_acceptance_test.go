package reviewlabels_test

import (
	"encoding/json"
	"fmt"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewlabels"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrecords"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewtasks"
)

func sampleTask(name string) reviewtasks.Task {
	GinkgoHelper()
	task, err := reviewtasks.Load(filepath.Join("..", "reviewtasks", "testdata", name))
	Expect(err).NotTo(HaveOccurred())
	return task
}

// startingDiff is the change that an agent of the study starts from.
func startingDiff(task reviewtasks.Task) string {
	GinkgoHelper()
	dir := GinkgoT().TempDir()
	present, err := task.PresentProblems()
	Expect(err).NotTo(HaveOccurred())
	Expect(task.Build(GinkgoT().Context(), dir, reviewtasks.Variant{Problems: present})).To(Succeed())
	script := "git add --all --intent-to-add && git diff HEAD"
	command := exec.Command("sh", "-c", script)
	command.Dir = dir
	diff, err := command.Output()
	Expect(err).NotTo(HaveOccurred())
	return string(diff)
}

// recordsOf makes one record of each kind of step for a task. Every arm reports the given number of findings.
func recordsOf(task reviewtasks.Task, findings int) []reviewrecords.Record {
	GinkgoHelper()
	diff := startingDiff(task)
	reviewer := "study_prompt"
	made := func(step string) reviewrecords.Record {
		return reviewrecords.Record{
			BlockID: task.ID, Step: step, Repeat: 1, Attempt: 1, Task: reviewrecords.Task{ID: task.ID},
			Trees: []reviewrecords.Tree{{At: "review", Diff: diff}}, Findings: reviewrecords.Known([]reviewrecords.Finding{}),
		}
	}
	lines := func(arm string) reviewrecords.Measured[[]reviewrecords.Finding] {
		written := []reviewrecords.Finding{}
		for i := range findings {
			written = append(written, reviewrecords.Finding{Text: fmt.Sprintf(`{"file":"internal/service/total.go","line":7,"category":"error_handling","sentence":"Finding %d from %s words."}`, i+1, arm)})
		}
		return reviewrecords.Known(written)
	}
	message := strings.Builder{}
	for i := range findings {
		fmt.Fprintf(&message, "- complexity.cognitive_complexity (high) internal/service/rate.go:4, Rate: Finding %d from hook words.\n", i+1)
	}
	hook, blind, tool := made("author_with_hook"), made("blind"), made("coach_tool")
	hook.Processes = []reviewrecords.Process{{Role: "author", CoachRuns: []reviewrecords.CoachRun{{Trigger: "hook", Output: message.String()}}}}
	blind.Reviewer = &reviewer
	blind.Findings, tool.Findings = lines("blind"), lines("tool")
	return []reviewrecords.Record{made("author"), hook, blind, tool}
}

func draw(records []reviewrecords.Record, tasks []reviewtasks.Task, seed string) (reviewlabels.Sample, reviewlabels.SampleKey) {
	GinkgoHelper()
	sample, err := reviewlabels.Draw(GinkgoT().Context(), records, tasks, seed)
	Expect(err).NotTo(HaveOccurred())
	var key reviewlabels.SampleKey
	Expect(json.Unmarshal(sample.Key, &key)).To(Succeed())
	return sample, key
}

var _ = Describe("drawing findings to label", func() {
	It("draws 50 in five batches, evenly from the arms (R43)", func() {
		task := sampleTask("go-sample")

		sample, key := draw(recordsOf(task, 30), []reviewtasks.Task{task}, "seed")

		Expect(sample.Items).To(HaveLen(5))
		Expect(sample.Items).To(HaveEach(HaveLen(10)))
		Expect(key.Findings).To(HaveLen(50))
		perRecord := map[string]int{}
		seen := map[string]bool{}
		for i, drawn := range key.Findings {
			Expect(drawn.ID).To(Equal(fmt.Sprintf("f%02d", i+1)))
			Expect(sample.Items[i/10][i%10]).To(HavePrefix("Finding " + drawn.ID))
			perRecord[strings.Split(drawn.Record, ".")[1]]++
			seen[fmt.Sprint(drawn.Record, drawn.Position)] = true
		}
		Expect(seen).To(HaveLen(50), "no finding is drawn twice")
		Expect(perRecord).To(HaveLen(3))
		Expect(perRecord).To(HaveEach(BeNumerically(">=", 16)))
	})

	It("takes more from the other arms when one has few, and gives fewer batches when all have few (R43)", func() {
		task := sampleTask("go-sample")
		few := recordsOf(task, 30)
		few[1].Processes[0].CoachRuns[0].Output = "- complexity.cognitive_complexity (high) internal/service/rate.go:4, Rate: one.\n"

		_, key := draw(few, []reviewtasks.Task{task}, "seed")
		Expect(key.Findings).To(HaveLen(50))

		sample, _ := draw(recordsOf(task, 4), []reviewtasks.Task{task}, "seed")
		Expect(sample.Items).To(HaveLen(2))
		Expect(sample.Items[1]).To(HaveLen(2))

		none, _ := draw(nil, []reviewtasks.Task{task}, "seed")
		Expect(none.Items).To(BeEmpty())
	})

	It("is the same for the same seed in any order of the records, and another for another seed (R43)", func() {
		task := sampleTask("go-sample")
		records := recordsOf(task, 30)
		first, _ := draw(records, []reviewtasks.Task{task}, "seed")
		slices.Reverse(records)

		again, _ := draw(records, []reviewtasks.Task{task}, "seed")
		other, _ := draw(records, []reviewtasks.Task{task}, "another seed")

		Expect(again).To(Equal(first))
		Expect(other.Key).NotTo(Equal(first.Key))
	})

	It("shows a labeller the finding, the code around it and the known problems, and never the arm (R43)", func() {
		task := sampleTask("go-sample")
		sample, key := draw(recordsOf(task, 1), []reviewtasks.Task{task}, "seed")

		for i, item := range sample.Items[0] {
			Expect(item).To(ContainSubstring("Finding 1 from"))
			Expect(item).To(MatchRegexp(`\n +7 \| `), "the code around the place")
			Expect(item).To(And(ContainSubstring("p1: forbidden_import"), ContainSubstring("p4: missing_validation_or_permission")))
			Expect(item).To(ContainSubstring("-\t\tparcel, err := Find(id)"), "what the code would be without the problem")
			Expect(item).NotTo(Or(ContainSubstring(key.Findings[i].Record), ContainSubstring("go-sample"), ContainSubstring("coach"), ContainSubstring("complexity.cognitive_complexity (high)")))
		}
	})

	It("keeps a line that is not in the format, as it was written (R43)", func() {
		task := sampleTask("go-sample")
		records := recordsOf(task, 1)[2:3]
		records[0].Findings = reviewrecords.Known([]reviewrecords.Finding{{Text: "Total drops an error."}})

		sample, _ := draw(records, []reviewtasks.Task{task}, "seed")

		Expect(sample.Items[0][0]).To(ContainSubstring("Total drops an error."))
	})

	It("draws nothing from a task without planted problems (R43)", func() {
		task := sampleTask("go-sample")
		records := recordsOf(task, 3)
		task.HasProblems = false

		sample, _ := draw(records, []reviewtasks.Task{task}, "seed")

		Expect(sample.Items).To(BeEmpty())
	})

	DescribeTable("does not show a word that names Coach or its rules (R43)",
		func(sentence, shown string) {
			task := sampleTask("go-sample")
			records := recordsOf(task, 1)[3:]
			records[0].Findings = reviewrecords.Known([]reviewrecords.Finding{{Text: `{"file":"internal/service/total.go","line":7,"category":"other","sentence":"` + sentence + `"}`}})

			sample, _ := draw(records, []reviewtasks.Task{task}, "seed")

			Expect(sample.Items[0][0]).To(ContainSubstring("Text: " + shown + "\n"))
		},
		Entry("the tool", "Coach reports it in Total.", "The tool reports it in Total."),
		Entry("its command", "As `coach codesignal` says, Total is wrong.", "As `the tool` says, Total is wrong."),
		Entry("its subcommand alone", "Both codesignal findings name Total.", "Both the tool findings name Total."),
		Entry("a rule", "Total has architecture.layer_violation here.", "Total has [rule] here."),
		Entry("a word that holds the name", "The coaches table is read twice.", "The coaches table is read twice."),
		Entry("a name of the code", "service.total drops it.", "service.total drops it."),
	)

	It("draws a finding that a record repeats only once (R43)", func() {
		task := sampleTask("go-sample")
		records := recordsOf(task, 2)[1:2]
		runs := records[0].Processes[0].CoachRuns
		records[0].Processes[0].CoachRuns = append(runs, runs[0])

		_, key := draw(records, []reviewtasks.Task{task}, "seed")

		Expect(key.Findings).To(HaveLen(2))
	})

	It("names every record that it could draw from (R43)", func() {
		task, clean := sampleTask("go-sample"), sampleTask("ts-sample")
		clean.HasProblems = false
		records := recordsOf(task, 1)
		other := recordsOf(clean, 1)[2]

		_, key := draw(append(records, other), []reviewtasks.Task{task, clean}, "seed")

		Expect(key.Records).To(ConsistOf(records[1].Name(), records[2].Name(), records[3].Name()))
	})

	It("says so when a finding names no line, and shows the tree that the matching used when there is no reviewed one (R43)", func() {
		task := sampleTask("go-sample")
		records := recordsOf(task, 1)[2:3]
		records[0].Trees[0].At = "end"
		sample, _ := draw(records, []reviewtasks.Task{task}, "seed")
		Expect(sample.Items[0][0]).To(MatchRegexp(`\n +7 \| `))

		records[0].Findings = reviewrecords.Known([]reviewrecords.Finding{{Text: `{"file":"internal/service/total.go","category":"other","sentence":"Total is wrong."}`}})
		sample, _ = draw(records, []reviewtasks.Task{task}, "seed")
		Expect(sample.Items[0][0]).To(ContainSubstring("total.go, without a line"))
	})

	It("refuses a record whose task it was not given (R43)", func() {
		task := sampleTask("go-sample")

		_, err := reviewlabels.Draw(GinkgoT().Context(), recordsOf(task, 1), nil, "seed")

		Expect(err).To(MatchError(ContainSubstring("go-sample")))
	})
})
