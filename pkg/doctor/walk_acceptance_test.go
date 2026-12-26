package doctor_test

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/doctor"
	"github.com/lousy-agents/coach/pkg/doctor/osfs"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// cleanTreeFiles hold no agent file, so no check applies to any of them.
var cleanTreeFiles = []string{"README.md", "docs/guide.md", "src/main.go"}

// writeTree writes an empty file at each path below a new temporary folder named root and returns that folder.
func writeTree(root string, paths ...string) string {
	dir := filepath.Join(GinkgoT().TempDir(), root)
	for _, p := range paths {
		full := filepath.Join(dir, filepath.FromSlash(p))
		Expect(os.MkdirAll(filepath.Dir(full), 0o755)).To(Succeed())
		Expect(os.WriteFile(full, nil, 0o644)).To(Succeed())
	}
	return dir
}

func dirFS(paths ...string) fs.FS { return os.DirFS(writeTree("repo", paths...)) }

func rootFS(paths ...string) fs.FS {
	root, err := os.OpenRoot(writeTree("repo", paths...))
	Expect(err).NotTo(HaveOccurred())
	DeferCleanup(root.Close)
	return root.FS()
}

func osfsAt(dir string) fs.FS {
	fsys, err := osfs.Open(dir)
	Expect(err).NotTo(HaveOccurred())
	DeferCleanup(fsys.Close)
	return fsys
}

func mapFS(paths ...string) fs.FS { return treeOf(paths...) }

