package revisionfs

import (
	"errors"
	"io/fs"

	"github.com/lousy-agents/coach/internal/codesignalcli/gitrepo"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// git inflates and prints every byte of an object it is asked for, so a file past the limit that is asked for costs
// time in proportion to its size only to be thrown away (#1178).
var _ = Describe("a file that the listing of the revision says is past the most bytes one file may have", func() {
	DescribeTable("is answered from the size the listing gave, without asking git for its content",
		func(limit int64, wantRefused bool) {
			fsys, dir, revision := fileSystemOfTwoFiles()
			blobsOf(fsys).object = limit
			started := countGitChildren()

			content, err := fs.ReadFile(fsys, largeFile)
			processes := *started

			if !wantRefused {
				Expect(err).NotTo(HaveOccurred())
				Expect(string(content)).To(Equal(largeContent))
				return
			}
			Expect(processes).To(BeZero(), "the listing already says the file is past the limit")
			Expect(err).To(HaveOccurred())
			Expect(err.Error()).To(Equal(failureOfGitShow(dir, revision, largeFile, limit, snapshotGitTimeout)))
			var bound *gitrepo.BoundError
			Expect(errors.As(err, &bound)).To(BeTrue())
			Expect(bound.Kind).To(Equal(gitrepo.BoundStdout))
		},
		Entry("one byte past the limit is refused", int64(len(largeContent)-1), true),
		Entry("a file at the limit is read", int64(len(largeContent)), false),
	)
})
