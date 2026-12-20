package doctor_test

import (
	"io/fs"
	"os"
	"path/filepath"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// plantHostPathTree writes a checkout whose links name its own absolute path, point outside it or point nowhere,
// so a report that copied a link's text, a file's name or an error's path would hold the checkout's location.
func plantHostPathTree() string {
	root := writeTree("checkout", "CLAUDE.md", "docs/guide.md")
	Expect(os.WriteFile(filepath.Join(filepath.Dir(root), "outside.md"), nil, 0o644)).To(Succeed())
	links := map[string]string{
		"absolute.md":  filepath.Join(root, "CLAUDE.md"),
		"outside.md":   "../outside.md",
		"dangling.md":  "missing.md",
		"docs/deep.md": filepath.Join(root, "docs", "guide.md"),
	}
	for name, target := range links {
		Expect(os.Symlink(target, filepath.Join(root, filepath.FromSlash(name)))).To(Succeed())
	}
	return root
}

var _ = Describe("a report over a real checkout", func() {
	DescribeTable("never holds the checkout's absolute path, even where links name it, lead out or fail to resolve (DR-4, AC-5.1)",
		func(open func(string) fs.FS) {
			root := plantHostPathTree()

			report := runListing(doctor.Input{FS: open(root)})

			Expect(string(reportJSON(report))).NotTo(ContainSubstring(filepath.Dir(root)))
			Expect(report.Notices).To(ContainElements(
				outsideRoot("absolute.md", doctor.ReasonAbsolute), outsideRoot("outside.md", doctor.ReasonAboveRoot),
				outsideRoot("docs/deep.md", doctor.ReasonAbsolute), dangling("dangling.md", doctor.ReasonNotExist),
			))
		},
		Entry("through osfs", osfsAt),
		Entry("through os.DirFS, whose files know their host path", os.DirFS),
	)
})

// failingDirFS is os.DirFS with some names read as names that do not exist, so the reads fail with the errors
// os.DirFS really returns.
type failingDirFS struct {
	fsys    fs.FS
	missing map[string]bool
}

func (f failingDirFS) name(name string) string {
	if f.missing[name] {
		return name + ".missing"
	}
	return name
}

func (f failingDirFS) Open(name string) (fs.File, error) { return f.fsys.Open(f.name(name)) }
func (f failingDirFS) ReadDir(name string) ([]fs.DirEntry, error) {
	return fs.ReadDir(f.fsys, f.name(name))
}
func (f failingDirFS) ReadLink(name string) (string, error) { return fs.ReadLink(f.fsys, f.name(name)) }
func (f failingDirFS) Lstat(name string) (fs.FileInfo, error) {
	return fs.Lstat(f.fsys, f.name(name))
}

var _ = Describe("a report over a real checkout whose reads fail", func() {
	It("never holds the checkout's absolute path, and names each failure by a fixed reason (DR-4)", func() {
		root := writeTree("checkout", "CLAUDE.md", "docs/guide.md")
		fsys := failingDirFS{fsys: os.DirFS(root), missing: map[string]bool{"docs": true, "CLAUDE.md": true}}

		report := runListing(doctor.Input{FS: fsys})

		Expect(string(reportJSON(report))).NotTo(ContainSubstring(filepath.Dir(root)))
		Expect(report.Notices).To(ContainElements(
			notice(doctor.NoticeUnreadableDirectory, "docs", true, reason(doctor.ReasonNotExist)),
			notice(doctor.NoticeUnreadableFile, "CLAUDE.md", true, reason(doctor.ReasonNotExist)),
		))
	})
})
