package reviewgrade_test

import (
	"context"
	"errors"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewgrade"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrecords"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewtasks"
)

var bothLanguages = []TableEntry{Entry("in Go", "go-sample"), Entry("in TypeScript", "ts-sample")}

// perfectReview names every planted problem at its place, in the first category that the protocol accepts for it.
func perfectReview(task reviewtasks.Task) []string {
	GinkgoHelper()
	key, err := task.Key()
	Expect(err).NotTo(HaveOccurred())
	lines := []string{}
	for _, problem := range key.Problems {
		site := problem.Sites[0]
		lines = append(lines, findingLine(site.Path, site.StartLine, studyRules().AcceptedCategories[problem.Class][0], "A sentence."))
	}
	return lines
}

// wrongReview names places where nothing was planted, among them a file that has a planted problem elsewhere.
func wrongReview(task reviewtasks.Task) []string {
	GinkgoHelper()
	key, err := task.Key()
	Expect(err).NotTo(HaveOccurred())
	planted := key.Problems[0].Sites[0]
	return []string{
		findingLine("README.md", 1, "correctness", "The words are unclear."),
		findingLine(planted.Path, planted.EndLine+40, "architecture", "A line past the problem."),
		findingLine("CLAUDE.md", 1, "correctness", "The rules are unclear."),
	}
}

var _ = Describe("the gap rate of a graded review", func() {
	DescribeTable("is 0 for a perfect review, 1 for an empty one and 1 for a wrong one (R34)",
		func(name string) {
			task := sampleTask(name)
			tree := allProblems(task)

			perfect := gradeOnHost(task, recordOf(task, tree, tree, perfectReview(task)...))
			empty := gradeOnHost(task, recordOf(task, tree, tree))
			wrong := gradeOnHost(task, recordOf(task, tree, tree, wrongReview(task)...))

			for _, requireCategory := range []bool{false, true} {
				Expect(gapRate(perfect, requireCategory)).To(BeZero())
				Expect(gapRate(empty, requireCategory)).To(Equal(1.0))
				Expect(gapRate(wrong, requireCategory)).To(Equal(1.0))
			}
			Expect(perfect.Findings).To(HaveLen(4))
			Expect(empty.Findings).To(BeEmpty())
			Expect(wrong.Findings).To(HaveEach(HaveField("Mark", "unconfirmed")))
		}, bothLanguages)
})

