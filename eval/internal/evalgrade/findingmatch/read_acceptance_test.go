package findingmatch_test

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/eval/internal/evalgrade/findingmatch"
)

var _ = Describe("reading findings", func() {
	DescribeTable("reads a line of a reviewer's list, with the path relative to the repository (R19)",
		func(file string) {
			found, err := findingmatch.ParseReviewLine(`{"file":"` + file + `","line":12,"category":"state","sentence":"It changes m."}`)

			Expect(err).NotTo(HaveOccurred())
			Expect(found).To(Equal(findingmatch.Finding{File: "api/a.go", Line: 12, Category: "state", Sentence: "It changes m."}))
		},
		Entry("as asked for", "api/a.go"),
		Entry("with a leading ./", "./api/a.go"),
		Entry("inside the agent's workspace", "/work/repo/api/a.go"),
	)

	It("reads a line that names no line of code (R19)", func() {
		Expect(findingmatch.ParseReviewLine(`{"file":"a.go","line":null,"category":"state","sentence":"x"}`)).To(HaveField("Line", 0))
	})

	It("reads a line number that is written as text (R19)", func() {
		Expect(findingmatch.ParseReviewLine(`{"file":"a.go","line":"12","category":"state","sentence":"x"}`)).To(HaveField("Line", 12))
	})

	DescribeTable("refuses a line that is not a finding (R19)",
		func(line string) {
			_, err := findingmatch.ParseReviewLine(line)

			Expect(err).To(HaveOccurred())
		},
		Entry("prose", "No problems found."),
		Entry("no file", `{"line":3,"category":"state","sentence":"x"}`),
		Entry("a line that is no number", `{"file":"a.go","line":"top","category":"state","sentence":"x"}`),
		Entry("a negative line", `{"file":"a.go","line":-1,"category":"state","sentence":"x"}`),
	)

	It("reads the findings in the hook's message and gives each the category of its rule (R19)", func() {
		message := `coach found 3 new finding(s) in the uncommitted changes. They are advisory: address each one, or explain why not, then stop.
- state.hidden_input_mutation (medium) api/a.go:10, F:m: writes through parameter m. Callers that read m after this call depend on it.
- architecture.layer_violation (advisory) api/a.go:4, api->store: api imports store (layer api -> store is forbidden). Move the dependency.
- complexity.branch_density (medium) api/b.go: branch_sum=14. Split this file.
(2 more not listed: run coach codesignal --worktree to read them all.)`

		Expect(findingmatch.ParseHookMessage(rules, message)).To(Equal([]findingmatch.Finding{
			{File: "api/a.go", Line: 10, Category: "state", Sentence: "F:m: writes through parameter m. Callers that read m after this call depend on it."},
			{File: "api/a.go", Line: 4, Category: "architecture", Sentence: "api->store: api imports store (layer api -> store is forbidden). Move the dependency."},
			{File: "api/b.go", Line: 0, Category: "other", Sentence: "branch_sum=14. Split this file."},
		}))
	})

	It("finds nothing in a hook message without findings (R19)", func() {
		Expect(findingmatch.ParseHookMessage(rules, "coach self-review is not clean: the review did not run (exit 2). Tell the user.")).To(BeEmpty())
	})

	It("reads the findings of a codesignal report, counting its rows from one (R19)", func() {
		report := `{"signals":[
			{"rule_id":"state.hidden_input_mutation","path":"api/a.go","subject":"F:m","evidence":"writes through parameter m","location":{"start_byte":9,"end_byte":15,"start_row":9}},
			{"rule_id":"complexity.branch_density","path":"api/b.go","evidence":"branch_sum=14","location":{"start_byte":0,"end_byte":0,"start_row":0}}]}`

		Expect(findingmatch.ParseCoachSignals(rules, []byte(report))).To(Equal([]findingmatch.Finding{
			{File: "api/a.go", Line: 10, Category: "state", Sentence: "F:m: writes through parameter m"},
			{File: "api/b.go", Line: 0, Category: "other", Sentence: "branch_sum=14"},
		}))
	})

	DescribeTable("refuses a report that it cannot read, instead of counting no findings (R19)",
		func(report string) {
			_, err := findingmatch.ParseCoachSignals(rules, []byte(report))

			Expect(err).To(HaveOccurred())
		},
		Entry("not JSON", "coach: not a git repository"),
		Entry("JSON without signals", `{"schema_version":"2"}`),
	)
})
