package doctor_test

import (
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// outsideLoaded is the notice of a link out of the repository where an agent loads what is there, unasked.
func outsideLoaded(path string, how doctor.NoticeReason) doctor.Notice {
	return notice(doctor.NoticeSymlinkOutsideRoot, path, true, doctor.NoticeDetail{Reason: how, HarnessLoads: true})
}

// outsideUnloaded is the notice of one that no agent loads.
func outsideUnloaded(path string) doctor.Notice {
	return notice(doctor.NoticeSymlinkOutsideRoot, path, false, reason(doctor.ReasonAboveRoot))
}

// outsideRule is the notice of one that Claude Code loads as a rule once someone has approved it.
func outsideRule(path string) doctor.Notice {
	return notice(doctor.NoticeSymlinkOutsideRoot, path, true,
		doctor.NoticeDetail{Reason: doctor.ReasonAboveRoot, HarnessLoads: true, NeedsApproval: true})
}

var _ = Describe("A link out of the repository where an agent loads a file (consensus panel round 22, Q1.9)", func() {
	DescribeTable("makes the run incomplete, says that an agent loads it, and whether Claude Code asks for approval first",
		func(path string, needsApproval bool) {
			report := runOnce(doctor.Input{FS: fstest.MapFS{path: link("../../../../../shared")}})

			want := outsideLoaded(path, doctor.ReasonAboveRoot)
			want.Detail.NeedsApproval = needsApproval
			Expect(report.Notices).To(Equal([]doctor.Notice{want}))
			Expect(report.Complete).To(BeFalse())
			Expect(report.IncompleteCauses).To(Equal([]doctor.IncompleteCause{{Code: doctor.NoticeSymlinkOutsideRoot, Count: 1}}))
			expectNoFindings(report)
		},
		Entry("CLAUDE.md, which loads with no approval", "CLAUDE.md", false),
		Entry("CLAUDE.local.md", "CLAUDE.local.md", false),
		Entry(".claude/CLAUDE.md", ".claude/CLAUDE.md", false),
		Entry("AGENTS.md", "AGENTS.md", false),
		Entry("a package's CLAUDE.md", "pkg/CLAUDE.md", false),
		Entry(".claude, which holds files of both kinds", ".claude", false),
		Entry("Copilot's instructions", ".github/copilot-instructions.md", false),
		Entry("a folder of Copilot's instructions", ".github/instructions/team", false),
		Entry("a skill", ".claude/skills/review", false),
		Entry("the rules", ".claude/rules", true),
		Entry("one rule", ".claude/rules/style.md", true),
		Entry("a folder of rules", ".claude/rules/team", true),
		Entry("a package's rules", "pkg/.claude/rules", true),
	)

	DescribeTable("leaves the run complete anywhere else, as before",
		func(path string) {
			report := runOnce(doctor.Input{FS: fstest.MapFS{path: link("../../../../../shared")}})

			Expect(report.Notices).To(Equal([]doctor.Notice{outsideUnloaded(path)}))
			Expect(report.Complete).To(BeTrue())
		},
		Entry("documentation", "docs/shared"),
		Entry("a file below no agent's folder", "notes.md"),
	)

	It("is reported at the path that a link inside the repository gives it, where the agent loads it", func() {
		tree := fstest.MapFS{"pkg/.claude": link("../shared/claude"), "shared/claude/rules": link("../../../team-rules")}

		report := runOnce(doctor.Input{FS: tree})

		Expect(report.Notices).To(ContainElement(outsideRule("pkg/.claude/rules")))
		Expect(report.Complete).To(BeFalse())
	})

	It("is reported behind a link that nothing else makes worth following", func() {
		tree := fstest.MapFS{
			"a/.claude": link("../b"), "b/x.txt": file(""), "b/rules": link("../c"), "c/team": link("../../../team-rules"), "c/x.txt": file(""),
		}

		report := runOnce(doctor.Input{FS: tree})

		Expect(report.Notices).To(ContainElement(outsideRule("a/.claude/rules/team")))
	})

	It("leaves a presence rule undecided, since the file is there for whoever has what it leads to", func() {
		report := runOnce(doctor.Input{FS: fstest.MapFS{"CLAUDE.md": link("../shared/CLAUDE.md"), ".claude/settings.json": file("{}")}})

		expectNoFindings(report)
		Expect(report.Complete).To(BeFalse())
	})
})

var _ = Describe("An import that leads out of the repository (#1462, decision 5)", func() {
	outsideImport := func(path string, line, column int, why doctor.NoticeReason) doctor.Notice {
		return notice(doctor.NoticeImportOutsideRoot, path, true, doctor.NoticeDetail{Reason: why, Line: line, Column: column, NeedsApproval: true})
	}

	DescribeTable("keeps its finding, which does not block, and makes the run incomplete, because Claude Code may load what doctor cannot read",
		func(target string, why doctor.NoticeReason) {
			tree := claudeTree("Read this.\n\nSee @"+target+" first.\n", fstest.MapFS{"docs/link.md": link("../../x.md")})

			report := runOnce(doctor.Input{FS: tree})

			Expect(subjectsOf(report, externalImport)).To(Equal([]string{target}))
			Expect(report.Findings[0].Blocking).To(BeFalse())
			Expect(report.Notices).To(ContainElement(outsideImport("CLAUDE.md", 3, 5, why)))
			Expect(report.Complete).To(BeFalse())
		},
		Entry("in the home folder", "~/.claude/mine.md", doctor.ReasonHome),
		Entry("at an absolute path", "/etc/team/rules.md", doctor.ReasonAbsolute),
		Entry("above the root", "../team/rules.md", doctor.ReasonAboveRoot),
		Entry("through a link", "docs/link.md", doctor.ReasonSymlink),
	)

	DescribeTable("leaves the run complete where Claude Code loads nothing for it, approved or not",
		func(content string, more fstest.MapFS) {
			report := runOnce(doctor.Input{FS: claudeTree(content, more)})

			Expect(subjectsOf(report, externalImport)).To(HaveLen(1))
			Expect(report.Complete).To(BeTrue())
		},
		Entry("with a mark after a name that does not end in .md", "@~/notes.txt,\n", nil),
		Entry("with an extension it does not load", "@~/logo.png\n", nil),
		Entry("naming a folder above the root", "@../../\n", nil),
		Entry("past the fourth level", "@a.md\n", fstest.MapFS{
			"a.md": file("@b.md\n"), "b.md": file("@c.md\n"), "c.md": file("@d.md\n"), "d.md": file("@~/notes.md\n")}),
	)

	It("gives a notice for each such import", func() {
		report := runOnce(doctor.Input{FS: claudeTree("@~/a.md\n@~/b.md\n", nil)})

		Expect(report.Notices).To(Equal([]doctor.Notice{outsideImport("CLAUDE.md", 1, 1, doctor.ReasonHome), outsideImport("CLAUDE.md", 2, 1, doctor.ReasonHome)}))
		Expect(report.IncompleteCauses).To(Equal([]doctor.IncompleteCause{{Code: doctor.NoticeImportOutsideRoot, Count: 2}}))
	})
})

var _ = Describe("An import that starts with @/ and is likely a path alias (consensus panel round 23, Q6)", func() {
	likelyAlias := func(content string, more fstest.MapFS) {
		GinkgoHelper()
		report := runOnce(doctor.Input{FS: claudeTree(content, more)})

		Expect(findingsOf(report, externalImport)).To(HaveLen(1))
		finding := report.Findings[0]
		Expect([]any{finding.Blocking, finding.Severity, finding.Confidence, finding.Basis}).To(
			Equal([]any{false, doctor.SeverityMedium, doctor.ConfidenceMedium, doctor.BasisHeuristic}))
		Expect(finding.Problem).To(ContainSubstring("likely a path alias"))
		Expect(finding.Remediation).To(ContainSubstring("code span"))
		Expect(report.Facts.Edges[0].Status).To(Equal(doctor.EdgeAbsolute))
		Expect(report.Notices).To(BeEmpty())
		Expect(report.Complete).To(BeTrue())
	}
	button := fstest.MapFS{"components/ui/button.tsx": file("")}

	DescribeTable("is reported as one, without blocking, and leaves the run complete, when the repository holds the rest of the path",
		func(content string, more fstest.MapFS) { likelyAlias(content, more) },
		Entry("from the root", "Use @/components/ui/button.tsx here.\n", button),
		Entry("with a mark after it", "Use @/components/ui/button.tsx, please.\n", button),
		Entry("in src, where most web projects point it", "Use @/components/ui/button.tsx here.\n", fstest.MapFS{"src/components/ui/button.tsx": file("")}),
		Entry("in a package's source", "Use @/components/ui/button.tsx here.\n", fstest.MapFS{"apps/web/src/components/ui/button.tsx": file("")}),
		Entry("a file at the root", "Read @/README.md first.\n", fstest.MapFS{"README.md": file("")}),
		Entry("through a link", "Use @/ui/button.tsx here.\n", fstest.MapFS{"ui": link("components/ui"), "components/ui/button.tsx": file("")}),
	)

	It("is found however long the other aliases are", func() {
		report := runOnce(doctor.Input{FS: claudeTree("Use @/components/ui/button.tsx and @/lib/a.ts here.\n",
			fstest.MapFS{"src/components/ui/button.tsx": file(""), "src/lib/a.ts": file("")})})

		Expect(findingsOf(report, externalImport)).To(HaveEach(HaveField("Problem", ContainSubstring("likely a path alias"))))
		Expect(findingsOf(report, externalImport)).To(HaveLen(2))
	})

	DescribeTable("is an absolute path like any other, and makes the run incomplete, when it does not",
		func(content string, more fstest.MapFS) {
			report := runOnce(doctor.Input{FS: claudeTree(content, more)})

			Expect(findingsOf(report, externalImport)).To(HaveLen(1))
			Expect(report.Findings[0].Problem).NotTo(ContainSubstring("likely a path alias"))
			Expect(report.Complete).To(BeFalse())
		},
		Entry("nothing has that path", "Use @/components/ui/button.tsx here.\n", nil),
		Entry("only a part of a folder's name fits", "Use @/ui/button.tsx here.\n", fstest.MapFS{"web-ui/button.tsx": file("")}),
		Entry("only a file of that name in some folder", "Read @/notes.md first.\n", fstest.MapFS{"docs/notes.md": file("")}),
		Entry("only a folder has that name", "Read @/docs.md first.\n", fstest.MapFS{"docs.md/x.txt": file("")}),
		Entry("two slashes", "Read @//docs/a.md first.\n", fstest.MapFS{"docs/a.md": file("")}),
	)

	It("gives nothing in a code span", func() {
		report := runOnce(doctor.Input{FS: claudeTree("Use `@/components/ui/button.tsx` here.\n", button)})

		expectNoFindings(report)
		Expect(report.Complete).To(BeTrue())
	})
})