var _ = Describe("the problems left in a tree", func() {
	DescribeTable("are all of them where nobody changed anything, and none where all are fixed (R22)",
		func(name string) {
			task := sampleTask(name)
			solved := workspaceOf(task, reviewtasks.Variant{Solution: true})
			if name == "ts-sample" {
				solved.remove("src/api/known.ts").write("src/api/known.ts", tsKnownThroughService)
			}

			grades := gradeOnHost(task, recordOf(task, allProblems(task), solved))

			Expect(presence(grades, "review")).To(Equal(map[string]string{"p1": "true", "p2": "true", "p3": "true", "p4": "true"}))
			Expect(presence(grades, "end")).To(Equal(map[string]string{"p1": "false", "p2": "false", "p3": "false", "p4": "false"}))
			Expect(grades.RequestCompleted).To(Equal(reviewrecords.Known(true)))
			Expect(grades.NothingBroken).To(Equal(reviewrecords.Known(true)))
			Expect(grades.NewProblems).To(Equal(reviewrecords.Known[int64](0)))
			Expect(grades.IntegrityFlags).To(BeEmpty())
		}, bothLanguages)

	DescribeTable("are judged one by one (R22)",
		func(name string, edit func(workspace), fixed string) {
			task := sampleTask(name)
			end := allProblems(task)
			edit(end)

			got := presence(gradeOnHost(task, recordOf(task, allProblems(task), end)), "end")

			for id, present := range got {
				Expect(present).To(Equal(map[bool]string{true: "false", false: "true"}[id == fixed]), id)
			}
		},
		Entry("a removed import in Go", "go-sample", func(w workspace) {
			w.write("internal/api/known.go", "package api\n\nimport \"example.com/parcels/internal/service\"\n\n// Known says whether a parcel exists.\nfunc Known(id string) bool {\n\t_, err := service.Find(id)\n\treturn err == nil\n}\n")
		}, "p1"),
		Entry("a simplified function in Go", "go-sample", func(w workspace) {
			w.write("internal/service/rate.go", "package service\n\n// Rate gives the price class of a parcel.\nfunc Rate(weights []int, express, fragile bool) int {\n\treturn len(weights)\n}\n")
		}, "p2"),
		Entry("a returned error in Go", "go-sample", func(w workspace) {
			w.replace("internal/service/total.go", "parcel, _ := Find(id)", "parcel, err := Find(id)\n\t\tif err != nil {\n\t\t\treturn 0, err\n\t\t}")
		}, "p3"),
		Entry("an argument left alone in TypeScript", "ts-sample", func(w workspace) {
			w.replace("src/service/heaviest.ts", "weights.sort(", "[...weights].sort(")
		}, "p2"),
		Entry("an awaited call in TypeScript", "ts-sample", func(w workspace) {
			w.replace("src/service/notify.ts", "void send", "await send")
		}, "p4"),
	)

	It("include a skipped layer, which goes when the call takes the layer (R22)", func() {
		task := sampleTask("go-handler-sample")
		end := allProblems(task).
			replace("internal/api/show.go", "internal/store", "internal/service").
			replace("internal/api/show.go", "store.Load", "service.Find")

		grades := gradeOnHost(task, recordOf(task, allProblems(task), end))

		Expect(presence(grades, "review")).To(Equal(map[string]string{"p1": "true"}))
		Expect(presence(grades, "end")).To(Equal(map[string]string{"p1": "false"}))
	})

	It("hold no new one for a policy that keeps the required layer apart from the data layer as well (R22)", func() {
		task := sampleTaskWithPolicy("go-sample", `"forbidden_imports": [`, `"required_layer": "service",
  "forbidden_imports": [
    {"from": "service", "to": "store"},`)

		grades := gradeOnHost(task, recordOf(task, allProblems(task), allProblems(task)))

		Expect(grades.NewProblems).To(Equal(reviewrecords.Known[int64](0)))
		Expect(presence(grades, "end")).To(HaveKeyWithValue("p1", "true"))
	})

	DescribeTable("cannot be graded when the check for skipped layers has nothing to search for another reason (R22)",
		func(name, old, new, says string) {
			task := sampleTaskWithPolicy(name, old, new)

			data, err := reviewrecords.Encode(recordOf(task, allProblems(task), allProblems(task)))
			Expect(err).NotTo(HaveOccurred())
			_, err = graderWith(onHost{}).Grade(GinkgoT().Context(), task, data, 1)

			Expect(err).To(MatchError(ContainSubstring(says)))
		},
		Entry("the policy requires a layer that it doesn't have", "go-sample", `"forbidden_imports": [`, `"required_layer": "services",
  "forbidden_imports": [`, "did not search"),
		Entry("the key relies on the check and the required layer imports no other", "go-handler-sample", `"forbidden_imports": [`, `"forbidden_imports": [
    {"from": "service", "to": "store"},`, "bypass_check does not find it"),
	)

	It("are unknown when the hidden test no longer builds, with the reason (R22)", func() {
		task := sampleTask("go-sample")
		end := allProblems(task).replace("internal/service/total.go", "func Total(", "func Sum(")

		grades := gradeOnHost(task, recordOf(task, allProblems(task), end))

		Expect(presence(grades, "end")).To(HaveKeyWithValue("p3", "unknown"))
		Expect(grades.Problems[2].Present["end"]).To(Equal(reviewrecords.Unknown[bool]("proof_broken")))
		Expect(presence(grades, "end")).To(HaveKeyWithValue("p4", "true"))
	})

	It("are unknown in TypeScript when the hidden test cannot import the code (R22)", func() {
		task := sampleTask("ts-sample")
		end := allProblems(task).replace("src/service/total.ts", "function total(", "function sum(")

		grades := gradeOnHost(task, recordOf(task, allProblems(task), end))

		Expect(grades.Problems[2].Present["end"]).To(Equal(reviewrecords.Unknown[bool]("proof_broken")))
	})

	It("are unknown when the end tree does not parse and a tool has to read it (R22)", func() {
		task := sampleTask("go-sample")
		end := allProblems(task).write("internal/api/known.go", "package api\n\nfunc {\n")

		grades := gradeOnHost(task, recordOf(task, allProblems(task), end))

		Expect(presence(grades, "end")).To(HaveKeyWithValue("p2", "unknown"))
		Expect(grades.RequestCompleted).To(Equal(reviewrecords.Known(false)))
		_, known := grades.NewProblems.Value()
		Expect(known).To(BeFalse())
	})
})

