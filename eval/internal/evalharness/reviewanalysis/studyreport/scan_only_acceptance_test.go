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

	It("(R52) draws a chart that can stand alone", func() {
		var stdout, stderr bytes.Buffer
		Expect(studyreport.RunChart([]string{"--scan", scan}, &stdout, &stderr)).To(Equal(0), stderr.String())
		for _, want := range []string{"Preliminary", "Coach’s maker", "not compared with", "Go: 2 tasks", "TypeScript: 1 task", "4 planted problems", "2 of 3", "0 of 1", "2 findings on correct code", "1 more where another tool also reports something", "Coach v0.18.0"} {
			Expect(tags.ReplaceAllString(stdout.String(), "|")).To(ContainSubstring(want))
		}
		Expect(bytes.Count(stdout.Bytes(), []byte(`class="found"`))).To(Equal(3), "two problems and the key")
		Expect(bytes.Count(stdout.Bytes(), []byte(`class="missed"`))).To(Equal(4), "three problems and the key")
	})
})
