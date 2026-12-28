package noshow_test

import (
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/noshow"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("An @path that loads nothing because of the text it touches, in a repository with links to nothing or back up", func() {
	named := "Read @docs/x.md's rules.\n"

	verdicts := func(report noshow.Report) map[string]verdict {
		found := map[string]verdict{}
		for _, finding := range report.Findings {
			found[finding.Path] = verdictOf(finding)
		}
		return found
	}
	blocksImport := verdict{malformedImport, noshow.SeverityHigh, true, noshow.ConfidenceHigh, noshow.BasisDeterministic}

	DescribeTable("gives a finding for each of the two, as it does for either alone", func(at string) {
		tree := fstest.MapFS{"CLAUDE.md": file(named), "docs/x.md": file("Text.\n"), at: link("gone")}

		report := runOnce(noshow.Input{FS: tree})

		Expect(verdicts(report)).To(Equal(map[string]verdict{"CLAUDE.md": blocksImport, at: blocksLink}))
		Expect(report.Complete).To(BeTrue())
	},
		Entry("a skill", ".claude/skills/pdf"),
		Entry("a skill's file", ".claude/skills/pdf/SKILL.md"),
		Entry("the settings", ".claude/settings.json"),
		Entry("the person's own settings", ".claude/settings.local.json"),
		Entry("the root's agents.md", "agents.md"),
	)

	DescribeTable("only warns when Claude Code loads the file as a rule behind a link back up (Claude Code 2.1.358)", func(tree fstest.MapFS) {
		tree["CLAUDE.md"], tree["docs/x.md"] = file(named), file("Text.\n")

		report := runOnce(noshow.Input{FS: tree})

		Expect(verdicts(report)).To(Equal(map[string]verdict{"CLAUDE.md": warnsLoaded}))
		Expect(report.Findings[0].Problem).To(Equal(loadedByItselfProblem))
	},
		Entry("among the rules", fstest.MapFS{".claude/rules/up": link("../..")}),
		Entry("called .claude, among the rules", fstest.MapFS{".claude/rules/.claude": link("../..")}),
		Entry("that is the folder of rules", fstest.MapFS{".claude/rules": link("..")}),
	)

	It("gives its finding in a file that Claude Code loads only behind a link back up", func() {
		tree := fstest.MapFS{".claude/rules/.claude": link("../.."), "docs/a.md": file("Read @x.md's rules.\n"), "docs/y.md": file("Text.\n"), "docs/x.md": file("Text.\n")}

		report := runOnce(noshow.Input{FS: tree})

		Expect(report.Findings).To(HaveLen(1))
		Expect(verdictOf(report.Findings[0])).To(Equal(warnsLoaded))
	})

	DescribeTable("leaves it open in a scoped run, which finds the link that a full run does", func(path, at string) {
		tree := fstest.MapFS{"CLAUDE.md": file(named), "docs/x.md": file("Text.\n"), at: link("gone")}
		full := runOnce(noshow.Input{FS: tree})

		report := scopedTo(tree, "CLAUDE.md", path)

		Expect(findingsAt(report, []string{at})).To(Equal(findingsAt(full, []string{at})))
		Expect(report.Findings).To(HaveLen(1))
		Expect(report.Complete).To(BeTrue())
		Expect(report.Scope.FullScanAdvised).To(BeTrue())
	},
		Entry("a skill's folder, by its file", ".claude/skills/pdf/SKILL.md", ".claude/skills/pdf"),
		Entry("the settings", ".claude/settings.json", ".claude/settings.json"),
		Entry("the root's agents.md", "agents.md", "agents.md"),
	)
})
