//go:build !race

package noshow_test

import (
	"fmt"
	"io/fs"
	"runtime"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/noshow"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// The race detector changes what the heap holds, so these rows run without it, as CI's distro-git job does.
var _ = Describe("The heap a run holds for the @ mentions in commands (second round of the review of coach PR 1481, R2-M3)", Serial, func() {
	DescribeTable("stays flat however many mentions the run counts and does not list",
		func(mention string) {
			tree := &heapMeasuringFS{MapFS: commandsMentioning(2_000, 250, mention), at: ".claude/commands/c01999.md"}
			before := heapInUse()

			report := runOnce(noshow.Input{FS: tree})

			Expect(report.Notices).To(ContainElement(HaveField("Detail.Limit", "max_findings_per_rule")))
			Expect(tree.inUse).To(BeNumerically(">", 0))
			Expect(tree.inUse - min(tree.inUse, before)).To(BeNumerically("<", 24<<20))
		},
		Entry("of missing files", "@docs/gone-%d.md\n"),
		Entry("of files outside the repository", "@~/gone-%d.md\n"),
		Entry("that may be path aliases", "@/docs/gone-%d.md\n"),
	)
})

// heapMeasuringFS measures the heap in use when a run opens the file at, for example the last one that it reads.
type heapMeasuringFS struct {
	fstest.MapFS
	at    string
	inUse uint64
}

func (f *heapMeasuringFS) Open(name string) (fs.File, error) {
	if name == f.at {
		f.inUse = heapInUse()
	}
	return f.MapFS.Open(name)
}

func heapInUse() uint64 {
	var stats runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&stats)
	return stats.HeapAlloc
}

// commandsMentioning returns commands with count mentions each, whose names differ by the number that mention takes.
func commandsMentioning(commands, count int, mention string) fstest.MapFS {
	tree := fstest.MapFS{"CLAUDE.md": file("Text.\n")}
	for i := range commands {
		text := ""
		for j := range count {
			text += fmt.Sprintf(mention, i*count+j)
		}
		tree[fmt.Sprintf(".claude/commands/c%05d.md", i)] = file(text)
	}
	return tree
}
