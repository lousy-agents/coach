package noshow_test

import (
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/noshow"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const (
	fromRootProblem = "Claude Code reads this @import's path from this file's folder, where it names nothing, so it loads nothing; the file exists from the repository's root."
	fromRootAdvice  = "Write the path from this file's folder, with one `../` for each folder between this file and the root."
	linkedAdvice    = " This instruction file is reached through a symbolic link, so a relative path in it is read from the folder of the file the link leads to."
)

var _ = Describe("An import written from the repository's root, in a file in a folder below it (consensus panel round 25, Q3; #1470)", func() {
	services := fstest.MapFS{
		"services/api.md": file(""), "services/openapi.yaml": file(""), "services/main.go": file(""), "Makefile": file(""), "services/logo.png": file(""),
	}
	below := func(at, content string) noshow.Report {
		tree := fstest.MapFS{at: file(content)}
		for name, there := range services {
			tree[name] = there
		}
		return runOnce(noshow.Input{FS: tree})
	}

	DescribeTable("blocks, whatever the extension, and says which folder the path is read from", func(at, name string) {
		report := below(at, "See @"+name+" now\n")

		Expect(report.Findings).To(HaveLen(1))
		finding := report.Findings[0]
		Expect(verdictOf(finding)).To(Equal(blocks))
		Expect(finding.Subject.Text).To(Equal(name))
		Expect([]string{finding.Problem, finding.Remediation}).To(Equal([]string{fromRootProblem, fromRootAdvice + notAnImport}))
		Expect(report.Complete).To(BeTrue())
	},
		Entry("a document", ".claude/rules/a.md", "services/api.md"),
		Entry("a configuration file", ".claude/rules/a.md", "services/openapi.yaml"),
		Entry("code", ".claude/rules/a.md", "services/main.go"),
		Entry("a name with no extension", "pkg/CLAUDE.md", "Makefile"),
		Entry("in .claude/CLAUDE.md", ".claude/CLAUDE.md", "services/api.md"),
		Entry("in a nested CLAUDE.md, two folders down", "pkg/a/CLAUDE.md", "services/api.md"),
	)

	It("records one edge, with no file it leads to", func() {
		report := below(".claude/rules/a.md", "@services/api.md\n")

		Expect(edgeStatuses(report)).To(Equal([][2]string{{"services/api.md", "missing-target"}}))
		Expect(report.Facts.Edges[0].To).To(BeEmpty())
	})

	DescribeTable("names a mark after the path too", func(content, subject string) {
		report := below(".claude/rules/a.md", content)

		Expect(report.Findings).To(HaveLen(1))
		Expect(verdictOf(report.Findings[0])).To(Equal(blocks))
		Expect(report.Findings[0].Subject.Text).To(Equal(subject))
		Expect(report.Findings[0].Remediation).To(Equal(fromRootAdvice + missingMarkAdvice + notAnImport))
	},
		Entry("a comma", "See @services/openapi.yaml, now\n", "services/openapi.yaml,"),
		Entry("a full stop of Chinese", "详见 @services/api.md。\n", "services/api.md。"),
	)

	It("says it of an @ right after another character, which still does not block", func() {
		report := below(".claude/rules/a.md", "详见「@services/api.md」\n")

		Expect(report.Findings).To(HaveLen(1))
		Expect(verdictOf(report.Findings[0])).To(Equal(warnsGlued))
		Expect(report.Findings[0].Remediation).To(Equal(gluedAdvice + " To load it, write the path from this file's folder too, with one `../` for each folder between this file and the root."))
	})

	It("says where the path is read from in a file that a link leads to", func() {
		tree := fstest.MapFS{"CLAUDE.md": link("agents/shared.md"), "agents/shared.md": file("@docs/a.md\n"), "docs/a.md": file("")}

		report := runOnce(noshow.Input{FS: tree})

		Expect(report.Findings).To(HaveLen(1))
		Expect(report.Findings[0].Problem).To(Equal(fromRootProblem))
		Expect(report.Findings[0].Remediation).To(Equal(fromRootAdvice + linkedAdvice + notAnImport))
	})

	It("says both of one past the fourth level", func() {
		report := runOnce(noshow.Input{FS: fstest.MapFS{
			"CLAUDE.md": file("@d/1.md"), "d/1.md": file("@2.md"), "d/2.md": file("@3.md"), "d/3.md": file("@4.md"), "d/4.md": file("@docs/a.md"), "docs/a.md": file(""),
		}})

		Expect(report.Findings).To(HaveLen(1))
		Expect(report.Findings[0].RuleID).To(Equal(tooDeepImport))
		Expect(report.Findings[0].Problem).To(Equal(tooDeepProblem + " " + fromRootProblem))
	})

	DescribeTable("says what it said before", func(at, name string, want ...verdict) {
		report := below(at, "See @"+name+" now\n")

		got := []verdict{}
		for _, finding := range report.Findings {
			Expect(finding.Problem).NotTo(Equal(fromRootProblem))
			got = append(got, verdictOf(finding))
		}
		Expect(got).To(Equal(append([]verdict{}, want...)))
	},
		Entry("with ./, which says which folder it means", ".claude/rules/a.md", "./services/api.md", blocks),
		Entry("with ../", ".claude/rules/a.md", "../services/api.md", blocks),
		Entry("with a / at the start", ".claude/rules/a.md", "/services"),
		Entry("where the root has no such file", ".claude/rules/a.md", "services/gone.yaml", mayBeAnother),
		Entry("of a folder at the root", ".claude/rules/a.md", "services"),
		Entry("of a file Claude Code loads nothing for", ".claude/rules/a.md", "services/logo.png"),
	)

	It("follows a file that is there from the folder, though the root has one of that name", func() {
		tree := fstest.MapFS{"pkg/CLAUDE.md": file("@docs/a.md\n"), "pkg/docs/a.md": file(""), "docs/a.md": file("")}

		report := runOnce(noshow.Input{FS: tree})

		expectNoFindings(report)
		Expect(importedFiles(report)).To(Equal([]string{"pkg/docs/a.md"}))
	})

	It("does not say it of a file that claudeMdExcludes keeps Claude Code from loading", func() {
		tree := fstest.MapFS{
			".claude/settings.json": file(`{"claudeMdExcludes": ["**/docs/a.md"]}`), ".claude/rules/a.md": file("@docs/a.md\n"), "docs/a.md": file(""),
		}

		findings := findingsOf(runOnce(noshow.Input{FS: tree}), malformedImport)

		Expect(findings).To(HaveLen(1))
		Expect(findings[0].Problem).To(Equal(missingProblem))
	})
})
