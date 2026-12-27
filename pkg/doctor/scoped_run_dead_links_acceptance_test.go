package doctor_test

import (
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const danglingLink = "doctor/dangling-agent-link"

var _ = Describe("A scoped run at a link that leads to nothing (#1392, DR-21)", func() {
	DescribeTable("finds what a full run does, and is complete as that is",
		func(tree fstest.MapFS, path, at string) {
			full := runOnce(doctor.Input{FS: tree})
			Expect(findingsAt(full, []string{at})).To(HaveKey(HavePrefix(danglingLink)))

			report := scopedTo(tree, path)

			Expect(findingsAt(report, []string{at})).To(Equal(findingsAt(full, []string{at})))
			Expect(report.Findings).To(HaveLen(1))
			Expect(report.Complete).To(BeTrue())
			Expect(report.Scope.FullScanAdvised).To(BeTrue())
		},
		Entry("the CLAUDE.md", fstest.MapFS{"CLAUDE.md": link("gone.md")}, "CLAUDE.md", "CLAUDE.md"),
		Entry("one that goes round", fstest.MapFS{"AGENTS.md": link("AGENTS.md")}, "AGENTS.md", "AGENTS.md"),
		Entry("a rule", fstest.MapFS{"p/.claude/rules/a.md": link("../../../gone.md")}, "p/.claude/rules/a.md", "p/.claude/rules/a.md"),
		Entry("one that git ignores", fstest.MapFS{".gitignore": gitignore("CLAUDE.local.md\n"), "CLAUDE.local.md": link("gone.md")}, "CLAUDE.local.md", "CLAUDE.local.md"),
		Entry("one that leads to what git ignores", fstest.MapFS{".gitignore": gitignore("gone.md\n"), "CLAUDE.md": link("gone.md")}, "CLAUDE.md", "CLAUDE.md"),
		Entry("one into a submodule that is not checked out", fstest.MapFS{".gitmodules": file("[submodule \"m\"]\n\tpath = m\n\turl = u\n"), "CLAUDE.md": link("m/x.md")}, "CLAUDE.md", "CLAUDE.md"),
		Entry("a folder above the named path", fstest.MapFS{".claude/rules": link("../gone")}, ".claude/rules/a.md", ".claude/rules"),
		Entry("a skill that a link to a folder leads to", fstest.MapFS{".claude/skills": link("../.agents/skills"), ".agents/skills/x/SKILL.md": link("gone.md")}, ".claude/skills/x/SKILL.md", ".agents/skills/x/SKILL.md"),
		Entry("a file in a folder that .claude/rules links to", fstest.MapFS{".claude/rules": link("../docs/rules"), "docs/rules/a.md": link("gone.md")}, "docs/rules/a.md", ".claude/rules/a.md"),
		Entry("a rule of a package whose folder of rules is a link", fstest.MapFS{"p/.claude/rules": link("../../docs/rules"), "docs/rules/a.md": link("gone.md")}, "p/.claude/rules/a.md", "p/.claude/rules/a.md"),
		Entry("a skill whose folder .claude/skills links to", fstest.MapFS{".claude/skills/x": link("../../lib/x"), "lib/x/SKILL.md": link("gone.md")}, "lib/x/SKILL.md", ".claude/skills/x/SKILL.md"),
	)

	It("says nothing of one at a file that it only reads to decide about the named one, and stays complete", func() {
		tree := fstest.MapFS{"CLAUDE.md": link("gone.md"), ".claude/rules/a.md": link("gone.md"), "p/AGENTS.md": file("@x.md\n"), "p/x.md": file("")}

		report := scopedTo(tree, "p/AGENTS.md")

		Expect(report.Findings).To(BeEmpty())
		Expect(report.Complete).To(BeTrue())
	})

	It("finds nothing at one that claudeMdExcludes names, and says so", func() {
		tree := fstest.MapFS{".claude/settings.json": file(`{"claudeMdExcludes": ["**/CLAUDE.md"]}`), "CLAUDE.md": link("gone.md")}

		report := scopedTo(tree, "CLAUDE.md")

		Expect(report.Findings).To(BeEmpty())
		Expect(report.Notices).To(ContainElement(And(HaveField("Code", doctor.NoticeExcludedAgentFile), HaveField("Path", "CLAUDE.md"))))
	})

	It("leaves the run incomplete at one that no rule decides, as a full run does (#1496)", func() {
		tree := fstest.MapFS{".claude/skills/x": link("../../gone")}
		Expect(runOnce(doctor.Input{FS: tree}).Complete).To(BeFalse())

		Expect(scopedTo(tree, ".claude/skills/x/SKILL.md").Complete).To(BeFalse())
	})

	It("does not look at a place that leads to another folder, or where no rule reports a link", func() {
		tree := fstest.MapFS{"lib/x/SKILL.md": link("gone.md"), ".claude/skills/x/SKILL.md": link("gone.md"), ".claude/commands": link("../docs"), "docs/a.txt": link("gone.md")}

		report := scopedTo(tree, "lib/x/SKILL.md", "docs/a.txt")

		Expect(report.Findings).To(BeEmpty())
		Expect(report.Notices).To(HaveEach(HaveField("Path", BeElementOf("lib/x/SKILL.md", "docs/a.txt"))))
	})

	It("takes a link that it cannot read for no link to nothing, as a full run does", func() {
		report := scopedTo(fstest.MapFS{"CLAUDE.md": link("")}, "CLAUDE.md")

		Expect(report.Findings).To(BeEmpty())
		Expect(report.Complete).To(BeFalse())
		Expect(report.Scope.FullScanAdvised).To(BeFalse())
	})

	It("advises a full scan at one that is no agent file, since other files may name it", func() {
		report := scopedTo(fstest.MapFS{"docs/x.md": link("gone.md")}, "docs/x.md")

		Expect(report.Findings).To(BeEmpty())
		Expect(report.Scope.FullScanAdvised).To(BeTrue())
	})
})
