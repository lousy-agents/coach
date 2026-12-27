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
	DescribeTable("stays flat however many files name how many", func(line string, more fstest.MapFS) {
		files := rulesNamingFilesAs(40, 1_000, line)
		for name, given := range more {
			files[name] = given
		}
		tree := &heapMeasuringFS{MapFS: files, at: ".claude/rules/r39.md"}
		before := heapInUse()

		report := runOnce(doctor.Input{FS: tree})

		Expect(report.Facts.Edges).To(HaveLen(1_000))
		Expect(tree.inUse).To(BeNumerically(">", 0))
		Expect(tree.inUse - min(tree.inUse, before)).To(BeNumerically("<", 16<<20))
	},
		Entry("in a plain tree", "\"@../../d/b%02d.md\"\n", nil),
		Entry("in HTML blocks (#1468)", "<b>\n@../../d/b%02d.md\n\n", nil),
		Entry("where claudeMdExcludes has the run read the files again", "\"@../../d/b%02d.md\"\n", fstest.MapFS{sharedSettings: settingsWithMore("**/sub/CLAUDE.md"), "sub/CLAUDE.md": file("Text.\n")}),
	)
})
