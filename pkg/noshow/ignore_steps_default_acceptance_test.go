package noshow_test

import (
	"context"
	"io/fs"

	"github.com/lousy-agents/coach/pkg/noshow"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// The steps grow in line with the entries, so a small repository tells what a large one takes.
var _ = Describe("The default of max_ignore_steps (#1510, scored council round 39)", func() {
	limits := noshow.Limits{}

	BeforeEach(func() {
		spec, err := noshow.BuiltinSpec()
		Expect(err).NotTo(HaveOccurred())
		limits = spec.Limits.Defaults
	})

	stepsOver := func(entries, patterns int) int {
		report, steps, err := noshow.RunCountingIgnoreSteps(context.Background(), noshow.Input{FS: ordinaryRepository(entries, ordinaryIgnoreFile(patterns))})
		Expect(err).NotTo(HaveOccurred())
		Expect(report.Complete).To(BeTrue())
		Expect(report.Facts.FileCount).To(BeNumerically(">", entries/2))
		return steps
	}

	DescribeTable("is far above what an ordinary repository takes", func(entries, patterns, times int) {
		steps := stepsOver(entries, patterns)

		GinkgoWriter.Printf("%d entries, %d patterns: %d steps, 1 of %d\n", entries, patterns, steps, limits.MaxIgnoreSteps/steps)
		Expect(steps).To(BeNumerically("<", limits.MaxIgnoreSteps/times))
	},
		Entry("of 5,000 entries, with an ordinary .gitignore", 5_000, 70, 300),
		Entry("of 50,000 entries, with an ordinary .gitignore", 50_000, 70, 30),
		Entry("of 5,000 entries, with 1,000 patterns", 5_000, 1_000, 20),
		Entry("of 50,000 entries, with 1,000 patterns", 50_000, 1_000, 4),
	)

	It("leaves room for 900 patterns over as many entries as max_entries allows", func() {
		const nominal = 5_000
		entries := entriesOf(ordinaryRepository(nominal, ""))

		steps := stepsOver(nominal, 900)

		Expect(entries).To(BeNumerically(">", nominal/2))
		Expect(steps * limits.MaxEntries / entries).To(BeNumerically("<", limits.MaxIgnoreSteps))
	})
})

// entriesOf counts the files and folders below the root, as max_entries does.
func entriesOf(fsys fs.FS) int {
	GinkgoHelper()
	entries := -1
	Expect(fs.WalkDir(fsys, ".", func(string, fs.DirEntry, error) error { entries++; return nil })).To(Succeed())
	return entries
}
