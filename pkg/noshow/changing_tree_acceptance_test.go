package noshow_test

import (
	"context"
	"io/fs"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/noshow"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// movingFS moves a file from one path to another as soon as the folder listed has been listed.
type movingFS struct {
	fstest.MapFS
	listed, from, to string
}

func (m movingFS) ReadDir(name string) ([]fs.DirEntry, error) {
	entries, err := m.MapFS.ReadDir(name)
	if file := m.MapFS[m.from]; name == m.listed && file != nil {
		m.MapFS[m.to] = file
		delete(m.MapFS, m.from)
	}
	return entries, err
}

var _ = Describe("a complete report", func() {
	When("a file moves during the run, from a folder not yet listed to one already listed", func() {
		It("misses the file, and a run once the files are at rest has it", func() {
			moving := movingFS{fstest.MapFS{
				"first/notes.txt": {},
				"last/notes.txt":  {},
				"last/CLAUDE.md":  {Data: []byte("@gone.md\n")},
			}, "first", "last/CLAUDE.md", "first/CLAUDE.md"}

			during, err := noshow.Run(context.Background(), noshow.Input{FS: moving})
			Expect(err).NotTo(HaveOccurred())
			afterwards, err := noshow.Run(context.Background(), noshow.Input{FS: moving})
			Expect(err).NotTo(HaveOccurred())

			Expect(during.Complete).To(BeTrue())
			Expect(during.Notices).To(BeEmpty())
			Expect(during.Facts.AgentFiles).To(BeEmpty())
			Expect(afterwards.Complete).To(BeTrue())
			Expect(afterwards.Facts.AgentFiles).To(HaveLen(1))
			Expect(afterwards.Findings).To(ContainElement(HaveField("Path", "first/CLAUDE.md")))
		})
	})
})
