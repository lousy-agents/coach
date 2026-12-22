package doctor_test

import (
	"context"
	"errors"
	"io/fs"
	"runtime"
	"strings"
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

// listingFailsLinkFS fails the listing of one folder and can read links.
type listingFailsLinkFS struct {
	fstest.MapFS
	failing string
}

func (f listingFailsLinkFS) ReadDir(name string) ([]fs.DirEntry, error) {
	if name == f.failing {
		return nil, &fs.PathError{Op: "readdir", Path: name, Err: errPermission}
	}
	return f.MapFS.ReadDir(name)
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

	DescribeTable("each other way a lookup can stop leaves the run incomplete, with a notice where it stopped (review round 2, R2-L5)",
		func(fsys fs.FS, want doctor.Notice) {
			report := runOnce(doctor.Input{FS: fsys})

			Expect(report.Facts.Edges).To(HaveLen(1))
			Expect(report.Facts.Edges[0].Status).To(Equal(doctor.EdgeUnreadable))
			Expect(report.Notices).To(ContainElement(want))
			Expect(report.Complete).To(BeFalse())
		},
		Entry("a link over an FS that cannot read links",
			listingOnlyFS{ignoredVendor("@vendor/lnk/x.md\n", fstest.MapFS{"vendor/lnk": link("real"), "vendor/real/x.md": file("")})},
			notice(doctor.NoticeSymlinkUnresolved, "vendor/lnk", true, reason(doctor.ReasonNoLinkFacts))),
		Entry("a name that is not UTF-8 in a folder the walk did not list",
			ignoredVendor("@vendor/caf\xe9.md\n", fstest.MapFS{"vendor/x.md": file("")}),
			notice(doctor.NoticeUnreadableDirectory, "vendor", true, reason(doctor.ReasonNonUTF8Name))),
		Entry("a folder more than 256 below the root",
			ignoredVendor("@vendor/"+strings.Repeat("d/", 257)+"x.md\n", fstest.MapFS{"vendor/" + strings.Repeat("d/", 257) + "x.md": file("")}),
			notice(doctor.NoticeUnreadableDirectory, "vendor/"+strings.TrimSuffix(strings.Repeat("d/", 256), "/"), true, reason(doctor.ReasonTooLong))),
		Entry("a link whose text takes the lookup past 4096 bytes of link text",
			ignoredVendor("@vendor/lnk/x.md\n", fstest.MapFS{"vendor/lnk": link(strings.Repeat("./", 2100) + "real"), "vendor/real/x.md": file("")}),
			notice(doctor.NoticeSymlinkUnresolved, "vendor/lnk", true, reason(doctor.ReasonTooLong))),
	)

	It("finds a name that is not UTF-8 missing in a folder the walk listed whole, which held no such name (review round 2, R2-L4)", func() {
		report := runOnce(doctor.Input{FS: claudeTree("@./caf\xe9.md\n", nil)})

		Expect(edgeStatuses(report)).To(Equal([][2]string{{"./caf\uFFFD.md", string(doctor.EdgeMissingTarget)}}))
		Expect(report.Complete).To(BeTrue())
	})

	It("keeps the notice for a name that is not UTF-8 in a folder whose listing held such a name, which may be it", func() {
		report := runOnce(doctor.Input{FS: claudeTree("@./caf\xe9.md\n", fstest.MapFS{"caf\xe9.md": file("")})})

		Expect(report.Notices).To(ContainElement(notice(doctor.NoticeUnreadableDirectory, ".", true, reason(doctor.ReasonNonUTF8Name))))
		Expect(report.Facts.Edges[0].Status).To(Equal(doctor.EdgeUnreadable))
	})

	It("keeps a name that is not UTF-8 unreadable in a folder whose listing failed", func() {
		fsys := listingFailsLinkFS{MapFS: claudeTree("@sub/caf\xe9.md\n", fstest.MapFS{"sub/x.md": file("")}), failing: "sub"}

		report := runOnce(doctor.Input{FS: fsys})

		Expect(report.Facts.Edges[0].Status).To(Equal(doctor.EdgeUnreadable))
		Expect(report.Complete).To(BeFalse())
	})

	It("keeps a name that is not UTF-8 unreadable in a folder whose listing named an entry twice (review round 3, R3-L4)", func() {
		tree := extraEntriesFS{MapFS: claudeTree("@./caf\xe9.md\n", fstest.MapFS{"z.txt": file("")}), extra: []fs.DirEntry{namedEntry("z.txt")}}

		report := runOnce(doctor.Input{FS: tree})

		Expect(report.Facts.Edges[0].Status).To(Equal(doctor.EdgeUnreadable))
	})

	It("gives no second notice at a link whose failure the walk already reported (review round 2, R2-L9)", func() {
		fsys := failingLookupFS{MapFS: claudeTree("@lnk/x.md\n", fstest.MapFS{"lnk": link("real"), "real/x.md": file("")}), readLink: map[string]bool{"lnk": true}}

		report := runOnce(doctor.Input{FS: fsys})

		Expect(report.Notices).To(Equal([]doctor.Notice{notice(doctor.NoticeSymlinkUnresolved, "lnk", true, reason(doctor.ReasonPermission))}))
	})

	It("gives one notice at a failing link that two imports pass through (review round 2, R2-L9)", func() {
		fsys := failingLookupFS{
			MapFS:    ignoredVendor("@vendor/lnk/x.md\n@vendor/lnk/y.md\n", fstest.MapFS{"vendor/lnk": link("real"), "vendor/real/x.md": file(""), "vendor/real/y.md": file("")}),
			readLink: map[string]bool{"vendor/lnk": true},
		}

		report := runOnce(doctor.Input{FS: fsys})

		unresolved := 0
		for _, n := range report.Notices {
			if n.Code == doctor.NoticeSymlinkUnresolved {
				unresolved++
			}
		}
		Expect(unresolved).To(Equal(1))
	})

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

var _ = Describe("Related locations (review rounds 1 and 2, H1, R2-M2, R2-M3; consensus panel round 14, Q28)", func() {
	// packageLinks is a tree whose root CLAUDE.md holds imports missing imports and links package CLAUDE.md files to
	// it, so Claude Code loads the one file at links+1 paths.
	packageLinks := func(links, imports int) fstest.MapFS {
		content := ""
		for i := range imports {
			content += "@gone" + twoDigits(i%100) + "-" + twoDigits(i/100) + ".md\n"
		}
		tree := fstest.MapFS{"CLAUDE.md": file(content)}
		for i := range links {
			tree["packages/p"+twoDigits(i%100)+twoDigits(i/100%100)+"/CLAUDE.md"] = link("../../CLAUDE.md")
		}
		return tree
	}

	It("lists every other path at which Claude loads the file, up to max_related_locations, with none left out", func() {
		report := runOnce(doctor.Input{FS: packageLinks(16, 1)})

		Expect(report.Findings).To(HaveLen(1))
		Expect(report.Findings[0].RelatedLocations).To(HaveLen(16))
		Expect(report.Findings[0].RelatedLocationsLeftOut).To(BeZero())
		Expect(report.Complete).To(BeTrue())
	})

	It("lists the first max_related_locations in path order and counts the rest, with no notice, and the run stays complete", func() {
		report := runOnce(doctor.Input{FS: packageLinks(20, 1)})

		Expect(report.Findings).To(HaveLen(1))
		finding := report.Findings[0]
		Expect(finding.Path).To(Equal("CLAUDE.md"))
		Expect(finding.RelatedLocations).To(HaveLen(16))
		Expect(finding.RelatedLocations[0].Path).To(Equal("packages/p0000/CLAUDE.md"))
		Expect(finding.RelatedLocations[15].Path).To(Equal("packages/p1500/CLAUDE.md"))
		Expect(finding.RelatedLocationsLeftOut).To(Equal(4))
		Expect(report.Notices).To(BeEmpty())
		Expect(report.Complete).To(BeTrue())
	})

	It("takes the cap from Limits.MaxRelatedLocations, and states it in inputs.limits", func() {
		report := runOnce(doctor.Input{FS: packageLinks(20, 1), Limits: doctor.Limits{MaxRelatedLocations: 2}})

		Expect(report.Findings[0].RelatedLocations).To(HaveLen(2))
		Expect(report.Findings[0].RelatedLocationsLeftOut).To(Equal(18))
		Expect(report.Inputs.Limits.MaxRelatedLocations).To(Equal(2))
	})

	It("states the default of 16 in inputs.limits", func() {
		report := runOnce(doctor.Input{FS: claudeTree("", nil)})

		Expect(report.Inputs.Limits.MaxRelatedLocations).To(Equal(16))
	})

	It("refuses a negative max_related_locations", func() {
		_, err := doctor.Run(context.Background(), doctor.Input{FS: claudeTree("", nil), Limits: doctor.Limits{MaxRelatedLocations: -1}})

		Expect(err).To(MatchError(doctor.ErrInvalidInput))
	})

	It("never caps a finding in another real file, which is a separate thing to fix", func() {
		tree := packageLinks(20, 1)
		tree["docs/CLAUDE.md"] = file("@gone.md\n")

		report := runOnce(doctor.Input{FS: tree, Limits: doctor.Limits{MaxRelatedLocations: 1}})

		Expect(report.Findings).To(HaveLen(2))
		paths := []string{report.Findings[0].Path, report.Findings[1].Path}
		Expect(paths).To(ConsistOf("CLAUDE.md", "docs/CLAUDE.md"))
	})

	It("keeps the memory for related locations flat as links times imports grow (R2-M3)", func() {
		allocated := func(imports int) uint64 {
			tree := packageLinks(4000, imports)
			var before, after runtime.MemStats
			runtime.ReadMemStats(&before)
			runOnce(doctor.Input{FS: tree})
			runtime.ReadMemStats(&after)
			return after.TotalAlloc - before.TotalAlloc
		}

		few, many := allocated(1), allocated(200)

		Expect(many-few).To(BeNumerically("<", 4<<20), "200 findings over 4,000 load paths each must not copy every path")
	})
})

func twoDigits(n int) string { return string([]byte{byte('0' + n/10), byte('0' + n%10)}) }
