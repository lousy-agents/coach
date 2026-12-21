package doctor_test

import (
	"errors"
	"io/fs"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// failingLookupFS fails Lstat or ReadLink with errPermission at the paths it names.
type failingLookupFS struct {
	fstest.MapFS
	lstat, readLink map[string]bool
}

var errPermission = fs.ErrPermission

func (f failingLookupFS) Lstat(name string) (fs.FileInfo, error) {
	if f.lstat[name] {
		return nil, &fs.PathError{Op: "lstat", Path: name, Err: errPermission}
	}
	return f.MapFS.Lstat(name)
}

func (f failingLookupFS) ReadLink(name string) (string, error) {
	if f.readLink[name] {
		return "", &fs.PathError{Op: "readlink", Path: name, Err: errPermission}
	}
	return f.MapFS.ReadLink(name)
}

// listingOnlyFS hides Lstat and ReadLink, so the run cannot tell links apart and looks paths up by listing folders.
type listingOnlyFS struct{ tree fstest.MapFS }

func (l listingOnlyFS) Open(name string) (fs.File, error)          { return l.tree.Open(name) }
func (l listingOnlyFS) ReadDir(name string) ([]fs.DirEntry, error) { return l.tree.ReadDir(name) }

// failingListingFS is listingOnlyFS whose listing of one folder fails.
type failingListingFS struct {
	listingOnlyFS
	failing string
}

func (f failingListingFS) ReadDir(name string) ([]fs.DirEntry, error) {
	if name == f.failing {
		return nil, &fs.PathError{Op: "readdir", Path: name, Err: errors.New("disk error")}
	}
	return f.listingOnlyFS.ReadDir(name)
}

// ignoredVendor is a tree whose vendor folder the walk leaves out, so an import into it is looked up only by the
// import checks.
func ignoredVendor(content string, more fstest.MapFS) fstest.MapFS {
	tree := claudeTree(content, more)
	tree[".gitignore"] = file("vendor/\n")
	return tree
}

var _ = Describe("Looking up an import's target", func() {
	DescribeTable("a lookup that fails leaves the run incomplete, with a notice where it failed (review round 1, M1)",
		func(fsys fs.FS, want doctor.Notice) {
			report := runOnce(doctor.Input{FS: fsys})

			Expect(report.Facts.Edges).To(HaveLen(1))
			Expect(report.Facts.Edges[0].Status).To(Equal(doctor.EdgeUnreadable))
			Expect(report.Notices).To(ContainElement(want))
			Expect(report.Complete).To(BeFalse())
		},
		Entry("at the target itself",
			failingLookupFS{MapFS: ignoredVendor("@vendor/x.md\n", fstest.MapFS{"vendor/x.md": file("")}), lstat: map[string]bool{"vendor/x.md": true}},
			notice(doctor.NoticeUnreadableFile, "vendor/x.md", true, reason(doctor.ReasonPermission))),
		Entry("at a folder along the way",
			failingLookupFS{MapFS: ignoredVendor("@vendor/sub/x.md\n", fstest.MapFS{"vendor/sub/x.md": file("")}), lstat: map[string]bool{"vendor/sub": true}},
			notice(doctor.NoticeUnreadableDirectory, "vendor/sub", true, reason(doctor.ReasonPermission))),
		Entry("at a link along the way whose text cannot be read",
			failingLookupFS{MapFS: ignoredVendor("@vendor/lnk/x.md\n", fstest.MapFS{"vendor/lnk": link("real"), "vendor/real/x.md": file("")}), readLink: map[string]bool{"vendor/lnk": true}},
			notice(doctor.NoticeSymlinkUnresolved, "vendor/lnk", true, reason(doctor.ReasonPermission))),
		Entry("over an FS that cannot read links, where the folder's listing fails",
			failingListingFS{listingOnlyFS: listingOnlyFS{ignoredVendor("@vendor/x.md\n", fstest.MapFS{"vendor/x.md": file("")})}, failing: "vendor"},
			notice(doctor.NoticeUnreadableFile, "vendor/x.md", true, reason(doctor.ReasonOther))),
	)

	It("finds a name that holds a NUL byte missing without asking the FS, which would refuse it, since no file can have it", func() {
		fsys := failingLookupFS{MapFS: claudeTree("@./gone\x00.md\n", nil), lstat: map[string]bool{"gone\x00.md": true}}

		report := runOnce(doctor.Input{FS: fsys})

		Expect(edgeStatuses(report)).To(Equal([][2]string{{"./gone\x00.md", string(doctor.EdgeMissingTarget)}}))
		Expect(report.Complete).To(BeTrue())
	})

	Describe("over an FS that cannot read links (review round 1, L9)", func() {
		It("finds a file the walk left out by listing its folder", func() {
			report := runOnce(doctor.Input{FS: listingOnlyFS{ignoredVendor("@vendor/x.md\n@vendor/gone.md\n", fstest.MapFS{"vendor/x.md": file("")})}})

			Expect(edgeStatuses(report)).To(Equal([][2]string{
				{"vendor/x.md", string(doctor.EdgeOK)}, {"vendor/gone.md", string(doctor.EdgeMissingTarget)},
			}))
			Expect(subjectsOf(report, malformedImport)).To(Equal([]string{"vendor/gone.md"}))
		})
	})

	DescribeTable("a Windows drive-letter path is absolute, and never looked at (review round 1, M5)",
		func(target string) {
			fsys := newImportRecordingFS(claudeTree("@"+target+"\n", nil))

			report := runOnce(doctor.Input{FS: fsys})

			Expect(edgeStatuses(report)).To(Equal([][2]string{{target, string(doctor.EdgeAbsolute)}}))
			Expect(subjectsOf(report, externalImport)).To(Equal([]string{target}))
			Expect(fsys.touched(target[:2])).To(BeFalse())
		},
		Entry("with an upper-case letter", "C:/Users/me/notes.md"),
		Entry("with a lower-case letter", "d:/notes.md"),
	)

	It("keeps a backslash after a drive letter part of a relative name, which Claude Code does not load", func() {
		report := runOnce(doctor.Input{FS: claudeTree("@C:\\notes.md\n", nil)})

		Expect(edgeStatuses(report)).To(Equal([][2]string{{"C:\\notes.md", string(doctor.EdgeMissingTarget)}}))
	})
})

var _ = Describe("Related locations (review round 1, H1)", func() {
	// linkedRules is a tree with links rules, each a .claude rule linked to one shared file with a missing import.
	linkedRules := func(links int) fstest.MapFS {
		tree := fstest.MapFS{"shared.md": file("@gone.md\n")}
		for i := range links {
			tree[".claude/rules/r"+twoDigits(i)+".md"] = link("../../shared.md")
		}
		return tree
	}

	It("lists every other path at which Claude loads the file, up to max_related_locations", func() {
		report := runOnce(doctor.Input{FS: linkedRules(17)})

		Expect(report.Findings).To(HaveLen(1))
		Expect(report.Findings[0].RelatedLocations).To(HaveLen(16))
		Expect(report.Complete).To(BeTrue())
	})

	It("lists the first max_related_locations of them in path order, with a limit-reached notice, when there are more", func() {
		report := runOnce(doctor.Input{FS: linkedRules(18)})

		Expect(report.Findings).To(HaveLen(1))
		related := report.Findings[0].RelatedLocations
		Expect(related).To(HaveLen(16))
		Expect(related[0].Path).To(Equal(".claude/rules/r01.md"))
		Expect(related[15].Path).To(Equal(".claude/rules/r16.md"))
		Expect(report.Notices).To(ContainElement(limitReached(".claude/rules/r00.md", "max_related_locations", 16)))
		Expect(report.Complete).To(BeFalse())
	})
})

func twoDigits(n int) string { return string([]byte{byte('0' + n/10), byte('0' + n%10)}) }
