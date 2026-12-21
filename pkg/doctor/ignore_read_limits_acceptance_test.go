package doctor_test

import (
	"context"
	"fmt"
	"io/fs"
	"math"
	"strings"
	"testing/fstest"
	"time"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// stuckReadFS is tree, except that reading the file named stuck returns no bytes and no error, forever.
type stuckReadFS struct {
	fstest.MapFS
	stuck string
}

func (s stuckReadFS) Open(name string) (fs.File, error) {
	file, err := s.MapFS.Open(name)
	if err != nil || name != s.stuck {
		return file, err
	}
	return stuckFile{File: file}, nil
}

type stuckFile struct{ fs.File }

func (stuckFile) Read([]byte) (int, error) { return 0, nil }

var _ = Describe("Reading a .gitignore at the edges of the run's limits (review round 1)", func() {
	It("applies one in full when max_file_bytes is the largest int64 (M2)", func() {
		tree := ignoreTree(map[string]string{".gitignore": "build/\n"}, "README.md", "build/x.txt")

		report := runListing(doctor.Input{FS: tree, Limits: doctor.Limits{MaxFileBytes: math.MaxInt64}})

		expectNotices(report)
		Expect(report.Facts.Files).To(Equal([]string{".gitignore", "README.md"}))
	})

	It("gives up on one whose reads never return a byte, with an unreadable-file notice (L7)", func(SpecContext) {
		fsys := stuckReadFS{MapFS: ignoreTree(map[string]string{".gitignore": "x.md\n"}, "x.md"), stuck: ".gitignore"}

		report := runListing(doctor.Input{FS: fsys})

		expectNotices(report, notice(doctor.NoticeUnreadableFile, ".gitignore", true, reason(doctor.ReasonOther)))
		Expect(report.Facts.Files).To(Equal([]string{".gitignore", "x.md"}))
	}, SpecTimeout(time.Minute))

	It("admits no entry it was deciding when the run's context ends (L1)", func() {
		var lines strings.Builder
		lines.WriteString("*.txt\n")
		for i := range 5_000 {
			fmt.Fprintf(&lines, "never%d\n", i)
		}
		var files []string
		for i := range 50 {
			files = append(files, fmt.Sprintf("-f%03d.txt", i))
		}
		tree := ignoreTree(map[string]string{".gitignore": lines.String()}, files...)

		stopInFirstDecision := &errCalls{after: 3}

		report, err := doctor.Run(stopInFirstDecision.context(), doctor.Input{FS: tree, ListFiles: true})

		Expect(err).To(MatchError(context.Canceled))
		Expect(report.Facts.Files).NotTo(ContainElement(HaveSuffix(".txt")))
	})
})
