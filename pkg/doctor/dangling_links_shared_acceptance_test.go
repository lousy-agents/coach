package doctor_test

import (
	"io/fs"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("A link to nothing in a folder that agents share through links (recheck of PR 1492; #1392)", func() {
	It("blocks at the first path where it blocks, and lists the one before it where it would only warn (M7)", func() {
		report := runOnce(doctor.Input{FS: withInstructions(fstest.MapFS{"shared/x.json": link("../gone.json"), ".claude/rules/hooks": link("../../shared"), ".github/hooks": link("../shared")})})

		Expect(report.Findings).To(HaveLen(1))
		finding := report.Findings[0]
		Expect(verdictOf(finding)).To(Equal(blocksLink))
		Expect([]string{finding.Path, finding.Subject.Text}).To(Equal([]string{".github/hooks/x.json", ".github/hooks/x.json"}))
		Expect(finding.Problem).To(Equal(copilotHooksLost))
		Expect(finding.RelatedLocations).To(Equal([]doctor.Location{{Path: ".claude/rules/hooks/x.json"}}))
		Expect(report.Complete).To(BeTrue())
	})

	It("blocks at a later path where the first is one below another skill, at which no agent looks (M8)", func() {
		report := runOnce(doctor.Input{FS: withInstructions(fstest.MapFS{"skills/office/pdf/SKILL.md": link("../../../gone.md"), ".github/skills": link("../skills"), ".agents/skills/a": link("../../skills/office"), ".agents/skills/SKILL.md": file("Text.\n")})})

		Expect(report.Findings).To(HaveLen(1))
		Expect(verdictOf(report.Findings[0])).To(Equal(blocksLink))
		Expect(report.Findings[0].Path).To(Equal(".github/skills/office/pdf/SKILL.md"))
		Expect(report.Complete).To(BeTrue())
		Expect(report.Findings[0].RelatedLocations).To(Equal([]doctor.Location{{Path: ".agents/skills/a/pdf/SKILL.md"}}))
	})

	It("only warns, once, where it warns at each of its paths", func() {
		report := runOnce(doctor.Input{FS: withInstructions(fstest.MapFS{"shared/notes.txt": link("gone"), ".claude/rules/hooks": link("../../shared"), ".claude/skills/office": link("../../shared")})})

		Expect(report.Findings).To(HaveLen(1))
		Expect(report.Findings[0].Blocking).To(BeFalse())
		Expect(report.Findings[0].RelatedLocations).To(HaveLen(1))
		Expect(report.Complete).To(BeTrue())
	})

	DescribeTable("looks at it by each path also where something else in the folder gets a notice after it", func(after *fstest.MapFile) {
		tree := withInstructions(fstest.MapFS{"t/rules/a.md": link("gone"), "t/rules/b.md": after, "api/.claude": link("../t"), "web/.claude": link("../t"), sharedSettings: excludingSettings("**/api/**")})

		report := runOnce(doctor.Input{FS: tree})

		Expect(subjectsOf(report, danglingAgentLink)).To(Equal([]string{"web/.claude/rules/a.md"}))
		Expect(verdictOf(report.Findings[0])).To(Equal(blocksLink))
	},
		Entry("a link out of the repository", link("../../../out.md")),
		Entry("a pipe", &fstest.MapFile{Mode: fs.ModeNamedPipe | 0o644}),
	)

	It("blocks at a file where git ignores what is missing only as a folder, though a folder there would warn", func() {
		tree := withInstructions(fstest.MapFS{".gitignore": file("gone.json/\n"), "shared/x.json": link("../gone.json"), ".claude/rules/hooks": link("../../shared"), ".github/hooks": link("../shared")})

		report := runOnce(doctor.Input{FS: tree})

		Expect(report.Findings).To(HaveLen(1))
		Expect(verdictOf(report.Findings[0])).To(Equal(blocksLink))
		Expect(report.Findings[0].Path).To(Equal(".github/hooks/x.json"))
	})

	It("blocks at a skill whose folder is named .claude (Claude Code 2.1.358)", func() {
		tree := withInstructions(fstest.MapFS{"skills/.claude/SKILL.md": link("gone.md"), "api/.claude/skills": link("../../skills")})

		Expect(subjectsOf(runOnce(doctor.Input{FS: tree}), danglingAgentLink)).To(Equal([]string{"api/.claude/skills/.claude/SKILL.md"}))
	})

	It("blocks at a skill of a package whose folder of skills is a link (M9)", func() {
		report := runOnce(doctor.Input{FS: withInstructions(fstest.MapFS{"skills/pdf/SKILL.md": link("../../gone.md"), "packages/web/.claude/skills": link("../../../skills")})})

		Expect(report.Findings).To(HaveLen(1))
		Expect(verdictOf(report.Findings[0])).To(Equal(blocksLink))
		Expect(report.Findings[0].Path).To(Equal("packages/web/.claude/skills/pdf/SKILL.md"))
	})

	It("blocks at a skill's folder that leads to nothing there, as it does with no link above it (M9; #1496)", func() {
		report := runOnce(doctor.Input{FS: withInstructions(fstest.MapFS{"skills/pdf": link("../gone"), "packages/web/.claude/skills": link("../../../skills")})})

		Expect(subjectsOf(report, danglingAgentLink)).To(Equal([]string{"packages/web/.claude/skills/pdf"}))
		Expect(verdictOf(report.Findings[0])).To(Equal(blocksLink))
		Expect(report.Complete).To(BeTrue())
	})
})
