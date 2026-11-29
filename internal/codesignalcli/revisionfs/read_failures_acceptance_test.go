package revisionfs

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/lousy-agents/coach/internal/codesignalcli/gitrepo"
	"github.com/lousy-agents/coach/internal/codesignalcli/internal/gitfixture"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const (
	smallFile    = "small.go"
	largeFile    = "large.go"
	smallContent = "package p\n"
	largeContent = "package p\n\nconst Name = \"larger than the limit\"\n"
	blobLimit    = 16
)

// failureOfGitShow is the message of the read that a file system made with one `git show` per file made, which
// is what a caller prints, so that a read by the batch is held to it word for word.
func failureOfGitShow(dir, revision, name string, limit int64, wall time.Duration) string {
	GinkgoHelper()
	_, err := gitrepo.RunBytesBoundedWith(snapshotGitCommandContext, dir, limit, maxSnapshotGitStderr, wall, "show", revision+":"+name)
	Expect(err).To(HaveOccurred())
	return (&fs.PathError{Op: "read", Path: name, Err: fmt.Errorf("git show %s:%s: %w", revision, name, err)}).Error()
}

func fileSystemOfTwoFiles() (fsys fs.FS, dir, revision string) {
	GinkgoHelper()
	dir = gitfixture.Init(GinkgoT())
	gitfixture.CommitFile(GinkgoT(), dir, smallFile, smallContent)
	revision = gitfixture.CommitFile(GinkgoT(), dir, largeFile, largeContent)
	fsys, err := New(dir, revision)
	Expect(err).NotTo(HaveOccurred())
	return fsys, dir, revision
}

func blobsOf(fsys fs.FS) *blobReads { return fsys.(*revisionFS).blobs }

var _ = Describe("a file that the batch cannot read as git show did is reported as git show reported it (GitHub issue #976)", func() {
	When("a file is larger than the most bytes one file may have", func() {
		It("is the error git show gave, as a read of too many bytes, and the next file is read by the same process", func() {
			fsys, dir, revision := fileSystemOfTwoFiles()
			blobsOf(fsys).object = blobLimit
			started := countGitChildren()

			_, err := fs.ReadFile(fsys, largeFile)
			small, smallErr := fs.ReadFile(fsys, smallFile)
			processes := *started

			Expect(err).To(HaveOccurred())
			Expect(err.Error()).To(Equal(failureOfGitShow(dir, revision, largeFile, blobLimit, snapshotGitTimeout)))
			var bound *gitrepo.BoundError
			Expect(errors.As(err, &bound)).To(BeTrue())
			Expect(bound.Kind).To(Equal(gitrepo.BoundStdout))
			Expect(smallErr).NotTo(HaveOccurred())
			Expect(string(small)).To(Equal(smallContent))
			Expect(processes).To(Equal(1), "the file past the limit is read past, not by a process that is started again")
		})
	})

	When("git does not answer a request in time", func() {
		It("is the error git show gave for a git that timed out, and a later read starts a new process that answers", func() {
			fsys, dir, revision := fileSystemOfTwoFiles()
			blobsOf(fsys).wall = 50 * time.Millisecond
			original := snapshotGitCommandContext
			snapshotGitCommandContext = func(ctx context.Context, _ string, _ ...string) *exec.Cmd {
				return exec.CommandContext(ctx, "sleep", "60")
			}
			DeferCleanup(func() { snapshotGitCommandContext = original })
			wantMessage := failureOfGitShow(dir, revision, smallFile, maxSnapshotFileBytes, 50*time.Millisecond)

			started := time.Now()
			_, err := fs.ReadFile(fsys, smallFile)
			elapsed := time.Since(started)
			snapshotGitCommandContext = original
			after, afterErr := fs.ReadFile(fsys, smallFile)

			Expect(err).To(HaveOccurred())
			Expect(err.Error()).To(Equal(wantMessage))
			Expect(gitrepo.TimedOut(err)).NotTo(BeNil(), "a scan stops at a git that does not answer")
			Expect(elapsed).To(BeNumerically("<", 2*time.Second))
			Expect(afterErr).NotTo(HaveOccurred())
			Expect(string(after)).To(Equal(smallContent))
		})
	})

	When("the object of a listed file is missing from the repository", func() {
		It("is the error git show gave, worded by git, and the next file is still read", func() {
			fsys, dir, revision := fileSystemOfTwoFiles()
			object := strings.TrimSpace(gitfixture.Git(GinkgoT(), dir, "rev-parse", revision+":"+largeFile))
			Expect(os.Remove(filepath.Join(dir, ".git", "objects", object[:2], object[2:]))).To(Succeed())

			_, err := fs.ReadFile(fsys, largeFile)
			small, smallErr := fs.ReadFile(fsys, smallFile)

			Expect(err).To(HaveOccurred())
			Expect(err.Error()).To(Equal(failureOfGitShow(dir, revision, largeFile, maxSnapshotFileBytes, snapshotGitTimeout)))
			Expect(smallErr).NotTo(HaveOccurred())
			Expect(string(small)).To(Equal(smallContent))
		})
	})
})

var _ = Describe("the process that reads the blobs of a revision (GitHub issue #976)", func() {
	It("serves reads from many goroutines with the bytes git show prints, from one process", func() {
		fsys, dir, revision := fileSystemOfTwoFiles()
		started := countGitChildren()
		done := make(chan struct{})
		for range 16 {
			go func() {
				defer GinkgoRecover()
				defer func() { done <- struct{}{} }()
				for _, name := range []string{smallFile, largeFile} {
					expectReadsWhatGitShowPrints(fsys, dir, revision, name)
				}
			}()
		}
		for range 16 {
			<-done
		}

		Expect(*started).To(Equal(1))
	})

	It("ends with Close, and a read after Close starts another that answers", func() {
		fsys, _, _ := fileSystemOfTwoFiles()
		closer, isCloser := fsys.(io.Closer)
		Expect(isCloser).To(BeTrue(), "a caller that owns the file system can end its git process")
		_, err := fs.ReadFile(fsys, smallFile)
		Expect(err).NotTo(HaveOccurred())
		Expect(blobsOf(fsys).reader).NotTo(BeNil())

		Expect(closer.Close()).To(Succeed())
		Expect(blobsOf(fsys).reader).To(BeNil(), "the process is ended")
		Expect(closer.Close()).To(Succeed(), "ending a process that is ended is not an error")
		again, err := fs.ReadFile(fsys, smallFile)

		Expect(err).NotTo(HaveOccurred())
		Expect(string(again)).To(Equal(smallContent))
		Expect(closer.Close()).To(Succeed())
	})

	It("starts no process before the first file is read", func() {
		started := countGitChildren()

		_, err := New(gitfixture.Init(GinkgoT()), "HEAD")
		Expect(err).To(HaveOccurred(), "an empty repository has no HEAD")

		fsys, _, _ := fileSystemOfTwoFiles()
		Expect(blobsOf(fsys).reader).To(BeNil())
		Expect(*started).To(Equal(1+1), "only the listings of the two Git repositories above, one each, and no reader")
	})
})