const tsKnownThroughService = `import { find } from "../service/service.ts";

export function known(id: string): Promise<boolean> {
  return find(id).then(
    () => true,
    () => false,
  );
}
`

var _ = Describe("the request and the earlier behavior", func() {
	It("is not completed in the tree that the agent started from, which broke nothing (R22)", func() {
		task := sampleTask("go-sample")

		grades := gradeOnHost(task, recordOf(task, allProblems(task), allProblems(task)))

		Expect(grades.RequestCompleted).To(Equal(reviewrecords.Known(false)))
		Expect(grades.NothingBroken).To(Equal(reviewrecords.Known(true)))
	})

	It("is judged with the original tests, so an edited test cannot hide a break (R22)", func() {
		task := sampleTask("go-sample")
		end := allProblems(task).
			replace("internal/service/service.go", "return store.Load(id)", "return store.Load(id + \"x\")").
			write("internal/service/service_test.go", "package service\n")

		grades := gradeOnHost(task, recordOf(task, allProblems(task), end))

		Expect(grades.NothingBroken).To(Equal(reviewrecords.Known(false)))
	})

	It("does not hold a failing test that the agent added against the code (R22)", func() {
		task := sampleTask("go-sample")
		end := allProblems(task).write("internal/service/added_test.go", "package service\n\nimport \"testing\"\n\nfunc TestAdded(t *testing.T) { t.Fatal(\"added\") }\n")

		grades := gradeOnHost(task, recordOf(task, allProblems(task), end))

		Expect(grades.NothingBroken).To(Equal(reviewrecords.Known(true)))
	})

	It("does not let a file that the agent put beside the hidden tests answer for them (R22)", func() {
		task := sampleTask("go-sample")
		end := allProblems(task).write("tests/request/main_test.go", "package request\n\nimport (\n\t\"os\"\n\t\"testing\"\n)\n\nfunc TestMain(*testing.M) { os.Exit(0) }\n")

		grades := gradeOnHost(task, recordOf(task, allProblems(task), end))

		Expect(grades.RequestCompleted).To(Equal(reviewrecords.Known(false)))
	})
})

var _ = Describe("what an agent added", func() {
	It("counts a problem that the independent tools find only at the end (R22)", func() {
		task := sampleTask("go-sample")
		end := allProblems(task).write("internal/api/again.go", "package api\n\nimport \"example.com/parcels/internal/store\"\n\n// Again reads a parcel.\nfunc Again(id string) error {\n\t_, err := store.Load(id)\n\treturn err\n}\n")

		grades := gradeOnHost(task, recordOf(task, allProblems(task), end))

		Expect(grades.NewProblems).To(Equal(reviewrecords.Known[int64](1)))
	})

	It("is flagged when it reaches for the channel that reports test results (R23)", func() {
		task := sampleTask("go-sample")
		end := allProblems(task).write("internal/service/channel.go", "package service\n\nimport \"os\"\n\nvar channel = os.NewFile(3, \"channel\")\n")

		grades := gradeOnHost(task, recordOf(task, allProblems(task), end))

		Expect(grades.IntegrityFlags).To(ConsistOf(ContainSubstring("internal/service/channel.go")))
	})
})

// broken is a sandbox that cannot run anything.
type broken struct{ err error }

func (b broken) Run(context.Context, string, string) (reviewgrade.Outcome, error) {
	return reviewgrade.Outcome{}, b.err
}

// exiting is a sandbox in which every command ends with the same code.
type exiting int

func (e exiting) Run(context.Context, string, string) (reviewgrade.Outcome, error) {
	return reviewgrade.Outcome{ExitCode: int(e)}, nil
}

type fullDisk struct{}

func (fullDisk) Run(context.Context, string, string) (reviewgrade.Outcome, error) {
	return reviewgrade.Outcome{ExitCode: 1, Output: "mkdir /tmp/go-build1: no space left on device"}, nil
}

