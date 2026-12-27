package doctor_test

import (
	"fmt"
	"strings"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("More of an @ after another character than a run holds (third look at PR 1492, M11)", func() {
	It("still finds what blocks after more of them than it holds, and says once that it left some out", func() {
		tree := rulesNamingFiles(2, 40)
		tree[".claude/rules/z.md"] = file("@./gone.md\n")

		report := runOnce(doctor.Input{FS: tree, Limits: doctor.Limits{MaxEdges: 1}})

		Expect(subjectsOf(report, malformedImport)).To(ContainElement("./gone.md"))
		Expect(report.IncompleteCauses).To(Equal([]doctor.IncompleteCause{{Code: doctor.NoticeLimitReached, Count: 1}}))
	})

	It("still finds what blocks after them in the same file (L33)", func() {
		tree, content := fstest.MapFS{}, strings.Builder{}
		for i := range 20 {
			tree[fmt.Sprintf("d/b%d.md", i)] = file("")
			fmt.Fprintf(&content, "\"@d/b%d.md\"\n\n", i)
		}
		tree["CLAUDE.md"] = file(content.String() + "@./gone.md\n")

		report := runOnce(doctor.Input{FS: tree, Limits: doctor.Limits{MaxEdges: 1}})

		Expect(report.Findings).To(ContainElement(And(HaveField("Subject.Text", "./gone.md"), HaveField("Blocking", true))))
		Expect(report.Complete).To(BeFalse())
	})

	It("holds no more paths with a line number, and still finds what blocks after them (#1468)", func() {
		tree := rulesNamingFilesAs(3, 40, "@../../d/b%02d.md:12\n")
		tree[".claude/rules/z.md"] = file("@./gone.md\n")

		report := runOnce(doctor.Input{FS: tree, Limits: doctor.Limits{MaxEdges: 50}})

		Expect(report.Findings).To(HaveLen(51))
		Expect(subjectsOf(report, malformedImport)).To(ContainElement("./gone.md"))
		Expect(report.IncompleteCauses).To(Equal([]doctor.IncompleteCause{{Code: doctor.NoticeLimitReached, Count: 1}}))
	})

	It("says so also where Claude Code loads each of those it holds", func() {
		tree := rulesNamingFiles(1, 17)
		for i := range 16 {
			tree[fmt.Sprintf(".claude/rules/b%02d.md", i)] = link(fmt.Sprintf("../../d/b%02d.md", i))
		}

		report := runOnce(doctor.Input{FS: tree, Limits: doctor.Limits{MaxEdges: 1}})

		expectNoFindings(report)
		Expect(report.IncompleteCauses).To(Equal([]doctor.IncompleteCause{{Code: doctor.NoticeLimitReached, Count: 1}}))
	})
})

// rulesNamingFiles returns rules that each name the same files, which nothing loads, in quotes.
func rulesNamingFiles(rules, files int) fstest.MapFS {
	return rulesNamingFilesAs(rules, files, "\"@../../d/b%02d.md\"\n")
}

// rulesNamingFilesAs is rulesNamingFiles with each file named by line, which holds its number.
func rulesNamingFilesAs(rules, files int, line string) fstest.MapFS {
	tree, content := fstest.MapFS{"CLAUDE.md": file("Text.\n")}, strings.Builder{}
	for i := range files {
		tree[fmt.Sprintf("d/b%02d.md", i)] = file("")
		fmt.Fprintf(&content, line, i)
	}
	for i := range rules {
		tree[fmt.Sprintf(".claude/rules/r%02d.md", i)] = file(content.String())
	}
	return tree
}
