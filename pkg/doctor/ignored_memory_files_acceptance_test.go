package doctor_test

import (
	"fmt"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// readThoughIgnored is the notice of a file that git ignores, that an agent loads by its name, and that the run read.
func readThoughIgnored(path string) doctor.Notice {
	return notice(doctor.NoticeIgnoredAgentFile, path, false, doctor.NoticeDetail{HarnessLoads: true})
}

func ignoredUnread(path string) doctor.Notice {
	return notice(doctor.NoticeIgnoredAgentFile, path, false, doctor.NoticeDetail{})
}

// ignoring returns tree with a root .gitignore holding patterns.
func ignoring(patterns string, tree fstest.MapFS) fstest.MapFS {
	tree[".gitignore"] = file(patterns)
	return tree
}

var _ = Describe("Files that an agent loads by name and that git ignores (consensus panel round 22, Q1.8)", func() {
	DescribeTable("are read and checked, imports included, with a notice that leaves the run complete",
		func(patterns, path, importing string) {
			report := runListing(doctor.Input{FS: ignoring(patterns, fstest.MapFS{path: file(importing)})})

			Expect(subjectsOf(report, malformedImport)).To(HaveLen(1))
			Expect(findingsOf(report, malformedImport)[0].Path).To(Equal(path))
			Expect(report.Notices).To(ContainElement(readThoughIgnored(path)))
			Expect(report.Complete).To(BeTrue())
			Expect(report.Facts.Files).To(Equal([]string{".gitignore"}), "git-ignore rules still decide the inventory")
			Expect(report.Facts.AgentFiles).To(BeEmpty())
		},
		Entry("CLAUDE.local.md", "CLAUDE.local.md\n", "CLAUDE.local.md", "@./gone.md\n"),
		Entry("CLAUDE.md", "CLAUDE.md\n", "CLAUDE.md", "@./gone.md\n"),
		Entry("a package's CLAUDE.local.md", "CLAUDE.local.md\n", "pkg/CLAUDE.local.md", "@./gone.md\n"),
		Entry("AGENTS.md", "AGENTS.md\n", "AGENTS.md", "@./gone.md\n"),
		Entry(".claude/CLAUDE.md", ".claude/CLAUDE.md\n", ".claude/CLAUDE.md", "@./gone.md\n"),
		Entry("a rule", "*.md\n", ".claude/rules/style.md", "@./gone.md\n"),
		Entry("a rule in an ignored rules folder", "rules/\n", ".claude/rules/go/style.md", "@./gone.md\n"),
		Entry("a rule in an ignored folder of rules", "go/\n", ".claude/rules/go/style.md", "@./gone.md\n"),
	)

	It("looks for them in a .claude folder that git ignores, and names the folder, whose other files it does not read", func() {
		fsys := newImportRecordingFS(ignoring(".claude/\n", fstest.MapFS{
			".claude/CLAUDE.md": file("@./gone-a.md\n"), ".claude/rules/r.md": file("@./gone-b.md\n"),
			".claude/rules/notes.txt": file(""), ".claude/skills/x/SKILL.md": file(""), ".claude/commands/c.md": file(""),
		}))

		report := runListing(doctor.Input{FS: fsys})

		Expect(subjectsOf(report, malformedImport)).To(ConsistOf("./gone-a.md", "./gone-b.md"))
		expectNotices(report, ignoredUnread(".claude"), readThoughIgnored(".claude/CLAUDE.md"), readThoughIgnored(".claude/rules/r.md"))
		Expect(fsys.touched("skills/x")).To(BeFalse())
		Expect(fsys.touched("open:.claude/rules/notes.txt")).To(BeFalse())
		Expect(report.Complete).To(BeTrue())
	})

	It("does not look for them in any other folder that git ignores", func() {
		fsys := newImportRecordingFS(ignoring("build/\n", fstest.MapFS{"build/CLAUDE.md": file("@./gone.md\n"), "build/.claude/CLAUDE.md": file("")}))

		report := runOnce(doctor.Input{FS: fsys})

		expectNoFindings(report)
		Expect(report.Notices).To(BeEmpty())
		Expect(fsys.touched("build/")).To(BeFalse())
	})

	It("follows an import from one into another ignored file", func() {
		report := runOnce(doctor.Input{FS: ignoring("*.local.md\n", fstest.MapFS{
			"CLAUDE.local.md": file("@notes.local.md\n"), "notes.local.md": file("@./gone.md\n"),
		})})

		Expect(findingsOf(report, malformedImport)).To(HaveLen(1))
		Expect(findingsOf(report, malformedImport)[0].Path).To(Equal("notes.local.md"))
	})

	It("checks its links too, against the same rules as any other instruction file", func() {
		report := runOnce(doctor.Input{FS: ignoring("CLAUDE.local.md\nout/\n", fstest.MapFS{
			"CLAUDE.local.md": file("[a](docs/gone.md) and [b](out/built.md)\n"),
		})})

		Expect(subjectsOf(report, "doctor/broken-reference")).To(Equal([]string{"docs/gone.md"}))
	})

	It("reads AGENTS.override.md, which Codex loads by name, for its links and not for imports", func() {
		report := runOnce(doctor.Input{FS: ignoring("AGENTS.override.md\n", fstest.MapFS{"AGENTS.override.md": file("@./gone.md and [a](gone.md)\n")})})

		Expect(subjectsOf(report, "doctor/broken-reference")).To(Equal([]string{"gone.md"}))
		Expect(subjectsOf(report, malformedImport)).To(BeEmpty())
		Expect(report.Notices).To(ContainElement(readThoughIgnored("AGENTS.override.md")))
	})

	It("leaves out an ignored .claude/AGENTS.md that no agent loads, since a CLAUDE.md is there", func() {
		fsys := newImportRecordingFS(ignoring(".claude/AGENTS.md\n", fstest.MapFS{"CLAUDE.md": file("Read this.\n"), ".claude/AGENTS.md": file("@./gone.md\n")}))

		report := runOnce(doctor.Input{FS: fsys})

		expectNotices(report, ignoredUnread(".claude/AGENTS.md"))
		Expect(fsys.touched("open:.claude/AGENTS.md")).To(BeFalse())
		Expect(report.Complete).To(BeTrue())
	})

	It("does not count one for a presence rule, or as a sign that Claude Code is in use", func() {
		alone := runOnce(doctor.Input{FS: ignoring("CLAUDE.local.md\n", fstest.MapFS{"CLAUDE.local.md": file("Mine.\n")})})
		configured := runOnce(doctor.Input{FS: ignoring("CLAUDE.local.md\n", fstest.MapFS{"CLAUDE.local.md": file("Mine.\n"), ".claude/settings.json": file("{}")})})

		expectNoFindings(alone)
		Expect(findingsOf(configured, "doctor/missing-claude-md")).To(HaveLen(1))
	})

	DescribeTable("reads one at whatever link leads to it, as the harness does",
		func(tree fstest.MapFS, path string) {
			report := runOnce(doctor.Input{FS: ignoring(".claude\nCLAUDE.local.md\n", tree)})

			Expect(findingsOf(report, malformedImport)).To(HaveLen(1))
			Expect(findingsOf(report, malformedImport)[0].Path).To(Equal(path))
			Expect(report.Complete).To(BeTrue())
		},
		Entry("a link to a file", fstest.MapFS{"CLAUDE.local.md": link("docs/mine.md"), "docs/mine.md": file("@./gone.md\n")}, "CLAUDE.local.md"),
		Entry("a .claude that is a link to a folder", fstest.MapFS{".claude": link("tools/claude"), "tools/claude/CLAUDE.md": file("@./gone.md\n")}, ".claude/CLAUDE.md"),
		Entry("rules that are a link, in a folder that is one", fstest.MapFS{
			".claude": link("tools/claude"), "tools/claude/rules": link("../team"), "tools/team/r.md": file("@./gone.md\n"),
		}, ".claude/rules/r.md"),
		Entry("a package's link to the root's own", fstest.MapFS{"pkg/.claude": link("../tools/claude"), "tools/claude/rules/r.md": file("@./gone.md\n")}, "pkg/.claude/rules/r.md"),
	)

	DescribeTable("says what keeps the run from reading one, and is incomplete",
		func(tree fstest.MapFS, want doctor.Notice) {
			report := runOnce(doctor.Input{FS: ignoring(".claude\nCLAUDE.local.md\n", tree)})

			Expect(report.Notices).To(ContainElement(want))
			Expect(report.Complete).To(BeFalse())
		},
		Entry("a link out of the repository", fstest.MapFS{"CLAUDE.local.md": link("/home/me/notes.md")},
			notice(doctor.NoticeSymlinkOutsideRoot, "CLAUDE.local.md", true, doctor.NoticeDetail{Reason: doctor.ReasonAbsolute, HarnessLoads: true})),
		Entry("a link that leads nowhere", fstest.MapFS{".claude/rules": link("../gone")}, unresolved(".claude/rules", doctor.ReasonNotExist)),
		Entry("a file whose name is not UTF-8 among the rules", fstest.MapFS{".claude/rules/\xff.md": file("")}, nonUTF8Folder(".claude/rules")),
	)

	It("ends where links go round in circles", func() {
		report := runOnce(doctor.Input{FS: ignoring(".claude\n", fstest.MapFS{
			".claude/rules/r.md": file("@./gone.md\n"), ".claude/rules/again": link("."), ".claude/rules/up": link("../rules"), ".claude/rules/root": link("../.."),
		})})

		Expect(findingsOf(report, malformedImport)).To(HaveLen(1))
		Expect(report.Notices).To(ContainElements(cycle(".claude/rules/again"), cycle(".claude/rules/up"), cycle(".claude/rules/root")))
		Expect(report.Complete).To(BeTrue())
	})

	It("counts what it looks at against max_entries, and stops there", func() {
		tree := ignoring(".claude/\n", fstest.MapFS{".claude/CLAUDE.md": file("")})
		for i := range 20 {
			tree[fmt.Sprintf(".claude/rules/r%02d.md", i)] = file("@./gone.md\n")
		}

		report := runOnce(doctor.Input{FS: tree, Limits: doctor.Limits{MaxEntries: 10}})

		Expect(report.Notices).To(ContainElement(limitReached(".claude/rules", "max_entries", 10)))
		Expect(len(findingsOf(report, malformedImport))).To(BeNumerically("<", 10))
	})

	It("counts what it reaches through links against max_link_copies, however many ways they make", func() {
		tree := ignoring(".claude/\n", fstest.MapFS{})
		for i := range 12 {
			for j := range 12 {
				if i != j {
					tree[fmt.Sprintf(".claude/rules/d%02d/l%02d", i, j)] = link(fmt.Sprintf("../d%02d", j))
				}
			}
		}

		report := runOnce(doctor.Input{FS: tree, Limits: doctor.Limits{MaxLinkCopies: 100}})

		Expect(report.Notices).To(ContainElement(HaveField("Detail.Limit", "max_link_copies")))
	})

	It("goes no deeper than max_depth", func() {
		report := runOnce(doctor.Input{FS: ignoring(".claude/\n", fstest.MapFS{".claude/rules/a/b/r.md": file("@./gone.md\n")}), Limits: doctor.Limits{MaxDepth: 3}})

		expectNoFindings(report)
		Expect(report.Notices).To(ContainElement(limitReached(".claude/rules/a/b", "max_depth", 3)))
	})

	It("reads one that a caller's own matcher leaves out, too", func() {
		report := runOnce(doctor.Input{FS: fstest.MapFS{"CLAUDE.local.md": file("@./gone.md\n")}, Ignore: doctor.IgnoreInput{Matcher: ignoreAll{}}})

		Expect(findingsOf(report, malformedImport)).To(HaveLen(1))
	})

	It("reads each once, at a path that a link gives it as well as at its own", func() {
		fsys := newImportRecordingFS(ignoring("CLAUDE.local.md\n", fstest.MapFS{"pkg/CLAUDE.local.md": file("@./gone.md\n"), "alias": link("pkg"), "pkg/AGENTS.md": file("Hello.\n")}))

		report := runOnce(doctor.Input{FS: fsys})

		Expect(findingsOf(report, malformedImport)).To(HaveLen(1))
		Expect(findingsOf(report, malformedImport)[0].RelatedLocations).To(HaveLen(1))
		Expect(fsys.calls("open:pkg/CLAUDE.local.md")).To(Equal(1))
	})
})

// ignoreAll is a caller's matcher that leaves out everything.
type ignoreAll struct{}

func (ignoreAll) Ignored(string, bool) bool { return true }
