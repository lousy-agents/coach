//go:build unix

package nofollow_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"syscall"
	"time"

	"github.com/lousy-agents/coach/cmd/noshow-scan/internal/nofollow"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("the repository as noshow-scan opens it", func() {
	var root, outside string
	var repository *nofollow.FS

	BeforeEach(func() {
		root, outside = GinkgoT().TempDir(), GinkgoT().TempDir()
		Expect(os.Mkdir(filepath.Join(root, "dir"), 0o755)).To(Succeed())
		Expect(os.WriteFile(filepath.Join(root, "dir", "a.md"), []byte("inside"), 0o644)).To(Succeed())
		Expect(os.WriteFile(filepath.Join(outside, "a.md"), []byte("outside"), 0o644)).To(Succeed())
		Expect(os.Symlink("dir/a.md", filepath.Join(root, "file-link"))).To(Succeed())
		Expect(os.Symlink("dir", filepath.Join(root, "dir-link"))).To(Succeed())
		Expect(os.Symlink(outside, filepath.Join(root, "out-link"))).To(Succeed())
		Expect(syscall.Mkfifo(filepath.Join(root, "pipe"), 0o600)).To(Succeed())

		var err error
		repository, err = nofollow.Open(root)
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(repository.Close)
	})

	It("reads regular files and lists folders", func() {
		Expect(fs.ReadFile(repository, "dir/a.md")).To(Equal([]byte("inside")))
		entries, err := fs.ReadDir(repository, "dir")
		Expect(err).NotTo(HaveOccurred())
		Expect(entries).To(HaveLen(1))
		Expect(fs.ReadDir(repository, ".")).To(HaveLen(5))
	})

	DescribeTable("opens nothing through a symbolic link, whether or not it leaves the root",
		func(name string) {
			_, err := repository.Open(name)

			Expect(err).To(HaveOccurred())
			Expect(err.Error()).NotTo(ContainSubstring(root))
		},
		Entry("a link to a file", "file-link"),
		Entry("a link to a folder", "dir-link"),
		Entry("a file below a link to a folder", "dir-link/a.md"),
		Entry("a file below a link that leaves the root", "out-link/a.md"),
		Entry("a path above the root", "../a.md"),
	)

	It("refuses a named pipe at once, without waiting for a writer", func() {
		done := make(chan error, 1)
		go func() {
			_, err := repository.Open("pipe")
			done <- err
		}()

		Eventually(done, time.Second).Should(Receive(HaveOccurred()))
	})

	It("describes a link without following it", func() {
		info, err := repository.Lstat("file-link")

		Expect(err).NotTo(HaveOccurred())
		Expect(info.Mode() & fs.ModeSymlink).NotTo(BeZero())
		Expect(repository.ReadLink("file-link")).To(Equal("dir/a.md"))
		Expect(repository.ReadLink("out-link")).To(Equal("/"))
	})
})
