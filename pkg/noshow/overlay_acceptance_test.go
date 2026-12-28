package noshow_test

import (
	"errors"
	"io/fs"
	"maps"
	"slices"
	"strconv"
	"strings"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/noshow"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// readingFails reports the error of reading name, and nothing of what it held.
func readingFails(fsys fs.FS, name string) error {
	_, err := fs.ReadFile(fsys, name)
	return err
}

func overlay(base fs.FS, contents map[string][]byte, deleted []string) fs.FS {
	edited, err := noshow.Overlay(base, contents, deleted)
	Expect(err).NotTo(HaveOccurred())
	return edited
}

func contentAt(fsys fs.FS, name string) string {
	content, err := fs.ReadFile(fsys, name)
	Expect(err).NotTo(HaveOccurred())
	return string(content)
}

func namesIn(fsys fs.FS, dir string) []string {
	entries, err := fs.ReadDir(fsys, dir)
	Expect(err).NotTo(HaveOccurred())
	names := []string{}
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	return names
}

// neverRead fails the spec when anything reads it.
type neverRead struct{}

func (neverRead) Open(name string) (fs.File, error) {
	Fail("read " + name)
	return nil, fs.ErrInvalid
}

// nilEntryFS lists a nil entry first and last in each folder.
type nilEntryFS struct{ fstest.MapFS }

func (n nilEntryFS) ReadDir(name string) ([]fs.DirEntry, error) {
	entries, err := n.MapFS.ReadDir(name)
	return append(append([]fs.DirEntry{nil}, entries...), nil), err
}

// linksInARow holds start.md, the first of count links that lead one to the next, and end.md, where the last leads.
func linksInARow(count int) fstest.MapFS {
	tree := fstest.MapFS{"start.md": link("1.md"), "end.md": file("end")}
	for i := 1; i < count; i++ {
		tree[strconv.Itoa(i)+".md"] = link(strconv.Itoa(i+1) + ".md")
	}
	tree[strconv.Itoa(count-1)+".md"] = link("end.md")
	return tree
}

// These give a file system one optional interface each.
type (
	statPart struct{ tree fstest.MapFS }
	listPart struct{ tree fstest.MapFS }
	linkPart struct{ tree fstest.MapFS }
)

func (p statPart) Stat(name string) (fs.FileInfo, error)      { return p.tree.Stat(name) }
func (p listPart) ReadDir(name string) ([]fs.DirEntry, error) { return p.tree.ReadDir(name) }
func (p linkPart) ReadLink(name string) (string, error)       { return p.tree.ReadLink(name) }
func (p linkPart) Lstat(name string) (fs.FileInfo, error)     { return p.tree.Lstat(name) }

var _ = Describe("An overlay of pending edits (AC-11.4, DR-22)", func() {
	base := func() fstest.MapFS {
		return fstest.MapFS{"CLAUDE.md": file("old"), "docs/a.md": file("a"), "docs/deep/b.md": file("b"), "empty": {Mode: fs.ModeDir | 0o755}}
	}

	It("shows an edited file with its new content, and every other as it is", func() {
		edited := overlay(base(), map[string][]byte{"CLAUDE.md": []byte("new")}, nil)

		Expect(contentAt(edited, "CLAUDE.md")).To(Equal("new"))
		Expect(contentAt(edited, "docs/a.md")).To(Equal("a"))
	})

	It("shows a new file, in its folder's listing and in folders that are new too", func() {
		edited := overlay(base(), map[string][]byte{"docs/c.md": nil, "new/deep/d.md": []byte("d")}, nil)

		Expect(contentAt(edited, "docs/c.md")).To(BeEmpty())
		Expect(contentAt(edited, "new/deep/d.md")).To(Equal("d"))
		Expect(namesIn(edited, "docs")).To(Equal([]string{"a.md", "c.md", "deep"}))
		Expect(namesIn(edited, ".")).To(Equal([]string{"CLAUDE.md", "docs", "empty", "new"}))
		Expect(namesIn(edited, "new")).To(Equal([]string{"deep"}))
	})

	It("shows a deleted file, or folder with all it holds, as not there", func() {
		edited := overlay(base(), nil, []string{"CLAUDE.md", "docs/deep"})

		Expect(readingFails(edited, "CLAUDE.md")).To(MatchError(fs.ErrNotExist))
		Expect(readingFails(edited, "docs/deep/b.md")).To(MatchError(fs.ErrNotExist))
		Expect(namesIn(edited, ".")).To(Equal([]string{"docs", "empty"}))
		Expect(namesIn(edited, "docs")).To(Equal([]string{"a.md"}))
	})

	It("shows a file that is both deleted and given content as the new file, also in a deleted folder", func() {
		edited := overlay(base(), map[string][]byte{"docs/deep/n.md": []byte("n")}, []string{"docs"})

		Expect(contentAt(edited, "docs/deep/n.md")).To(Equal("n"))
		Expect(namesIn(edited, "docs/deep")).To(Equal([]string{"n.md"}))
		Expect(readingFails(edited, "docs/a.md")).To(MatchError(fs.ErrNotExist))
	})

	It("changes nothing in the file system it is given, and nothing the caller changes later reaches it", func() {
		tree, contents, deleted := base(), map[string][]byte{"CLAUDE.md": []byte("new")}, []string{"docs"}
		edited := overlay(tree, contents, deleted)
		contents["other.md"], contents["CLAUDE.md"] = nil, []byte("newer")
		deleted[0] = "empty"

		Expect(contentAt(edited, "CLAUDE.md")).To(Equal("new"))
		Expect(namesIn(edited, ".")).To(Equal([]string{"CLAUDE.md", "empty"}))
		Expect(readingFails(edited, "other.md")).To(MatchError(fs.ErrNotExist))
		Expect(tree).To(Equal(base()))
	})

	It("meets the contract of fs.FS", func() {
		edited := overlay(base(), map[string][]byte{"CLAUDE.md": []byte("new"), "n/x.md": []byte("x")}, []string{"docs/deep"})

		Expect(fstest.TestFS(edited, "CLAUDE.md", "docs/a.md", "n/x.md", "empty")).To(Succeed())
	})

	It("can be laid over another overlay", func() {
		first := overlay(base(), map[string][]byte{"n.md": []byte("1"), "o.md": []byte("1")}, nil)
		second := overlay(first, map[string][]byte{"n.md": []byte("2")}, []string{"o.md"})

		Expect(contentAt(second, "n.md")).To(Equal("2"))
		Expect(readingFails(second, "o.md")).To(MatchError(fs.ErrNotExist))
	})

	When("the repository holds symbolic links", func() {
		linked := func() fstest.MapFS {
			return fstest.MapFS{
				"AGENTS.md": file("old"), "CLAUDE.md": link("AGENTS.md"), "out.md": link("../../elsewhere.md"), "gone.md": link("later.md"),
				".agents/skills/x/SKILL.md": file("old"), ".claude/skills": link("../.agents/skills"),
			}
		}

		It("writes through a link, as an editor does, so that every path to the file shows the edit", func() {
			edited := overlay(linked(), map[string][]byte{"CLAUDE.md": []byte("new"), ".claude/skills/x/SKILL.md": []byte("skill"), "gone.md": []byte("made")}, nil)

			Expect(contentAt(edited, "AGENTS.md")).To(Equal("new"))
			Expect(contentAt(edited, "CLAUDE.md")).To(Equal("new"))
			Expect(contentAt(edited, ".agents/skills/x/SKILL.md")).To(Equal("skill"))
			Expect(contentAt(edited, "later.md")).To(Equal("made"))
			Expect(fs.ReadLink(edited, "CLAUDE.md")).To(Equal("AGENTS.md"))
		})

		It("describes a file by the name it was asked for", func() {
			edited := overlay(linked(), map[string][]byte{"later.md": []byte("made")}, nil)

			for _, name := range []string{"CLAUDE.md", "gone.md", "AGENTS.md"} {
				info, err := fs.Stat(edited, name)
				Expect(err).NotTo(HaveOccurred())
				Expect([]any{info.Name(), info.Mode().IsRegular()}).To(Equal([]any{name, true}))
			}
		})

		DescribeTable("leaves an edit out where its link leads nowhere in the repository", func(tree fstest.MapFS) {
			edited := overlay(tree, map[string][]byte{"start.md": []byte("new")}, nil)

			for _, name := range append(slices.Collect(maps.Keys(tree)), ".") {
				Expect(seenAt(edited, name)).To(Equal(seenAt(tree, name)), name)
			}
			report := runOnce(noshow.Input{FS: edited})
			Expect(report.Inputs.Overlay).To(BeTrue())
		},
			Entry("to an absolute path", fstest.MapFS{"start.md": link("/a.md"), "a.md": file("a")}),
			Entry("with no text", fstest.MapFS{"start.md": link("")}),
			Entry("above the root", fstest.MapFS{"start.md": link("..")}),
			Entry("above the root and back", fstest.MapFS{"start.md": link("../repo/a.md"), "a.md": file("a")}),
			Entry("through more links than one path may take", linksInARow(41)),
		)

		It("writes through as many links as one path may take", func() {
			Expect(contentAt(overlay(linksInARow(40), map[string][]byte{"start.md": []byte("new")}, nil), "end.md")).To(Equal("new"))
		})

		It("deletes the link itself, not the file it leads to", func() {
			edited := overlay(linked(), nil, []string{"CLAUDE.md"})

			Expect(readingFails(edited, "CLAUDE.md")).To(MatchError(fs.ErrNotExist))
			Expect(contentAt(edited, "AGENTS.md")).To(Equal("old"))
		})

		It("puts a file in the place of a link that is deleted too", func() {
			edited := overlay(linked(), map[string][]byte{"CLAUDE.md": []byte("own")}, []string{"CLAUDE.md"})

			Expect(contentAt(edited, "CLAUDE.md")).To(Equal("own"))
			Expect(contentAt(edited, "AGENTS.md")).To(Equal("old"))
		})

		It("keeps a link out of the repository, where the edit changes nothing inside", func() {
			edited := overlay(linked(), map[string][]byte{"out.md": []byte("new")}, nil)

			Expect(fs.ReadLink(edited, "out.md")).To(Equal("../../elsewhere.md"))
		})

		It("offers no links where the file system it is given has none", func() {
			_, canReadLinks := overlay(linklessFS{fsys: base()}, nil, nil).(fs.ReadLinkFS)

			Expect(canReadLinks).To(BeFalse())
		})
	})

	DescribeTable("is refused at once for a path that no edit can have, which the error names", func(contents map[string][]byte, deleted []string, named string) {
		edited, err := noshow.Overlay(neverRead{}, contents, deleted)

		Expect(edited).To(BeNil())
		Expect(err).To(MatchError(noshow.ErrInvalidInput))
		Expect(err.Error()).To(ContainSubstring(named))
	},
		Entry("content at an absolute path", map[string][]byte{"/CLAUDE.md": nil}, nil, `"/CLAUDE.md"`),
		Entry("content at a path that is not clean", map[string][]byte{"./CLAUDE.md": nil}, nil, `"./CLAUDE.md"`),
		Entry("content at the root", map[string][]byte{".": nil}, nil, `"."`),
		Entry("content below other content", map[string][]byte{"n": nil, "n/deep/x.md": nil}, nil, `"n/deep/x.md"`),
		Entry("a deleted path above the root", nil, []string{"../x"}, `"../x"`),
		Entry("the root deleted", nil, []string{"."}, `"."`),
	)

	It("is refused over no file system", func() {
		_, err := noshow.Overlay(nil, nil, nil)

		Expect(err).To(MatchError(noshow.ErrInvalidInput))
	})

	DescribeTable("passes on the failure of the file system below it, at that path alone", func(op, failing string) {
		tree := failingPathsFS{tree: base(), failing: map[string]error{op + ":" + failing: fs.ErrPermission}}

		edited := overlay(tree, map[string][]byte{"docs/new.md": []byte("n")}, nil)

		refused := slices.DeleteFunc([]string{"docs", "CLAUDE.md", "empty", "docs/new.md", "docs/a.md"}, func(name string) bool {
			return !strings.Contains(seenAt(edited, name), "refused")
		})
		Expect(refused).To(Equal([]string{failing}))
	},
		Entry("to open a file", "open", "CLAUDE.md"),
		Entry("to look at one", "lstat", "CLAUDE.md"),
		Entry("to list a folder that an edit adds to", "readdir", "docs"),
	)

	It("keeps an entry that a broken listing has no name for, so that a run hears of it", func() {
		edited := overlay(nilEntryFS{MapFS: base()}, map[string][]byte{"docs/new.md": nil}, []string{"docs/a.md"})

		entries, err := fs.ReadDir(edited, "docs")

		Expect(err).NotTo(HaveOccurred())
		Expect(entries).To(ContainElement(BeNil()))
		Expect(entries).To(HaveLen(4))
	})

	It("lists all that is left of an open folder when asked for no number of entries", func() {
		folder, err := overlay(base(), map[string][]byte{"docs/new.md": nil}, nil).Open("docs")
		Expect(err).NotTo(HaveOccurred())

		Expect(folder.(fs.ReadDirFile).ReadDir(1)).To(HaveLen(1))
		Expect(folder.(fs.ReadDirFile).ReadDir(0)).To(HaveLen(2))
	})

	It("names the path in what it says of one that an edit deletes", func() {
		_, err := fs.Stat(overlay(base(), nil, []string{"docs"}), "docs/a.md")

		Expect(err).To(Equal(&fs.PathError{Op: "stat", Path: "docs/a.md", Err: fs.ErrNotExist}))
	})

	It("does not list a file", func() {
		_, err := fs.ReadDir(overlay(base(), map[string][]byte{"n.md": nil}, nil), "n.md")

		Expect(err).To(MatchError(fs.ErrInvalid))
	})

	DescribeTable("fails at the one path of an edit that the repository has no place for, and Run refuses it by that path",
		func(tree fstest.MapFS, contents map[string][]byte, at string) {
			edited := overlay(tree, contents, nil)

			var pathError *fs.PathError
			Expect(errors.As(readingFails(edited, at), &pathError)).To(BeTrue())
			Expect(pathError.Path).To(Equal(at))
			Expect(pathError).To(MatchError(fs.ErrInvalid))
			Expect(contentAt(edited, "docs/a.md")).To(Equal("a"))
			links := edited.(fs.ReadLinkFS)
			_, statErr := fs.Stat(edited, at)
			_, listErr := fs.ReadDir(edited, at)
			_, lstatErr := links.Lstat(at)
			_, linkErr := links.ReadLink(at)
			Expect([]error{statErr, listErr, lstatErr, linkErr}).To(HaveEach(MatchError(fs.ErrInvalid)))
			report, err := noshow.Run(GinkgoT().Context(), noshow.Input{FS: edited})
			Expect(err).To(MatchError(noshow.ErrInvalidInput))
			Expect(err.Error()).To(Equal(`noshow: invalid input: the Overlay's edit at "` + at + `" cannot be made: a folder is there, or a file is above it, or another edit gives the same file other content`))
			Expect(report).To(Equal(noshow.Report{}))
		},
		Entry("content where a folder is", base(), map[string][]byte{"docs": nil}, "docs"),
		Entry("content below a file", base(), map[string][]byte{"CLAUDE.md/x.md": nil}, "CLAUDE.md/x.md"),
		Entry("two edits of one file, one through a link", fstest.MapFS{"AGENTS.md": file(""), "CLAUDE.md": link("AGENTS.md"), "docs/a.md": file("a")},
			map[string][]byte{"AGENTS.md": []byte("1"), "CLAUDE.md": []byte("2")}, "CLAUDE.md"),
	)

	DescribeTable("offers the optional interfaces of the file system it is laid over, and no other", func(under fs.FS) {
		edited := overlay(under, nil, nil)

		_, links := under.(fs.ReadLinkFS)
		_, stats := under.(fs.StatFS)
		_, lists := under.(fs.ReadDirFS)
		_, editedLinks := edited.(fs.ReadLinkFS)
		_, editedStats := edited.(fs.StatFS)
		_, editedLists := edited.(fs.ReadDirFS)
		Expect([]bool{editedLinks, editedStats, editedLists}).To(Equal([]bool{links, stats, lists}))
	},
		Entry("all three", base()),
		Entry("none", linklessFS{fsys: base()}),
		Entry("only links", onlyLinksFS{fsys: base()}),
		Entry("all but links", allButLinksFS{fsys: base()}),
		Entry("only stat", struct {
			fs.FS
			statPart
		}{FS: base()}),
		Entry("only listings", struct {
			fs.FS
			listPart
		}{FS: base()}),
		Entry("links and stat", struct {
			fs.FS
			linkPart
			statPart
		}{FS: base()}),
		Entry("links and listings", struct {
			fs.FS
			linkPart
			listPart
		}{FS: base()}),
	)

	When("a run checks it", func() {
		It("finds what the edit breaks, and says that it saw pending edits", func() {
			fine := fstest.MapFS{"CLAUDE.md": file("@docs/a.md\n"), "docs/a.md": file("a")}
			Expect(runOnce(noshow.Input{FS: fine}).Findings).To(BeEmpty())

			report := runOnce(noshow.Input{FS: overlay(fine, nil, []string{"docs/a.md"})})

			Expect(report.Inputs.Overlay).To(BeTrue())
			Expect(report.Findings).To(HaveLen(1))
			Expect(report.Findings[0].RuleID).To(Equal("noshow/malformed-claude-import"))
		})

		It("gives the report that a run after the edit gives, but for inputs.overlay", func() {
			before := fstest.MapFS{"AGENTS.md": file("[a](gone.md)\n"), "CLAUDE.md": link("AGENTS.md"), "docs/x.md": file("")}
			after := fstest.MapFS{"AGENTS.md": file("[a](docs/x.md) [b](no.md)\n"), "CLAUDE.md": link("AGENTS.md"), "docs/x.md": file("")}

			pending := runOnce(noshow.Input{FS: overlay(before, map[string][]byte{"CLAUDE.md": []byte("[a](docs/x.md) [b](no.md)\n")}, nil)})
			pending.Inputs.Overlay = false

			Expect(reportJSON(pending)).To(MatchJSON(reportJSON(runOnce(noshow.Input{FS: after}))))
		})
	})
})