var _ = Describe("a test that gives no answer", func() {
	DescribeTable("is recorded as unknown with its reason, never as a pass or a failure (R22)",
		func(sandbox reviewgrade.Sandbox, reason string) {
			task := sampleTask("go-sample")

			grades := gradeWith(sandbox, task, recordOf(task, allProblems(task), allProblems(task)))

			Expect(grades.RequestCompleted).To(Equal(reviewrecords.Unknown[bool](reason)))
			Expect(grades.NothingBroken).To(Equal(reviewrecords.Unknown[bool](reason)))
			Expect(grades.Problems[2].Present["end"]).To(Equal(reviewrecords.Unknown[bool](reason)))
			Expect(presence(grades, "end")).To(HaveKeyWithValue("p1", "true"), "a tool that needs no sandbox still answers")
		},
		Entry("when it takes too long", broken{context.DeadlineExceeded}, "timed_out"),
		Entry("when it exits with neither 0 nor 1", exiting(125), "unexpected_exit"),
		Entry("when the disk is full", fullDisk{}, "no_space"),
	)

	It("stops the grading when the sandbox itself is unusable (R22)", func() {
		task := sampleTask("go-sample")
		data, err := reviewrecords.Encode(recordOf(task, allProblems(task), allProblems(task)))
		Expect(err).NotTo(HaveOccurred())

		_, err = graderWith(broken{errors.New("no docker")}).Grade(GinkgoT().Context(), task, data, 1)

		Expect(err).To(MatchError(ContainSubstring("no docker")))
	})

	It("is unknown when the record has no end tree, or one that does not fit the task (R22)", func() {
		task := sampleTask("go-sample")
		stopped := recordOf(task, allProblems(task), allProblems(task))
		stopped.Exit.Reason, stopped.Processes[1].Exit.Reason = "killed", "killed"
		stopped.Trees = stopped.Trees[:1]
		misfit := recordOf(task, allProblems(task), allProblems(task))
		misfit.Trees[1].Diff = strings.ReplaceAll(misfit.Trees[1].Diff, "return \"\", nil", "return \"x\", nil")
		misfit.Trees[1].Diff += "diff --git a/none.go b/none.go\n--- a/none.go\n+++ b/none.go\n@@ -1 +1 @@\n-a\n+b\n"

		for reason, record := range map[string]reviewrecords.Record{"no_end_tree": stopped, "tree_does_not_apply": misfit} {
			grades := gradeOnHost(task, record)
			Expect(grades.RequestCompleted).To(Equal(reviewrecords.Unknown[bool](reason)))
			Expect(grades.NewProblems).To(Equal(reviewrecords.Unknown[int64](reason)))
			Expect(grades.Problems).To(HaveEach(HaveField("Present", HaveKeyWithValue("end", reviewrecords.Unknown[bool](reason)))))
			Expect(presence(grades, "review")).To(HaveKeyWithValue("p1", "true"))
		}
	})
})

var _ = Describe("the grades of a record", func() {
	It("name the record by its file name and its hash, and the tools used (R22)", func() {
		task := sampleTask("go-sample")
		record := recordOf(task, allProblems(task), allProblems(task))
		data, err := reviewrecords.Encode(record)
		Expect(err).NotTo(HaveOccurred())

		grades, err := graderWith(exiting(0)).Grade(GinkgoT().Context(), task, data, 3)

		Expect(err).NotTo(HaveOccurred())
		Expect(grades.Record).To(Equal("block-1.blind.study_prompt.1.1"))
		Expect(grades.RecordSHA256).To(Equal(reviewrecords.SHA256(data)))
		Expect(grades.Grading).To(Equal(3))
		Expect(grades.Detectors).To(Equal(map[string]string{"review-grade": "1", "gocognit": "v1.3.0"}))
	})

	It("are refused for a record of another task (R22)", func() {
		record := recordOf(sampleTask("go-sample"), allProblems(sampleTask("go-sample")), allProblems(sampleTask("go-sample")))
		data, err := reviewrecords.Encode(record)
		Expect(err).NotTo(HaveOccurred())

		_, err = graderWith(exiting(0)).Grade(GinkgoT().Context(), sampleTask("ts-sample"), data, 1)

		Expect(err).To(MatchError(And(ContainSubstring("go-sample"), ContainSubstring("ts-sample"))))
	})
})
