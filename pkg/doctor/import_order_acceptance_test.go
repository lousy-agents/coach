package doctor_test

import (
	"context"
	"fmt"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// chainFrom holds a1.md, which imports a2.md, and so on to a6.md, beside the files in roots.
func chainFrom(roots map[string]string) fstest.MapFS {
	tree := fstest.MapFS{"a6.md": file("end\n")}
	for i := 1; i < 6; i++ {
		tree[fmt.Sprintf("a%d.md", i)] = file(fmt.Sprintf("@a%d.md\n", i+1))
	}
	for name, content := range roots {
		tree[name] = file(content)
	}
	return tree
}

var _ = Describe("The order Claude Code reads imports in: depth first, each file once, where it first meets it (consensus panel round 23, Q4; Claude Code 2.1.358)", func() {
	deep := func(report doctor.Report) []string { return subjectsOf(report, tooDeepImport) }

	It("reports the import at which a file first met at the fourth level stops, though a shorter route follows", func() {
		report := runOnce(doctor.Input{FS: chainFrom(map[string]string{"CLAUDE.md": "@a1.md\n@a4.md\n"})})

		Expect(deep(report)).To(Equal([]string{"a5.md"}))
		Expect(findingsOf(report, tooDeepImport)[0].Path).To(Equal("a4.md"))
		Expect(importedFiles(report)).To(Equal([]string{"a1.md", "a2.md", "a3.md", "a4.md"}))
		Expect(edgeStatuses(report)).To(Equal([][2]string{
			{"a1.md", "ok"}, {"a4.md", "ok"}, {"a2.md", "ok"}, {"a3.md", "ok"}, {"a4.md", "ok"}, {"a5.md", "too-deep"},
		}))
		Expect(report.Complete).To(BeTrue())
	})

	It("reports nothing when the shorter route comes first", func() {
		report := runOnce(doctor.Input{FS: chainFrom(map[string]string{"CLAUDE.md": "@a4.md\n@a1.md\n"})})

		expectNoFindings(report)
		Expect(importedFiles(report)).To(HaveLen(6))
	})

	It("still loads a file it stopped at, when an import within four hops names it later", func() {
		report := runOnce(doctor.Input{FS: chainFrom(map[string]string{"CLAUDE.md": "@a1.md\n@a5.md\n"})})

		expectNoFindings(report)
		Expect(importedFiles(report)).To(HaveLen(6))
	})

	It("says nothing of what a file holds that no order reaches", func() {
		tree := chainFrom(map[string]string{"CLAUDE.md": "@a1.md\n@a4.md\n", "a5.md": "@gone.md and @big.md\n", "big.md": "0123456789012345678901234567890123456789"})

		report := runOnce(doctor.Input{FS: tree, Limits: doctor.Limits{MaxFileBytes: 32}})

		Expect(report.Findings).To(HaveLen(1))
		Expect(deep(report)).To(Equal([]string{"a5.md"}))
		Expect(report.Complete).To(BeTrue())
	})

	It("records nothing for one in a list item's code span, past the fourth level by that way", func() {
		tree := chainFrom(map[string]string{"CLAUDE.md": "@a1.md\n@a4.md\n", "a4.md": "- run ` @a5.md `\n"})

		report := runOnce(doctor.Input{FS: tree})

		expectNoFindings(report)
		Expect(importedFiles(report)).To(Equal([]string{"a1.md", "a2.md", "a3.md", "a4.md"}))
		Expect(report.Facts.Edges).To(HaveLen(5))
	})

	It("reads no file past the fourth level, and needs none to be readable", func() {
		fsys := newImportRecordingFS(failingLookupFS{
			MapFS: chainFrom(map[string]string{"CLAUDE.md": "@a1.md\n", "a4.md": "@a5.md\n@vendor/a.md\n", ".gitignore": "vendor/\n", "vendor/a.md": ""}),
			lstat: map[string]bool{"vendor/a.md": true},
		})

		report := runOnce(doctor.Input{FS: fsys})

		Expect([]int{fsys.calls("open:a4.md"), fsys.calls("open:a5.md")}).To(Equal([]int{1, 0}))
		Expect(deep(report)).To(Equal([]string{"a5.md", "vendor/a.md"}))
		Expect(report.Complete).To(BeTrue())
	})

	It("counts the hops of an import by the way Claude Code takes to it", func() {
		report := runOnce(doctor.Input{FS: chainFrom(map[string]string{"CLAUDE.md": "@a1.md\n@a3.md\n", "a3.md": "@gone.md\n"})})

		Expect(report.Findings).To(HaveLen(1))
		last := report.Facts.Edges[len(report.Facts.Edges)-1]
		Expect([]any{last.From, last.Hop}).To(Equal([]any{"a3.md", 4}))
	})

	DescribeTable("goes through the memory files a session starts with in one order, reading each file once in all, so a short way comes too late after a long one (#1462)",
		func(roots map[string]string, stopped ...string) {
			report := runOnce(doctor.Input{FS: chainFrom(roots)})

			if len(stopped) == 0 {
				expectNoFindings(report)
			} else {
				Expect(deep(report)).To(Equal(stopped))
			}
			Expect(report.Complete).To(BeTrue())
		},
		Entry("the short way in a rules file, after the long one in CLAUDE.md", map[string]string{"CLAUDE.md": "@a1.md\n", ".claude/rules/r.md": "@../../a4.md\n"}, "a5.md"),
		Entry("the short way in CLAUDE.local.md, after the long one in CLAUDE.md", map[string]string{"CLAUDE.md": "@a1.md\n", "CLAUDE.local.md": "@a4.md\n"}, "a5.md"),
		Entry("the short way in CLAUDE.local.md, after the long one in a rules file", map[string]string{".claude/rules/r.md": "@../../a1.md\n", "CLAUDE.local.md": "@a4.md\n"}, "a5.md"),
		Entry("the short way in CLAUDE.md", map[string]string{"CLAUDE.md": "@a4.md\n", ".claude/rules/r.md": "@../../a1.md\n"}),
		Entry("the short way in CLAUDE.md, before CLAUDE.local.md", map[string]string{"CLAUDE.md": "@a4.md\n", "CLAUDE.local.md": "@a1.md\n"}),
		Entry("the short way in .claude/AGENTS.md, after AGENTS.md", map[string]string{"AGENTS.md": "@a1.md\n", ".claude/AGENTS.md": "@../a4.md\n"}, "a5.md"),
		Entry("a package's short way, below another package's long one, with a folder between them by name", map[string]string{"a/CLAUDE.md": "@../a1.md\n", "a-b/CLAUDE.md": "Text.\n", "a/b/CLAUDE.md": "@../../a4.md\n"}, "a5.md"),
		Entry("a package's short way, after another package with a long one and a folder of its own", map[string]string{"a/CLAUDE.md": "@../a1.md\n", "a/b/CLAUDE.md": "Text.\n", "c/CLAUDE.md": "@../a4.md\n"}),
		Entry("the short way in a rules file, after the long one in .claude/CLAUDE.md", map[string]string{".claude/CLAUDE.md": "@../a1.md\n", ".claude/rules/r.md": "@../../a4.md\n"}, "a5.md"),
		Entry("a rule that holds both ways, beside one that shares only a file with no imports", map[string]string{
			".claude/rules/a.md": "@../../a1.md\n@../../a4.md\n@../../leaf.md\n", ".claude/rules/b.md": "@../../leaf.md\n", "leaf.md": "Text.\n"}, "a5.md"),
		Entry("the short way in one of two rules that share a file, after the long one in CLAUDE.md", map[string]string{
			"CLAUDE.md": "@a1.md\n", ".claude/rules/a.md": "@../../a4.md\n@../../hub.md\n", ".claude/rules/b.md": "@../../hub.md\n", "hub.md": "@leaf.md\n", "leaf.md": "Text.\n"}, "a5.md"),
		Entry("both ways in a package beside one whose rules share the start of the long one", map[string]string{
			"p/.claude/rules/a.md": "@../../../a1.md\n", "p/.claude/rules/b.md": "@../../../a1.md\n", "q/CLAUDE.md": "@../a1.md\n@../a4.md\n"}, "a5.md"),
		Entry("a rule met deep on the way, whose own imports then stop there", map[string]string{"CLAUDE.md": "@b1.md\n", "b1.md": "@b2.md\n", "b2.md": "@b3.md\n", "b3.md": "@.claude/rules/r.md\n", ".claude/rules/r.md": "@../../a6.md\n"}, "../../a6.md"),
	)

	DescribeTable("starts again where Claude Code does, so a file loaded there is not too deep",
		func(roots map[string]string) { expectNoFindings(runOnce(doctor.Input{FS: chainFrom(roots)})) },
		Entry("AGENTS.md, which it reads after rules, as if it had read none of them", map[string]string{".claude/rules/r.md": "@../../a1.md\n", "AGENTS.md": "@a4.md\n"}),
		Entry("a package's CLAUDE.md, which it reads with the package", map[string]string{"CLAUDE.md": "@a1.md\n", "pkg/CLAUDE.md": "@../a4.md\n"}),
		Entry(".claude/CLAUDE.md, which it reads again with the files in .claude", map[string]string{"CLAUDE.md": "@a1.md\n", ".claude/CLAUDE.md": "@../a4.md\n"}),
		Entry("each package, in whichever it reads first", map[string]string{"p/CLAUDE.md": "@../a1.md\n", "q/CLAUDE.md": "@../a4.md\n"}),
	)

	It("goes through a package's folders in one order, from the one below the root down", func() {
		tree := chainFrom(map[string]string{"pkg/CLAUDE.md": "@../a1.md\n", "pkg/.claude/CLAUDE.md": "@../../a4.md\n"})
		Expect(deep(runOnce(doctor.Input{FS: tree}))).To(Equal([]string{"a5.md"}))

		tree = chainFrom(map[string]string{"pkg/CLAUDE.local.md": "@../a4.md\n", "pkg/.claude/rules/r.md": "@../../../a1.md\n"})
		expectNoFindings(runOnce(doctor.Input{FS: tree}))
	})

	DescribeTable("never says that an import is too deep because of the order of two rules, which Claude Code reads in the order the file system lists them",
		func(roots map[string]string) {
			expectNoFindings(runOnce(doctor.Input{FS: chainFrom(roots)}))
		},
		Entry("the long way in the first by name", map[string]string{".claude/rules/a.md": "@../../a1.md\n", ".claude/rules/b.md": "@../../a4.md\n"}),
		Entry("the long way in the last by name", map[string]string{".claude/rules/b.md": "@../../a1.md\n", ".claude/rules/a.md": "@../../a4.md\n"}),
		Entry("in folders of rules", map[string]string{".claude/rules/x/a.md": "@../../../a1.md\n", ".claude/rules/y/b.md": "@../../../a4.md\n"}),
		Entry("and CLAUDE.local.md after them, whose long way they may have read a part of", map[string]string{
			".claude/rules/a.md": "@../../s1.md\n", ".claude/rules/b.md": "@../../s2.md\n", "s1.md": "@a1.md\n", "s2.md": "@a1.md\n", "CLAUDE.local.md": "@a1.md\n@a4.md\n"}),
		Entry("and CLAUDE.local.md after them", map[string]string{".claude/rules/a.md": "@../../a1.md\n", ".claude/rules/b.md": "@../../a2.md\n", "CLAUDE.local.md": "@a4.md\n"}),
	)

	It("costs work in proportion to the tree, however many rules share what they import", func() {
		rules := func(n int) int {
			tree := fstest.MapFS{"hub.md": file("@leaf.md\n@leaf2.md\n"), "leaf.md": file("@leaf2.md\n"), "leaf2.md": file("")}
			for i := range n {
				tree[fmt.Sprintf(".claude/rules/r%d.md", i)] = file("@../../hub.md\n")
			}
			return workOf(doctor.Input{FS: tree})
		}

		Expect(rules(1_600)).To(BeNumerically("<", 5*rules(400)))
	})

	It("costs work in proportion to the tree, however deep the packages with imports lie in each other", func() {
		nested := func(n int) int {
			tree, dir := fstest.MapFS{"x.md": file("")}, ""
			for i := range n {
				dir += fmt.Sprintf("d%d/", i)
				tree[dir+"CLAUDE.md"] = file("@/../x.md\n@y.md\n")
				tree[dir+"y.md"] = file("")
			}
			return workOf(doctor.Input{FS: tree, Limits: doctor.Limits{MaxDepth: 1_000}})
		}

		Expect(nested(120)).To(BeNumerically("<", 10*nested(30)))
	})

	It("reports a file that no memory file's imports load, once", func() {
		tree := chainFrom(map[string]string{"CLAUDE.md": "@a1.md\n@a4.md\n", ".claude/rules/r.md": "@../../a1.md\n@../../a4.md\n"})

		Expect(deep(runOnce(doctor.Input{FS: tree}))).To(Equal([]string{"a5.md"}))
	})

	It("keeps the imports it found when the run ends before their order is known", func() {
		tree := fstest.MapFS{}
		links := ""
		for i := range 190 {
			tree[fmt.Sprintf("a%d.md", i)] = file("")
			links += fmt.Sprintf("@a%d.md\n", i)
		}
		tree["hub.md"] = file(links)
		for i := range 60 {
			tree[fmt.Sprintf(".claude/rules/r%d.md", i)] = file("@../../hub.md\n")
		}

		found := 0
		for looks := 0; ; looks++ {
			report, err := doctor.Run(newCountdownContext(looks), doctor.Input{FS: tree})
			Expect(len(report.Facts.Edges)).To(BeNumerically(">=", found))
			if err == nil {
				break
			}
			found = len(report.Facts.Edges)
		}

		Expect(found).To(Equal(60 + 190))
	})

	It("goes by the shortest way when max_edges leaves an import out, since that one may be what loads the file", func() {
		tree := fstest.MapFS{
			"CLAUDE.md": file("@a.md\n@d.md\n"), "a.md": file("@b.md\n"), "b.md": file("@c.md\n"), "c.md": file("@d.md\n@e.md\n"),
			"d.md": file("@e.md\n"), "e.md": file("@d.md\n"),
		}
		expectNoFindings(runOnce(doctor.Input{FS: tree}))

		report := runOnce(doctor.Input{FS: tree, Limits: doctor.Limits{MaxEdges: 7}})

		Expect(report.Findings).To(BeEmpty())
		Expect(report.Facts.Edges).To(HaveLen(7))
		Expect(report.Complete).To(BeFalse())
	})
})

// workOf returns how many steps a run of in counts.
func workOf(in doctor.Input) int {
	GinkgoHelper()
	_, work, err := doctor.RunCountingWork(context.Background(), in)
	Expect(err).NotTo(HaveOccurred())
	return work
}
