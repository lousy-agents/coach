package osfs_test

import (
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/lousy-agents/coach/pkg/doctor/osfs"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// failingUse is one use of an osfs.FS, or of a file it opened, that fails.
type failingUse func(fsys *osfs.FS) error

func readDirectoryAsFile(fsys *osfs.FS) error {
	file, err := fsys.Open("docs")
	Expect(err).NotTo(HaveOccurred())
	defer file.Close()
	_, err = io.ReadAll(file)
	return err
}

func closeTwice(fsys *osfs.FS) error {
	file, err := fsys.Open("AGENTS.md")
	Expect(err).NotTo(HaveOccurred())
	Expect(file.Close()).To(Succeed())
	return file.Close()
}

func listFileAsDirectory(fsys *osfs.FS) error {
	file, err := fsys.Open("AGENTS.md")
	Expect(err).NotTo(HaveOccurred())
	defer file.Close()
	lister, ok := file.(fs.ReadDirFile)
	if !ok {
		return errors.New("not a directory")
	}
	_, err = lister.ReadDir(-1)
	return err
}

func statAfterClose(fsys *osfs.FS) error {
	file, err := fsys.Open("AGENTS.md")
	Expect(err).NotTo(HaveOccurred())
	Expect(file.Close()).To(Succeed())
	_, err = file.Stat()
	return err
}

var _ = Describe("errors from an osfs.FS", func() {
	var (
		dir  string
		fsys *osfs.FS
	)

	BeforeEach(func() {
		dir = filepath.Join(GinkgoT().TempDir(), "checkout")
		Expect(os.MkdirAll(filepath.Join(dir, "docs"), 0o755)).To(Succeed())
		Expect(os.WriteFile(filepath.Join(dir, "AGENTS.md"), []byte(agentsBody), 0o644)).To(Succeed())
		Expect(os.Symlink(filepath.Join(dir, "AGENTS.md"), filepath.Join(dir, "absolute.md"))).To(Succeed())
		var err error
		fsys, err = osfs.Open(dir)
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(fsys.Close)
	})

	DescribeTable("never hold the directory's host path, and keep their kind for errors.Is",
		func(use failingUse, kind error) {
			err := use(fsys)

			Expect(err).To(HaveOccurred())
			Expect(err.Error()).NotTo(ContainSubstring(dir))
			Expect(err.Error()).NotTo(ContainSubstring(filepath.Dir(dir)))
			if kind != nil {
				Expect(errors.Is(err, kind)).To(BeTrue(), err.Error())
			}
		},
		Entry("Open of a missing file", failingUse(func(f *osfs.FS) error { _, err := f.Open("missing.md"); return err }), fs.ErrNotExist),
		Entry("Stat of a missing file", failingUse(func(f *osfs.FS) error { _, err := f.Stat("missing.md"); return err }), fs.ErrNotExist),
		Entry("Lstat of a missing file", failingUse(func(f *osfs.FS) error { _, err := f.Lstat("missing.md"); return err }), fs.ErrNotExist),
		Entry("ReadLink of a regular file", failingUse(func(f *osfs.FS) error { _, err := f.ReadLink("AGENTS.md"); return err }), nil),
		Entry("ReadFile through an absolute link", failingUse(func(f *osfs.FS) error { _, err := f.ReadFile("absolute.md"); return err }), nil),
		Entry("ReadFile of a directory", failingUse(func(f *osfs.FS) error { _, err := f.ReadFile("docs"); return err }), nil),
		Entry("ReadDir of a file", failingUse(func(f *osfs.FS) error { _, err := f.ReadDir("AGENTS.md"); return err }), nil),
		Entry("reading an opened directory as a file", failingUse(readDirectoryAsFile), nil),
		Entry("closing a file twice", failingUse(closeTwice), fs.ErrClosed),
		Entry("listing an opened file as a directory", failingUse(listFileAsDirectory), nil),
		Entry("Stat of a closed file", failingUse(statAfterClose), fs.ErrClosed),
	)

	It("names the failing path as the caller gave it, relative to the directory", func() {
		_, err := fsys.Open("docs/missing.md")

		var pathErr *fs.PathError
		Expect(errors.As(err, &pathErr)).To(BeTrue())
		Expect(pathErr.Path).To(Equal("docs/missing.md"))
	})
})
