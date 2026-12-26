package doctor_test

import (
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

	DescribeTable("across memory files, whose order doctor does not follow yet, a file that one of them loads within four hops is not too deep (#1462)",
		func(roots map[string]string) {
			report := runOnce(doctor.Input{FS: chainFrom(roots)})

			expectNoFindings(report)
			Expect(report.Complete).To(BeTrue())
		},
		Entry("the short way in a rules file", map[string]string{"CLAUDE.md": "@a1.md\n", ".claude/rules/r.md": "@../../a4.md\n"}),
		Entry("the short way in CLAUDE.md", map[string]string{"CLAUDE.md": "@a4.md\n", ".claude/rules/r.md": "@../../a1.md\n"}),
	)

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

	It("starts again for each memory file, so what one reads first hides nothing in another", func() {
		tree := chainFrom(map[string]string{"CLAUDE.md": "@a1.md\n@a4.md\n", ".claude/rules/r.md": "@../../a4.md\n"})

		report := runOnce(doctor.Input{FS: tree})

		expectNoFindings(report)
		Expect(importedFiles(report)).To(HaveLen(6))
	})
})
