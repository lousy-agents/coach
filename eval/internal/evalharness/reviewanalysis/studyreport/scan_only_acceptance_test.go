package studyreport_test

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewanalysis/studyreport"
)

const scanOnly = `{"protocol_status":"draft","coach":{"version":"v0.18.0","commit":"c"},"languages":{
	"go":{"tasks":[
		{"task":"go-01","origin":"synthetic","cold_ms":2000,"warm_ms":1000,"clean":{"flags":[
			{"rule":"complexity.branch_density","path":"a.go","line":1,"message":"m","lifecycle":"introduced"},{"rule":"complexity.branch_density","path":"b.go","line":1,"message":"m","lifecycle":"existing"}],"excused":[{"rule":"r","path":"c.go","line":1,"message":"m","lifecycle":"existing"}]},"problems":[
			{"id":"p1","class":"parameter_mutation","inside":true,"reported":true,"rules":["state.hidden_input_mutation"]},
			{"id":"p2","class":"check_then_act","inside":true,"reported":false,"rules":[]},
			{"id":"p3","class":"dropped_error","inside":false,"reported":false,"rules":[]}]},
		{"task":"go-09","origin":"real_commit","cold_ms":4000,"warm_ms":3000,"clean":{"flags":[]},"problems":[{"id":"p1","class":"parameter_mutation","inside":true,"reported":true,"rules":[]}]}]},
	"typescript":{"tasks":[{"task":"ts-01","origin":"synthetic","cold_ms":2000,"warm_ms":1000,"clean":{"flags":[]},"problems":[{"id":"p1","class":"check_then_act","inside":true,"reported":false,"rules":[]}]}]}}}`

const scanWords = `{"headline":"H","answer":["a"],"scope":["s"],"scan":["c"],"method":["m"],"limits":["l"],"rerun":["r"],"commands":["x"],"misses":{"go-01 p2":"checked in a helper"}}`

