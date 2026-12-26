package doctor_test

import (
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Broken references: which files are read", func() {
	DescribeTable("every Markdown file a harness loads as instructions, whether or not Claude imports from it",
		func(path string) {
			report := runOnce(doctor.Input{FS: fstest.MapFS{path: file("[a](gone.md)\n")}})

			found := findingsOf(report, brokenReference)
			Expect(found).To(HaveLen(1))
			Expect(found[0].Path).To(Equal(path))
		},
		Entry("AGENTS.md", "AGENTS.md"),
		Entry("a nested AGENTS.md", "pkg/AGENTS.md"),
		Entry("another spelling below the root", "pkg/agents.md"),
		Entry("AGENTS.override.md", "AGENTS.override.md"),
		Entry("CLAUDE.md", "CLAUDE.md"),
		Entry("a nested CLAUDE.local.md", "pkg/CLAUDE.local.md"),
		Entry("a CLAUDE.md inside a skill", ".claude/skills/x/CLAUDE.md"),
		Entry(".claude/AGENTS.md", ".claude/AGENTS.md"),
		Entry("a Claude rule", ".claude/rules/go/style.md"),
		Entry("a nested folder's Claude rule", "pkg/.claude/rules/style.md"),
		Entry("GEMINI.md", "GEMINI.md"),
		Entry("Copilot's repository instructions", ".github/copilot-instructions.md"),
		Entry("Copilot's path-specific instructions", ".github/instructions/a/go.instructions.md"),
		Entry("an AGENTS.md among them", ".github/instructions/AGENTS.md"),
		Entry("a Copilot agent", ".github/agents/reviewer.md"),
	)

	DescribeTable("no other file, an agent file that is not instructions included",
		func(path string) {
			Expect(brokenIn(fstest.MapFS{path: file("[a](gone.md)\n")})).To(BeEmpty())
		},
		Entry("a README", "README.md"),
		Entry("a spelling of AGENTS.md that is instructions only below the root", "agents.md"),
		Entry("a Claude skill", ".claude/skills/x/SKILL.md"),
		Entry("a Claude command", ".claude/commands/x.md"),
		Entry("a Claude subagent", ".claude/agents/x.md"),
		Entry("an AGENTS.md inside a skill", ".claude/skills/x/AGENTS.md"),
		Entry("an AGENTS.md that is a Copilot agent's neighbour in a subfolder", ".github/agents/x/AGENTS.md"),
		Entry("a rule file that is not Markdown", ".claude/rules/notes.txt"),
		Entry("a file beside Copilot's path-specific instructions", ".github/instructions/README.md"),
	)

	It("leaves a document that an instruction file imports or links to alone", func() {
		tree := fstest.MapFS{"CLAUDE.md": file("@docs/a.md\n[a](docs/a.md)\n"), "docs/a.md": file("[b](gone.md)\n")}

		Expect(brokenIn(tree)).To(BeEmpty())
	})

	It("leaves a git-ignored instruction file alone, unless an agent loads it by its name", func() {
		tree := fstest.MapFS{".github/copilot-instructions.md": file("[b](gone.md)\n"), ".gitignore": file("copilot-instructions.md\n")}

		Expect(brokenIn(tree)).To(BeEmpty())
	})

	It("reports a file loaded at several paths once, at the first, and lists the others", func() {
		tree := fstest.MapFS{
			"AGENTS.md": file("[a](gone.md) [b](docs/a.md)\n"), "docs/a.md": file(""),
			"CLAUDE.md": link("AGENTS.md"), ".github/copilot-instructions.md": link("../AGENTS.md"),
		}

		found := findingsOf(runOnce(doctor.Input{FS: tree}), brokenReference)

		at := doctor.Range{StartLine: 1, EndLine: 1, StartColumn: 5, EndColumn: 12}
		Expect(found).To(HaveLen(1))
		Expect(found[0].Path).To(Equal(".github/copilot-instructions.md"))
		Expect(found[0].Range).To(Equal(&at))
		Expect(found[0].RelatedLocations).To(Equal([]doctor.Location{{Path: "AGENTS.md", Range: &at}, {Path: "CLAUDE.md", Range: &at}}))
		Expect(found[0].RelatedLocationsLeftOut).To(BeZero())
	})

	It("cuts the other paths to max_related_locations and counts the rest", func() {
		tree := fstest.MapFS{
			"AGENTS.md": file("[a](gone.md)\n"), "a/AGENTS.md": link("../AGENTS.md"), "b/AGENTS.md": link("../AGENTS.md"), "c/AGENTS.md": link("../AGENTS.md"),
		}

		found := findingsOf(runOnce(doctor.Input{FS: tree, Limits: doctor.Limits{MaxRelatedLocations: 1}}), brokenReference)

		Expect(found).To(HaveLen(1))
		Expect(found[0].RelatedLocations).To(HaveLen(1))
		Expect(found[0].RelatedLocations[0].Path).To(Equal("a/AGENTS.md"))
		Expect(found[0].RelatedLocationsLeftOut).To(Equal(2))
	})

	It("opens each instruction file once, one that Claude also imports from included (consensus panel Q16)", func() {
		fsys := newImportRecordingFS(fstest.MapFS{
			"CLAUDE.md": file("@AGENTS.md\n[a](gone.md)\n"), "AGENTS.md": file("[b](lost.md)\n"), "pkg/AGENTS.md": link("../AGENTS.md"),
		})

		report := runOnce(doctor.Input{FS: fsys})

		Expect(subjectsOf(report, brokenReference)).To(ConsistOf("gone.md", "lost.md"))
		Expect(fsys.calls("open:CLAUDE.md")).To(Equal(1))
		Expect(fsys.calls("open:AGENTS.md")).To(Equal(1))
	})

	It("reads an instruction file that is a link to a .gitignore the matcher already read", func() {
		tree := fstest.MapFS{".claude/.gitignore": file("[a](gone.md)\n"), ".claude/rules/x.md": link("../.gitignore")}

		Expect(brokenIn(tree)).To(Equal([]string{"gone.md"}))
	})
})
