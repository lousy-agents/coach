package doctor_test

import (
	"context"
	"io/fs"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("doctor.Run over an FS that misbehaves below the root", func() {
	When("a listing holds an entry whose methods panic", func() {
		DescribeTable("returns an invalid-input error with a constant reason and no report, instead of panicking (AC-1.4)",
			func(entry oddEntry) {
				expectPanicRefused(doctor.Input{FS: extraEntriesFS{MapFS: treeOf("a.md"), extra: []fs.DirEntry{entry}}})
			},
			Entry("Name", oddEntry{panicName: true}),
			Entry("Type", oddEntry{name: "b.md", panicType: true}),
		)
	})

	When("a listing entry's name changes after the walk first reads it (review round 7, R7-M1)", func() {
		It("keeps the name it checked, so no path outside the tree reaches the report", func() {
			fsys := flippingNameFS{
				ReadLinkFS: fstest.MapFS{"ok.md": &fstest.MapFile{}, "AGENTS.md": &fstest.MapFile{}},
				at:         "ok.md", later: "../../home/someone/.claude/rules/x.md",
			}

			report := runListing(doctor.Input{FS: fsys})

			Expect(report.Facts.AgentFiles).To(Equal([]string{"AGENTS.md"}))
			Expect(report.Facts.Files).To(Equal([]string{"AGENTS.md", "ok.md"}))
			Expect(marshalled(report)).NotTo(ContainSubstring("home/someone"))
		})
	})

	When("a listing holds a nil entry", func() {
		It("names the directory in an unreadable-directory notice with reason invalid", func() {
			report := runListing(doctor.Input{FS: extraEntriesFS{MapFS: treeOf("a.md"), extra: []fs.DirEntry{nil}}})

			expectNotices(report, notice(doctor.NoticeUnreadableDirectory, ".", true, reason(doctor.ReasonInvalid)))
			Expect(report.Facts.Files).To(Equal([]string{"a.md"}))
		})
	})

	When("the FS panics looking at a link or opening an agent file", func() {
		DescribeTable("returns an invalid-input error with a constant reason and no report (AC-1.4)",
			func(op, at string) {
				tree := fstest.MapFS{"CLAUDE.md": &fstest.MapFile{}, "alias": link("zz/x.md"), "zz/x.md": &fstest.MapFile{}}

				expectPanicRefused(doctor.Input{FS: newHookedFS(tree, op, at, panicWith("index out of range"))})
			},
			Entry("Lstat of a path the walk has not listed yet", "lstat", "zz/x.md"),
			Entry("ReadLink", "readlink", "alias"),
			Entry("Open of an agent file", "open", "CLAUDE.md"),
		)
	})

	When("Lstat answers with no FileInfo and no error", func() {
		It("names the link in a symlink-unresolved notice with reason invalid", func() {
			tree := nilLstatFS{MapFS: fstest.MapFS{"alias": link("zz/x.md"), "zz/x.md": &fstest.MapFile{}}, at: "zz/x.md"}

			report := runListing(doctor.Input{FS: tree})

			Expect(report.Notices).To(ContainElement(unresolved("alias", doctor.ReasonInvalid)))
		})
	})

	When("the caller's context ends while the walk looks at a link", func() {
		DescribeTable("keeps what it found, and adds exactly one cancelled notice, last (AC-1.5)",
			func(op, at string) {
				ctx, cancel := context.WithCancel(context.Background())
				DeferCleanup(cancel)
				tree := fstest.MapFS{"a.md": &fstest.MapFile{}, "alias": link("zz/x.md"), "zz/x.md": &fstest.MapFile{}}

				report, err := doctor.Run(ctx, doctor.Input{FS: newHookedFS(tree, op, at, cancel), ListFiles: true})

				Expect(err).To(MatchError(context.Canceled))
				Expect(report.Facts.Files).To(Equal([]string{"a.md"}))
				expectNotices(report, notice(doctor.NoticeCancelled, ".", true, reason(doctor.ReasonCanceled)))
			},
			Entry("in Lstat", "lstat", "zz/x.md"),
			Entry("in ReadLink", "readlink", "alias"),
		)
	})

	When("a listing names one entry twice", func() {
		DescribeTable("refuses every copy of the name and names the directory in an unreadable-directory notice, whatever the order (DR-3, DR-8)",
			func(extra fs.DirEntry) {
				tree := fstest.MapFS{"x/CLAUDE.md": &fstest.MapFile{}, "a.md": &fstest.MapFile{}}

				listed := runListing(doctor.Input{FS: extraEntriesFS{MapFS: tree, extra: []fs.DirEntry{extra}}})
				reversed := runListing(doctor.Input{FS: reversedListingFS{tree}})
				extraFirst := runListing(doctor.Input{FS: extraEntriesFS{MapFS: tree, extra: []fs.DirEntry{extra}, first: true}})

				expectNotices(listed, notice(doctor.NoticeUnreadableDirectory, ".", true, reason(doctor.ReasonInvalid)))
				Expect(listed.Facts.Files).To(Equal([]string{"a.md"}))
				Expect(reportJSON(extraFirst)).To(Equal(reportJSON(listed)))
				Expect(reversed.Facts.Files).To(ContainElement("x/CLAUDE.md"))
			},
			Entry("with the same type", typedEntry{name: "x", mode: fs.ModeDir}),
			Entry("as a file where the other copy is a directory", typedEntry{name: "x"}),
		)
	})
})