var _ = Describe("a report of the scan alone", func() {
	var scan, words string
	write := func(name, content string) string {
		GinkgoHelper()
		path := filepath.Join(GinkgoT().TempDir(), name)
		Expect(os.WriteFile(path, []byte(content), 0o600)).To(Succeed())
		return path
	}
	BeforeEach(func() { scan, words = write("s.json", scanOnly), write("t.json", scanWords) })
	text := func() string {
		GinkgoHelper()
		var stdout, stderr bytes.Buffer
		Expect(studyreport.RunPage([]string{"--scan", scan, "--text", words}, &stdout, &stderr)).To(Equal(0), stderr.String())
		shown, err := exec.Command("node", "-e", render, write("page.html", stdout.String())).CombinedOutput()
		Expect(err).NotTo(HaveOccurred(), string(shown))
		return tags.ReplaceAllString(string(shown), "|")
	}

	It("(R32) gives every claim of the comparison the verdict untested", func() {
		shown := text()
		for _, claim := range []string{"Go, Coach hook", "TypeScript, Coach hook", "Go, Coach as a tool", "TypeScript, Coach as a tool"} {
			Expect(shown).To(MatchRegexp(claim + `\|+untested\|+untested\|+untested`))
		}
	})

	It("(R32) shows real changes apart from written tasks, where a language has both", func() {
		Expect(text()).To(MatchRegexp(`Function that changes its input\|+yes\|+2 of 2\|+1 of 1\|+1 of 1`))
	})

	It("(R32) lists every missed problem that a rule is for, with its reason or that it has none", func() {
		shown := text()
		Expect(shown).To(MatchRegexp(`go-01 p2\|+File checked, then used\|+checked in a helper`))
		Expect(shown).To(MatchRegexp(`ts-01 p1\|+File checked, then used\|+not worked out`))
	})

	It("(R54) says beside the counts what Coach found when each kind weighs as much as in real bug fixes", func() {
		// In Go, of the kinds here only a dropped error (4) and a file checked, then used (1) are on the list.
		scan = write("s.json", strings.Replace(scanOnly, `"class":"check_then_act","inside":true,"reported":false`, `"class":"check_then_act","inside":true,"reported":true`, 1))
		Expect(text()).To(ContainSubstring("20% of the Go problems"))
		Expect(text()).To(ContainSubstring("in TypeScript: none of the kinds here is on the list"))
	})

	Describe("what it takes to find the problems", func() {
		const needs = `{"go":{"labeled_by":"another agent","labeled_on":"2027-01-01","knew_coach_result":false,"tasks":{"go-01":{"p1":"one_function","p2":"time_or_design","p3":"another_place"},"go-09":{"p1":"one_function"}}},
			"typescript":{"labeled_by":"another agent","labeled_on":"2027-01-01","knew_coach_result":false,"after_the_scan":true,"tasks":{"ts-01":{"p1":"time_or_design"}}}}`
		page := func(labels string) (int, string, string) {
			var stdout, stderr bytes.Buffer
			code := studyreport.RunPage([]string{"--scan", scan, "--text", words, "--needs", write("needs.json", labels)}, &stdout, &stderr)
			return code, stdout.String(), stderr.String()
		}

		It("(R56) gives what Coach found of each group, and when the labels were made", func() {
			code, html, stderr := page(needs)
			Expect(code).To(Equal(0), stderr)
			shown, err := exec.Command("node", "-e", render, write("page.html", html)).CombinedOutput()
			Expect(err).NotTo(HaveOccurred(), string(shown))
			says := tags.ReplaceAllString(string(shown), "|")

			Expect(says).To(MatchRegexp(`Only the function\|+2 of 2\|`))
			Expect(says).To(MatchRegexp(`Another function, type, file or the request\|+0 of 1\|`))
			Expect(says).To(MatchRegexp(`Timing, resources or design\|+0 of 1\|`))
			Expect(says).To(ContainSubstring("The TypeScript labels were made after this scan"))
			Expect(says).NotTo(ContainSubstring("The Go labels were made after this scan"))
		})

		It("(R56) refuses labels that leave out a problem of the scan", func() {
			code, html, stderr := page(strings.Replace(needs, `,"p3":"another_place"`, "", 1))
			Expect(code).To(Equal(2))
			Expect(stderr).To(ContainSubstring("go-01 p3"))
			Expect(html).To(BeEmpty())
		})
	})

	It("(R32) says which findings on correct code the unfinished change added", func() {
		Expect(text()).To(MatchRegexp(`a\.go:1\|+in the unfinished change\|`))
		Expect(text()).To(MatchRegexp(`b\.go:1\|+in the code before it\|`))
	})

	It("(R32) says beside the count of findings on correct code how many were left out of it", func() {
		Expect(text()).To(ContainSubstring("1 more where another tool also reports something"))
	})

	It("(R52) refuses to draw a kind of problem that it has no row for", func() {
		var stdout, stderr bytes.Buffer
		scan = write("s.json", strings.Replace(scanOnly, "dropped_error", "new_kind", 1))
		Expect(studyreport.RunChart([]string{"--scan", scan}, &stdout, &stderr)).To(Equal(2))
		Expect(stderr.String()).To(ContainSubstring("new_kind"))
	})

	It("(R52) says when a finding of another kind made a problem count as found, on the page and the chart", func() {
		const says = "1 problem counts as found only because Coach reported something else at the same place."
		chart := func() string {
			var stdout, stderr bytes.Buffer
			Expect(studyreport.RunChart([]string{"--scan", scan}, &stdout, &stderr)).To(Equal(0), stderr.String())
			return stdout.String()
		}
		Expect([]string{text(), chart()}).To(HaveEach(Not(ContainSubstring("something else"))))

		scan = write("s.json", strings.Replace(scanOnly, `"class":"dropped_error","inside":false,"reported":false`, `"class":"dropped_error","inside":false,"reported":true,"same_kind":false`, 1))
		Expect([]string{text(), chart()}).To(HaveEach(ContainSubstring(says)))
	})

	It("(R52) draws a chart that can stand alone", func() {
		var stdout, stderr bytes.Buffer
		Expect(studyreport.RunChart([]string{"--scan", scan}, &stdout, &stderr)).To(Equal(0), stderr.String())
		for _, want := range []string{"Preliminary", "Coach’s maker", "not compared with", "far more than among real bug fixes", "Go: 2 tasks", "TypeScript: 1 task", "4 planted problems", "2 of 3", "0 of 1", "2 findings on correct code", "1 more where another tool also reports something", "Coach v0.18.0"} {
			Expect(tags.ReplaceAllString(stdout.String(), "|")).To(ContainSubstring(want))
		}
		Expect(bytes.Count(stdout.Bytes(), []byte(`class="found"`))).To(Equal(3), "two problems and the key")
		Expect(bytes.Count(stdout.Bytes(), []byte(`class="missed"`))).To(Equal(4), "three problems and the key")
	})
})