var _ = Describe("doctor.Run's walk", func() {
	When("the tree holds no agent file, no unreadable path and no limit is reached", func() {
		DescribeTable("returns a complete report listing every file in UTF-8 byte order (AC-3.7, DR-3)",
			func(build func(...string) fs.FS) {
				report := runListing(doctor.Input{FS: build(cleanTreeFiles...)})

				Expect(report.Complete).To(BeTrue())
				Expect(report.IncompleteCauses).To(BeEmpty())
				expectNotices(report)
				Expect(report.Facts.Files).To(Equal(cleanTreeFiles))
			},
			Entry("fstest.MapFS", mapFS),
			Entry("os.DirFS", dirFS),
			Entry("os.Root.FS", rootFS),
		)
	})

	When("the walk admits an agent file, which no check in this version reads yet", func() {
		It("marks that file with a check-failed notice, so the report never reads as all clear (DR-8)", func() {
			report := runListing(doctor.Input{FS: treeOf("GEMINI.md", "docs/README.md")})

			Expect(report.Complete).To(BeFalse())
			expectNotices(report, notChecked("GEMINI.md"))
			Expect(report.IncompleteCauses).To(Equal([]doctor.IncompleteCause{{Code: doctor.NoticeCheckFailed, Count: 1}}))
		})

		DescribeTable("treats a file as an agent file exactly when the spec's catalog or harnesses claim it",
			func(path string, agentFile bool) {
				report := runListing(doctor.Input{FS: treeOf(path)})

				Expect(report.Complete).To(Equal(!agentFile || claudeMemoryFile(path) || path == "packages/a/AGENTS.md"), "the import checks read what Claude Code loads")
				Expect(report.Facts.Files).To(Equal([]string{path}))
			},
			Entry("a root CLAUDE.md", "CLAUDE.md", true),
			Entry("a nested AGENTS.md", "packages/a/AGENTS.md", true),
			Entry("a nested lower-case agents.md, a nested instruction name", "packages/a/agents.md", true),
			Entry("a Copilot scoped instruction file", ".github/instructions/a.instructions.md", true),
			Entry("a Claude settings file", ".claude/settings.json", true),
			Entry("a skill", ".github/skills/x/SKILL.md", true),
			Entry("a subdirectory's own Claude rules file", "packages/a/.claude/rules/team.md", true),
			Entry("a Claude memory file in a suffix-restricted directory", ".github/instructions/CLAUDE.md", true),
			Entry("a README in a suffix-restricted directory, which no harness loads", ".github/instructions/README.md", false),
			Entry("an ordinary document", "docs/README.md", false),
			Entry("a name that only contains an agent file's name", "docs/MY-CLAUDE.md", false),
		)
	})

	When("the tree holds a named pipe, socket, device or other irregular file", func() {
		DescribeTable("never opens it, and names it in a special-file notice with its kind, which leaves the run complete (DR-8)",
			func(mode fs.FileMode, kind doctor.NoticeReason) {
				recorded := &recordingFS{tree: fstest.MapFS{"README.md": &fstest.MapFile{}, "run/special": {Mode: mode}}}

				report := runListing(doctor.Input{FS: recorded})

				expectNotices(report, notice(doctor.NoticeSpecialFile, "run/special", false, reason(kind)))
				Expect(report.Facts.Files).To(Equal([]string{"README.md"}))
				Expect(report.Complete).To(BeTrue())
				Expect(recorded.opened()).To(BeEmpty())
			},
			Entry("a named pipe", fs.ModeNamedPipe, doctor.ReasonNamedPipe),
			Entry("a socket", fs.ModeSocket, doctor.ReasonSocket),
			Entry("a block device", fs.ModeDevice, doctor.ReasonDevice),
			Entry("a character device", fs.ModeDevice|fs.ModeCharDevice, doctor.ReasonDevice),
			Entry("an irregular file", fs.ModeIrregular, doctor.ReasonIrregular),
		)

		It("marks an agent file's path that holds one unreadable-file with reason not_regular, without opening it", func() {
			recorded := &recordingFS{tree: fstest.MapFS{"CLAUDE.md": {Mode: fs.ModeNamedPipe}}}

			report := runListing(doctor.Input{FS: recorded})

			expectNotices(report, notice(doctor.NoticeUnreadableFile, "CLAUDE.md", true, reason(doctor.ReasonNotRegular)))
			Expect(report.Complete).To(BeFalse())
			Expect(recorded.opened()).To(BeEmpty())
		})
	})

	When("the caller does not ask for the list of files", func() {
		It("reports the agent files and how many files the walk admitted, and leaves files out of the JSON", func() {
			report := runOnce(doctor.Input{FS: treeOf("README.md", "src/main.go", "CLAUDE.md", ".github/copilot-instructions.md")})

			Expect(report.Facts.AgentFiles).To(Equal([]string{".github/copilot-instructions.md", "CLAUDE.md"}))
			Expect(report.Facts.FileCount).To(Equal(4))
			Expect(report.Facts.Files).To(BeNil())
			Expect(string(reportJSON(report))).NotTo(ContainSubstring(`"files"`))
		})
	})

	When("the caller asks for the list of files", func() {
		It("lists every admitted file, counts the same files, and lists the agent files among them", func() {
			report := runListing(doctor.Input{FS: fstest.MapFS{
				"README.md": &fstest.MapFile{}, "CLAUDE.md": &fstest.MapFile{}, "AGENTS.md": link("CLAUDE.md"),
			}})

			Expect(report.Facts.Files).To(Equal([]string{"AGENTS.md", "CLAUDE.md", "README.md"}))
			Expect(report.Facts.FileCount).To(Equal(len(report.Facts.Files)))
			Expect(report.Facts.Files).To(ContainElements(report.Facts.AgentFiles))
			Expect(report.Facts.AgentFiles).To(Equal([]string{"AGENTS.md", "CLAUDE.md"}))
		})

		It("writes files as an empty list when the walk admitted none, so asked and empty reads apart from not asked", func() {
			report := runListing(doctor.Input{FS: fstest.MapFS{}})

			Expect(string(reportJSON(report))).To(ContainSubstring(`"files":[]`))
		})
	})

	When("the FS lists directories in another order", func() {
		It("returns a byte-identical report, with files in UTF-8 byte order, not walk or UTF-16 order (DR-3, AC-2.6)", func() {
			tree := treeOf("a-c", "a/b", "\uff41.md", "\U0001F600.md")

			sorted := runListing(doctor.Input{FS: tree})
			reversed := runListing(doctor.Input{FS: reversedListingFS{tree}})

			Expect(sorted.Facts.Files).To(Equal([]string{"a-c", "a/b", "\uff41.md", "\U0001F600.md"}))
			Expect(reportJSON(reversed)).To(Equal(reportJSON(sorted)))
		})
	})

	When("a name carries bytes another system would normalize or split", func() {
		It("reports each path exactly as the FS named it, '/'-separated, with no './' and no normalization (AC-5.1, DR-4, DR-5)", func() {
			nfd := "docs/Cafe\u0301.md"
			backslash := `docs\a.md`

			report := runListing(doctor.Input{FS: treeOf(nfd, backslash)})

			Expect(report.Facts.Files).To(Equal([]string{nfd, backslash}))
		})
	})

	When("the tree holds directories the spec skips", func() {
		It("leaves out every skipped directory at any depth, and tests/fixtures only below a directory named tests (DR-6)", func() {
			tree := treeOf("node_modules/x.md", "packages/p/node_modules/x.md", ".git/HEAD", "dist/x.md",
				"__fixtures__/x.md", "testdata/x.md", "tests/fixtures/x.md", "tests/a.md", "src/fixtures/x.md",
				"fixtures/x.md")

			report := runListing(doctor.Input{FS: tree})

			Expect(report.Facts.Files).To(Equal([]string{"fixtures/x.md", "src/fixtures/x.md", "tests/a.md"}))
			Expect(report.Complete).To(BeTrue())
		})
	})

	When("the scan root itself is a directory named tests", func() {
		It("still walks its fixtures child, because skip rules look only inside the tree (AC-5.4, DR-6)", func() {
			root := writeTree("tests", "fixtures/notes.md", "tests/fixtures/skipped.md")

			report := runListing(doctor.Input{FS: osfsAt(root)})

			Expect(report.Facts.Files).To(Equal([]string{"fixtures/notes.md"}))
		})
	})

	When("a directory below the root cannot be listed", func() {
		DescribeTable("names it in an unreadable-directory notice with a fixed reason, and walks the rest (AC-3.1)",
			func(cause error, want doctor.NoticeReason) {
				tree := treeOf("a/x.md", "docs/guide.md", "z.md")

				report := runListing(doctor.Input{FS: failingPathsFS{tree: tree, failing: map[string]error{"docs": cause}}})

				expectNotices(report, notice(doctor.NoticeUnreadableDirectory, "docs", true, reason(want)))
				Expect(report.Facts.Files).To(Equal([]string{"a/x.md", "z.md"}))
				Expect(report.Complete).To(BeFalse())
			},
			Entry("permission denied", fs.ErrPermission, doctor.ReasonPermission),
			Entry("gone since it was listed", fs.ErrNotExist, doctor.ReasonNotExist),
			Entry("invalid", fs.ErrInvalid, doctor.ReasonInvalid),
		)
	})

	When("an agent file cannot be opened", func() {
		It("names it in an unreadable-file notice in place of the check-failed one (AC-3.1)", func() {
			tree := treeOf("CLAUDE.md", "docs/guide.md")

			report := runListing(doctor.Input{FS: failingPathsFS{tree: tree, failing: map[string]error{
				"CLAUDE.md": fs.ErrPermission, "docs/guide.md": fs.ErrPermission,
			}}})

			expectNotices(report, notice(doctor.NoticeUnreadableFile, "CLAUDE.md", true, reason(doctor.ReasonPermission)))
			Expect(report.Facts.Files).To(Equal([]string{"CLAUDE.md", "docs/guide.md"}))
		})
	})

	When("the FS lists a name that is not one path segment", func() {
		DescribeTable("walks every well-formed name once, and names the directory in an unreadable-directory notice with reason invalid",
			func(extra namedEntry, want []doctor.Notice) {
				report := runListing(doctor.Input{FS: extraEntriesFS{MapFS: treeOf("a.md"), extra: []fs.DirEntry{extra}}})

				Expect(report.Facts.Files).To(Equal([]string{"a.md"}))
				expectNotices(report, want...)
			},
			Entry("a name holding a separator", namedEntry("docs/a.md"), []doctor.Notice{notice(doctor.NoticeUnreadableDirectory, ".", true, reason(doctor.ReasonInvalid))}),
			Entry("the parent directory's name", namedEntry(".."), []doctor.Notice{notice(doctor.NoticeUnreadableDirectory, ".", true, reason(doctor.ReasonInvalid))}),
			Entry("an empty name", namedEntry(""), []doctor.Notice{notice(doctor.NoticeUnreadableDirectory, ".", true, reason(doctor.ReasonInvalid))}),
			Entry("the directory's own name", namedEntry("."), []doctor.Notice{notice(doctor.NoticeUnreadableDirectory, ".", true, reason(doctor.ReasonInvalid))}),
		)
	})

	When("the caller's context ends while the run opens agent files", func() {
		It("keeps the notices of the files it checked before, and adds the cancelled notice (AC-1.5, DR-13)", func() {
			ctx, cancel := context.WithCancel(context.Background())
			DeferCleanup(cancel)
			tree := cancellingOpenFS{MapFS: treeOf(".claude/commands/x.md", "CLAUDE.md", "GEMINI.md"), at: "GEMINI.md", cancel: cancel}

			report, err := doctor.Run(ctx, doctor.Input{FS: tree, ListFiles: true})

			Expect(err).To(MatchError(context.Canceled))
			Expect(report.Facts.Files).To(Equal([]string{".claude/commands/x.md", "CLAUDE.md", "GEMINI.md"}))
			expectNotices(report, notChecked(".claude/commands/x.md"), notice(doctor.NoticeCancelled, ".", true, reason(doctor.ReasonCanceled)))
		})
	})

	When("the caller's FS panics listing a directory below the root", func() {
		It("returns an invalid-input error with a constant reason and no report, instead of panicking (AC-1.4)", func() {
			expectPanicRefused(doctor.Input{FS: panickingBelowRootFS{MapFS: treeOf("a/x.md", "b/y.md"), at: "b"}})
		})
	})

	When("the caller's context ends while the walk lists a directory below the root", func() {
		It("returns the report built so far, with a cancelled notice and no check of files it did not finish, and ctx.Err() (AC-1.5, DR-13)", func() {
			ctx, cancel := context.WithCancel(context.Background())
			DeferCleanup(cancel)
			tree := cancellingAtFS{MapFS: treeOf("a/CLAUDE.md", "b/y.md", "c/z.md"), at: "b", cancel: cancel}

			report, err := doctor.Run(ctx, doctor.Input{FS: tree, ListFiles: true})

			Expect(err).To(MatchError(context.Canceled))
			Expect(report.Facts.Files).To(Equal([]string{"a/CLAUDE.md"}))
			expectNotices(report, notice(doctor.NoticeCancelled, ".", true, reason(doctor.ReasonCanceled)))
			Expect(report.Complete).To(BeFalse())
		})
	})

	When("the same tree is walked as fstest.MapFS and through osfs", func() {
		It("returns byte-identical reports", func() {
			paths := append([]string{"CLAUDE.md", ".github/instructions/a.instructions.md"}, cleanTreeFiles...)

			fromMap := runListing(doctor.Input{FS: fstest.MapFS(treeOf(paths...))})
			fromDisk := runListing(doctor.Input{FS: osfsAt(writeTree("repo", paths...))})

			Expect(reportJSON(fromDisk)).To(Equal(reportJSON(fromMap)))
		})
	})
})
