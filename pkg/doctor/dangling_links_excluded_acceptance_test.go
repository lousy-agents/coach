package doctor_test

import (
	"io/fs"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Links to nothing that claudeMdExcludes names, or that several links lead to (review of PR 1492; #1392)", func() {
	sharedRule := func(more fstest.MapFS) fstest.MapFS {
		tree := fstest.MapFS{"b/.claude": link("../t"), "a/.claude": link("../t"), "t/rules/r.md": link("gone.md"), "CLAUDE.md": file("Text.\n")}
		for name, given := range more {
			tree[name] = given
		}
		return tree
	}

	It("asks claudeMdExcludes about each path that leads to the link (M3)", func() {
		tree := sharedRule(fstest.MapFS{sharedSettings: excludingSettings("**/a/.claude/rules/**")})

		report := runOnce(doctor.Input{FS: tree})

		Expect(report.Findings).To(HaveLen(1))
		Expect(verdictOf(report.Findings[0])).To(Equal(blocksLink))
		Expect(report.Findings[0].Path).To(Equal("b/.claude/rules/r.md"))
		Expect(report.Findings[0].RelatedLocations).To(BeEmpty())
		Expect(report.Notices).To(ContainElement(excluded("a/.claude/rules/r.md")))
	})

	It("says nothing where it names each of them", func() {
		report := runOnce(doctor.Input{FS: sharedRule(fstest.MapFS{sharedSettings: excludingSettings("**/.claude/rules/**")})})

		expectNoFindings(report)
		Expect(report.Complete).To(BeTrue())
	})

	It("lists every other path that leads to the link (L6)", func() {
		report := runOnce(doctor.Input{FS: sharedRule(fstest.MapFS{"c/.claude": link("../t"), "d/.claude": link("../t")})})

		Expect(report.Findings).To(HaveLen(1))
		Expect(report.Findings[0].Path).To(Equal("a/.claude/rules/r.md"))
		Expect(report.Findings[0].RelatedLocations).To(Equal([]doctor.Location{{Path: "b/.claude/rules/r.md"}, {Path: "c/.claude/rules/r.md"}, {Path: "d/.claude/rules/r.md"}}))
		Expect(report.Complete).To(BeTrue())
	})

	It("leaves the run incomplete where it cannot list every path and claudeMdExcludes names one", func() {
		tree := sharedRule(fstest.MapFS{sharedSettings: excludingSettings("**/a/.claude/rules/**")})

		report := runOnce(doctor.Input{FS: tree, Limits: doctor.Limits{MaxLinkCopies: 1}})

		Expect(report.Complete).To(BeFalse())
	})

	DescribeTable("compares it as it does a missing import where the repository's folder decides (M4)", func(at string, linked *fstest.MapFile, complete bool) {
		tree := fstest.MapFS{at: linked, sharedSettings: excludingSettings("**/app/" + at)}

		report := runOnce(doctor.Input{FS: tree})

		Expect(report.Complete).To(Equal(complete))
		Expect(unverifiedIn(report)).To(HaveLen(1))
		Expect(unverifiedIn(report)[0].Incomplete).To(Equal(!complete))
	},
		Entry("a CLAUDE.md that leads to nothing", "CLAUDE.md", link("gone.md"), false),
		Entry("a CLAUDE.md with an import of nothing", "CLAUDE.md", file("@gone.md\n"), false),
		Entry("a rule that leads to nothing", ".claude/rules/r.md", link("gone.md"), false),
		Entry("a CLAUDE.md with nothing wrong", "CLAUDE.md", file("Text.\n"), true),
	)

	It("stays complete there when the finding would only warn", func() {
		tree := fstest.MapFS{"CLAUDE.md": link("mine.md"), ".gitignore": file("mine.md\n"), sharedSettings: excludingSettings("**/app/CLAUDE.md")}

		Expect(runOnce(doctor.Input{FS: tree}).Complete).To(BeTrue())
	})

	It("does not tell anyone to move what a link to nothing leads to (L1)", func() {
		tree := fstest.MapFS{"CLAUDE.md": link("gone.md"), sharedSettings: settingsWithMore("**/CLAUDE.md")}

		report := runOnce(doctor.Input{FS: tree})

		Expect(report.Complete).To(BeFalse())
		Expect(unverifiedIn(report)[0].Detail.Fix).To(BeEmpty())
	})

	It("says nothing of a link among the rules with another name that it names (L7)", func() {
		report := runOnce(doctor.Input{FS: fstest.MapFS{".claude/rules/shared": link("gone"), sharedSettings: excludingSettings("**/.claude/rules/**")}})

		expectNoFindings(report)
		Expect(report.Complete).To(BeTrue())
	})

	DescribeTable("leaves the run incomplete at a SKILL.md where Claude Code looks for none (M1)", func(at string) {
		report := runOnce(doctor.Input{FS: fstest.MapFS{at: link("gone.md"), "CLAUDE.md": file("Text.\n"), ".claude/skills/pdf/SKILL.md": file("---\nname: pdf\n---\n")}})

		expectNoFindings(report)
		Expect(report.Notices).To(Equal([]doctor.Notice{unresolved(at, doctor.ReasonNotExist)}))
	},
		Entry("among a skill's helper files", ".claude/skills/pdf/templates/SKILL.md"),
		Entry("in a folder of skills", ".claude/skills/office/pdf/SKILL.md"),
		Entry("right in the folder of skills", ".claude/skills/SKILL.md"),
	)

	It("does not call a link dead that it could not read, since one deleted during the run looks so (L5)", func() {
		tree := vanishingLinkFS{fstest.MapFS{"CLAUDE.md": link("docs/a.md"), "docs/a.md": file("Text.\n")}}

		report := runOnce(doctor.Input{FS: tree})

		expectNoFindings(report)
		Expect(report.Notices).To(Equal([]doctor.Notice{unresolved("CLAUDE.md", doctor.ReasonOther)}))
	})
})

// vanishingLinkFS lists each link and says that it is not there when its text is asked for.
type vanishingLinkFS struct{ fstest.MapFS }

func (vanishingLinkFS) ReadLink(name string) (string, error) {
	return "", &fs.PathError{Op: "readlink", Path: name, Err: fs.ErrNotExist}
}
