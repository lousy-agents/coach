package doctor_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/doctor"
	"github.com/lousy-agents/coach/pkg/doctor/osfs"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("What a scoped run says of what it was asked about and could not check (consensus round 32)", func() {
	const (
		malformed = "doctor/malformed-claude-import"
		shadowed  = "doctor/shadowed-claude-import"
		tooDeep   = "doctor/too-deep-claude-import"
	)
	tooLarge := func() *fstest.MapFile { return file("@gone.md\n" + strings.Repeat("x\n", 600_000)) }

	DescribeTable("a .gitmodules that cannot say whether a missing mention lies in a submodule", func(gitmodules *fstest.MapFile, path string, failing ...string) {
		tree := fstest.MapFS{path: file("Read @docs/gone.md\n"), ".gitmodules": gitmodules}
		fsys := refusing(tree, failing...)

		full, scoped := runOnce(doctor.Input{FS: fsys}), scopedTo(fsys, path)

		Expect(findingsAt(scoped, []string{path})).To(Equal(findingsAt(full, []string{path})))
		Expect(scoped.Complete).To(Equal(full.Complete))
	},
		Entry("a link to nothing, for a command", link("nope"), ".claude/commands/c.md"),
		Entry("a link to nothing, for a skill", link("nope"), ".claude/skills/s/SKILL.md"),
		Entry("a link out of the repository", link("../other"), ".claude/commands/c.md"),
		Entry("a link that goes in circles", link(".gitmodules"), ".claude/commands/c.md"),
		Entry("one that is too large", tooLarge(), ".claude/commands/c.md"),
		Entry("one that cannot be read", file("x"), ".claude/commands/c.md", "open:.gitmodules"),
		Entry("a folder", &fstest.MapFile{Mode: fs.ModeDir | 0o755}, ".claude/commands/c.md"),
	)

	It("a .gitmodules that it cannot look at", func() {
		tree := fstest.MapFS{".claude/commands/c.md": file("Read @docs/gone.md\n"), ".gitmodules": file("x")}

		Expect(scopedTo(refusing(tree, "lstat:.gitmodules"), ".claude/commands/c.md").Complete).To(BeFalse())
	})

	DescribeTable("a page that CLAUDE.md imports, as a full run does", func(page *fstest.MapFile, failing ...string) {
		fsys := refusing(fstest.MapFS{"CLAUDE.md": file("@docs/a.md\n"), "docs/a.md": page}, failing...)

		report := scopedTo(fsys, "docs/a.md")

		Expect(noticesAt(report, []string{"docs/a.md"})).To(Equal(noticesAt(runOnce(doctor.Input{FS: fsys}), []string{"docs/a.md"})))
		Expect(report.Complete).To(BeFalse())
	},
		Entry("one that cannot be read", file("@gone.md\n"), "open:docs/a.md"),
		Entry("one that is too large", tooLarge()),
	)

	DescribeTable("a page that no file it read imports", func(page *fstest.MapFile, failing ...string) {
		report := scopedTo(refusing(fstest.MapFS{"docs/a.md": page, "docs/ok.md": file("")}, failing...), "docs/a.md")

		Expect(report.Scope.FullScanAdvised).To(BeTrue())
		Expect(report.Notices).To(ContainElement(And(HaveField("Path", "docs/a.md"), HaveField("Detail.RuleIDs", ContainElements(malformed, shadowed, tooDeep)))))
	},
		Entry("one that cannot be read", file("@gone.md\n"), "open:docs/a.md"),
		Entry("one that is too large", tooLarge()),
		Entry("one with more imports than are read of one file", file(strings.Repeat("@ok.md\n", 300)+"@gone.md\n")),
	)

	DescribeTable("the settings, when they are named", func(settings string) {
		tree := fstest.MapFS{"CLAUDE.md": file(""), ".claude/settings.json": file(settings)}

		report := scopedTo(tree, ".claude/settings.json")

		Expect(report.Notices).To(Equal(runOnce(doctor.Input{FS: tree}).Notices))
	},
		Entry("a pattern that cannot be applied", `{"claudeMdExcludes":["**/!(a|b)/CLAUDE.md"]}`),
		Entry("settings that are fine", `{}`),
	)

	It("settings that it cannot read, where an import depends on them", func() {
		fsys := refusing(fstest.MapFS{"CLAUDE.md": file("@gone.md\n"), ".claude/settings.json": file("{}")}, "open:.claude/settings.json")

		report := scopedTo(fsys, "CLAUDE.md")

		Expect(report.Notices).To(Equal(runOnce(doctor.Input{FS: fsys}).Notices))
		Expect(report.Complete).To(BeFalse())
	})

	Describe("a folder for the repository that is not there", func() {
		It("is incomplete, as a full run is", func() {
			report := scopedTo(os.DirFS(filepath.Join(GinkgoT().TempDir(), "none")), "CLAUDE.md")

			expectNotices(report, notice(doctor.NoticeUnreadableDirectory, ".", true, reason(doctor.ReasonNotExist)))
		})

		It("is refused where the file system calls its root invalid", func() {
			_, err := doctor.Run(GinkgoT().Context(), doctor.Input{FS: (*osfs.FS)(nil), Paths: []string{"CLAUDE.md"}})

			Expect(err).To(MatchError(doctor.ErrInvalidInput))
		})
	})

	It("a path where nothing is: files that it did not read may name what was there (consensus round 33, Q3)", func() {
		deleted := overlay(fstest.MapFS{"CLAUDE.md": file("@docs/api.md\n"), "docs/api.md": file("")}, nil, []string{"docs/api.md"})

		report := scopedTo(deleted, "docs/api.md")

		expectNotices(report, notChecked("docs/api.md", false, "not_exist"))
		Expect(report.Complete).To(BeTrue())
		Expect(report.Scope.FullScanAdvised).To(BeTrue())
		Expect(scopedTo(deleted, "node_modules/x.md").Scope.FullScanAdvised).To(BeTrue())
		Expect(scopedTo(fstest.MapFS{"node_modules/x.md": file("")}, "node_modules/x.md").Scope.FullScanAdvised).To(BeFalse())
	})

	It("a path where nothing is, before one that doctor skips", func() {
		report := scopedTo(fstest.MapFS{"node_modules/x.md": file("")}, "gone.md", "node_modules/x.md")

		expectNotices(report, notChecked("gone.md", false, "not_exist"), notChecked("node_modules/x.md", false, "skipped"))
		Expect(report.Scope.FullScanAdvised).To(BeTrue())
	})

	DescribeTable("a lookup that is refused", func(tree fstest.MapFS, failing, path string, at string) {
		report := scopedTo(refusing(tree, failing), path)

		Expect(report.Complete).To(BeFalse())
		Expect(report.Notices).To(ContainElement(And(HaveField("Path", at), HaveField("Incomplete", true), HaveField("Detail.Reason", doctor.ReasonPermission))))
	},
		Entry("of a file that git ignores", fstest.MapFS{".gitignore": gitignore("out/\n"), "CLAUDE.md": file("@out/a.md\n"), "out/a.md": file("x")}, "lstat:out/a.md", "out/a.md", "out/a.md"),
		Entry("of a file in a folder that doctor skips", fstest.MapFS{"CLAUDE.md": file("@node_modules/a.md\n"), "node_modules/a.md": file("x")}, "lstat:node_modules/a.md", "node_modules/a.md", "node_modules/a.md"),
		Entry("of a file below a link that leads back up", fstest.MapFS{".claude/skills/me": link("../.."), "docs/x.md": file("x")}, "lstat:docs/x.md", ".claude/skills/me/docs/x.md", "docs/x.md"),
		Entry("of a place where a link to the file may be", fstest.MapFS{"CLAUDE.md": link("docs/x.md"), "docs/x.md": file("@gone.md\n")}, "lstat:CLAUDE.md", "docs/x.md", "CLAUDE.md"),
		Entry("of a folder where one may be", fstest.MapFS{".claude/rules": link("../rules"), "rules/x.md": file("---\npaths: 3\n---\n")}, "readlink:.claude/rules", "rules/x.md", ".claude/rules"),
	)

	DescribeTable("a path that git ignores", func(path string, want doctor.Notice) {
		tree := fstest.MapFS{".gitignore": gitignore("ig/\n"), "ig/a.md": file("x")}

		expectNotices(scopedTo(tree, path), want)
	},
		Entry("a folder", "ig", notChecked("ig", true, "not_regular")),
		Entry("a file that is not there", "ig/none.md", notChecked("ig/none.md", false, "not_exist")),
	)

	It("checks a file below a folder that doctor skips by name where an import leads to it", func() {
		tree := fstest.MapFS{"CLAUDE.md": file("@node_modules/p/x.md\n"), "node_modules/p/x.md": file("@gone.md\n")}

		Expect(foundIn(scopedTo(tree, "node_modules/p/x.md"))).To(Equal([]foundAt{{malformed, "node_modules/p/x.md", "gone.md"}}))
	})
})
