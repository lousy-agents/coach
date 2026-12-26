package doctor_test

import (
	"io/fs"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("The folders in which doctor looks for ignored files that an agent loads (consensus panel round 22, Q1.8)", func() {
	const gone = "@./gone.md\n"

	DescribeTable("leaves alone what no agent loads there",
		func(patterns, untouched string, tree fstest.MapFS) {
			fsys := newImportRecordingFS(ignoring(patterns, tree))

			report := runOnce(doctor.Input{FS: fsys})

			expectNoFindings(report)
			Expect(fsys.touched(untouched)).To(BeFalse())
			Expect(report.Complete).To(BeTrue())
		},
		Entry("a folder that has the name of a memory file", "CLAUDE.md\n", "readdir:CLAUDE.md", fstest.MapFS{"CLAUDE.md/CLAUDE.md": file(gone)}),
		Entry("a folder that doctor skips by name, among the rules", ".claude/\n", "readdir:.claude/rules/node_modules", fstest.MapFS{".claude/rules/node_modules/r.md": file(gone)}),
		Entry("a link to a folder that has such a name", ".claude/\nout/\n", "readdir:out", fstest.MapFS{".claude/rules/node_modules": link("../../out"), "out/r.md": file(gone)}),
		Entry("a link among the rules to a file that is no rule", ".claude/\n", "open:docs/notes.txt", fstest.MapFS{".claude/rules/notes.txt": link("../../docs/notes.txt"), "docs/notes.txt": file(gone)}),
		Entry("a memory file's name that is a link to a folder", "/CLAUDE.md\nout/\n", "readdir:out", fstest.MapFS{"CLAUDE.md": link("out"), "out/CLAUDE.md": file(gone)}),
	)

	It("reports what it meets in path order, which is not the order the walk meets it in", func() {
		report := runOnce(doctor.Input{FS: ignoring("CLAUDE.md\n", fstest.MapFS{"a/CLAUDE.md": link("gone"), "a-b/CLAUDE.md": link("gone")})})

		expectNotices(report, ignoredUnread("a/CLAUDE.md"), ignoredUnread("a-b/CLAUDE.md"),
			unresolved("a-b/CLAUDE.md", doctor.ReasonNotExist), unresolved("a/CLAUDE.md", doctor.ReasonNotExist))
	})

	DescribeTable("says what keeps it from reading one, and is incomplete",
		func(fsys fs.FS, want doctor.Notice) {
			report := runOnce(doctor.Input{FS: fsys})

			Expect(report.Notices).To(ContainElement(want))
			Expect(report.Complete).To(BeFalse())
		},
		Entry("a named pipe", ignoring("CLAUDE.local.md\n", fstest.MapFS{"CLAUDE.local.md": {Mode: fs.ModeNamedPipe}}), notice(doctor.NoticeUnreadableFile, "CLAUDE.local.md", true, reason(doctor.ReasonNotRegular))),
		Entry("a link over a file system that cannot read links", allButLinksFS{ignoring("CLAUDE.local.md\n", fstest.MapFS{"CLAUDE.local.md": link("docs/mine.md"), "docs/mine.md": file("")})},
			unresolved("CLAUDE.local.md", doctor.ReasonNoLinkFacts)),
		Entry("a folder that cannot be listed", failingPathsFS{ignoring(".claude/\n", fstest.MapFS{".claude/rules/r.md": file("")}), map[string]error{"readdir:.claude/rules": fs.ErrPermission}},
			notice(doctor.NoticeUnreadableDirectory, ".claude/rules", true, reason(doctor.ReasonPermission))),
		Entry("a folder that lists a name twice", extraEntriesFS{MapFS: ignoring(".claude/\n", fstest.MapFS{".claude/rules/r.md": file("")}), extra: []fs.DirEntry{namedEntry("r.md")}, at: ".claude/rules"},
			notice(doctor.NoticeUnreadableDirectory, ".claude/rules", true, reason(doctor.ReasonInvalid))),
		Entry("a settings file larger than doctor reads", ignoring(".claude/\n", fstest.MapFS{".claude/settings.json": file(string(make([]byte, 1<<20+1)))}), limitReached(".claude/settings.json", "max_file_bytes", 1<<20)),
	)

	DescribeTable("ends at a link to a folder it came through or from",
		func(at string, tree fstest.MapFS) {
			report := runOnce(doctor.Input{FS: ignoring(".claude\n", tree)})

			Expect(findingsOf(report, malformedImport)).To(HaveLen(1))
			Expect(findingsOf(report, malformedImport)[0].RelatedLocations).To(BeEmpty())
			Expect(report.Notices).To(ContainElement(cycle(at)))
			Expect(report.Complete).To(BeTrue())
		},
		Entry("the root, from a folder reached through a link", "pkg/.claude/rules/root",
			fstest.MapFS{"pkg/.claude": link("../tools/claude"), "tools/claude/rules/root": link("../../.."), "tools/claude/rules/r.md": file(gone)}),
		Entry("the folder that holds it, reached through a link", "pkg/.claude/rules/again",
			fstest.MapFS{"pkg/.claude": link("../tools/claude"), "tools/claude/rules/again": link("."), "tools/claude/rules/r.md": file(gone)}),
	)

	It("does not walk through a link to a folder above, but checks the files there that Claude Code loads as rules through it (Claude Code 2.1.358)", func() {
		report := runOnce(doctor.Input{FS: ignoring(".claude\n", fstest.MapFS{
			"a/b/.claude/rules/up": link("../../.."), "a/b/.claude/rules/r.md": file(gone), "a/team.md": file(gone), "a/notes.txt": file(gone), "other.md": file(gone),
		})})

		found := []string{}
		for _, finding := range findingsOf(report, malformedImport) {
			found = append(found, finding.Path)
		}
		Expect(found).To(Equal([]string{"a/b/.claude/rules/r.md", "a/b/.claude/rules/up/team.md"}))
		Expect(report.Notices).To(ContainElement(cycle("a/b/.claude/rules/up")))
	})

	It("follows a link from a folder it reached through a link to one above that, which is a new way for the agent too", func() {
		report := runOnce(doctor.Input{FS: ignoring(".claude\n", fstest.MapFS{
			"pkg/.claude": link("../tools/x/claude"), "tools/x/claude/rules/team": link("../../../team"), "tools/x/claude/rules/up": link("../.."), "tools/team/r.md": file(gone), "tools/x/up.md": file(gone),
		})})

		Expect(findingsOf(report, malformedImport)).To(HaveLen(2))
	})

	DescribeTable("counts against max_link_copies what it reaches through links",
		func(tree fstest.MapFS) {
			report := runOnce(doctor.Input{FS: ignoring(".claude\n", tree), Limits: doctor.Limits{MaxLinkCopies: 3}})

			Expect(report.Notices).To(ContainElement(HaveField("Detail.Limit", "max_link_copies")))
			Expect(report.Complete).To(BeFalse())
		},
		Entry("each link", fstest.MapFS{"a/.claude": link("../s"), "b/.claude": link("../s"), "c/.claude": link("../s"), "d/.claude": link("../s"), "s/x.txt": file("")}),
		Entry("each file", fstest.MapFS{"a/.claude": link("../s"), "s/rules/1.md": file(""), "s/rules/2.md": file(""), "s/rules/3.md": file("")}),
	)

	Describe("with claudeMdExcludes", func() {
		excluding := func(tree fstest.MapFS) fstest.MapFS {
			tree[".claude/settings.json"] = excludingSettings("**/AGENTS.md", "**/CLAUDE.local.md")
			return tree
		}

		It("does not read a file that only Claude Code loads and that is left out", func() {
			report := runOnce(doctor.Input{FS: ignoring("CLAUDE.local.md\n", excluding(fstest.MapFS{"CLAUDE.local.md": file("[a](gone.md)\n")}))})

			expectNoFindings(withoutPresence(report))
			Expect(report.Notices).To(ConsistOf(ignoredUnread("CLAUDE.local.md"), excluded("CLAUDE.local.md"), unverified(settingsAccepted, ".claude/settings.json", false)))
		})

		It("reads an AGENTS.md that is left out, for its links, because Codex loads it all the same", func() {
			report := runOnce(doctor.Input{FS: ignoring("AGENTS.md\n", excluding(fstest.MapFS{"AGENTS.md": file("[a](gone.md) and @./gone.md\n")}))})

			Expect(subjectsOf(report, brokenReference)).To(Equal([]string{"gone.md"}))
			Expect(subjectsOf(report, malformedImport)).To(BeEmpty())
			Expect(report.Notices).To(ContainElements(readThoughIgnored("AGENTS.md"), excluded("AGENTS.md")))
		})
	})

	It("checks the links of a .claude/AGENTS.md that Claude Code loads, and names no path at which none loads the file", func() {
		loaded := runOnce(doctor.Input{FS: ignoring(".claude/AGENTS.md\n", fstest.MapFS{".claude/AGENTS.md": file("[a](gone.md)\n")})})
		notLoaded := runOnce(doctor.Input{FS: ignoring(".claude/AGENTS.md\n", fstest.MapFS{
			".claude/AGENTS.md": link("../AGENTS.md"), "AGENTS.md": file("[a](gone.md)\n"), "CLAUDE.md": file("Read this.\n"),
		})})

		Expect(subjectsOf(loaded, brokenReference)).To(Equal([]string{"gone.md"}))
		Expect(findingsOf(notLoaded, brokenReference)).To(HaveLen(1))
		Expect(findingsOf(notLoaded, brokenReference)[0].RelatedLocations).To(BeEmpty())
	})
})

// withoutPresence returns report without its findings of files that are missing.
func withoutPresence(report doctor.Report) doctor.Report {
	kept := []doctor.Finding{}
	for _, finding := range report.Findings {
		if finding.RuleID != "doctor/missing-claude-md" {
			kept = append(kept, finding)
		}
	}
	report.Findings = kept
	return report
}
