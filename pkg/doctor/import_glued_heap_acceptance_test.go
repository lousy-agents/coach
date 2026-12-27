//go:build !race

package doctor_test

import (
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// The race detector changes what the heap holds, so these rows run without it, as CI's distro-git job does.
var _ = Describe("The heap a run holds for an @ after another character (third look at PR 1492, M11)", Serial, func() {
	DescribeTable("stays flat however many files name how many", func(more fstest.MapFS) {
		files := rulesNamingFiles(40, 1_000)
		for name, given := range more {
			files[name] = given
		}
		tree := &heapMeasuringFS{MapFS: files, at: ".claude/rules/r39.md"}
		before := heapInUse()

		report := runOnce(doctor.Input{FS: tree})

		Expect(report.Facts.Edges).To(HaveLen(256))
		Expect(tree.inUse).To(BeNumerically(">", 0))
		Expect(tree.inUse - min(tree.inUse, before)).To(BeNumerically("<", 8<<20))
	},
		Entry("in a plain tree", nil),
		Entry("where claudeMdExcludes has the run read the files again", fstest.MapFS{sharedSettings: settingsWithMore("**/sub/CLAUDE.md"), "sub/CLAUDE.md": file("Text.\n")}),
	)
})
