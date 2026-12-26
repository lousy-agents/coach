package doctor_test

import (
	"fmt"
	"os"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// The rows are what the code of VS Code 1.151.0 reads, worked out on 2026-12-26 (docs/doctor/frontmatter-readers.md). To
// check a newer version, record its rows and see which of these fail.
var _ = Describe("what applyTo says, as VS Code 1.151.0 reads it (consensus panel round 22, Q1.7)", func() {
	read := readObservations[readInstructions]("testdata/vs-code/instructions-1.151.0.json")

	for _, row := range read.Instructions {
		It(fmt.Sprintf("%s: %q", row.About, row.Text), func() {
			report := runOnce(doctor.Input{FS: instructionTree(row.Text)})

			if row.ApplyTo == nil || *row.ApplyTo == "" {
				Expect(report.Facts.ApplyTo).To(BeEmpty(), "no file brings the instructions in")
			} else {
				Expect(report.Facts.ApplyTo).To(Equal(patterns(instructionPath, *row.ApplyTo)))
			}
			expectNotices(report, checkFailed(instructionPath))
		})
	}

	It("names the version and date it was checked on in the spec", func() {
		spec, err := os.ReadFile("../../docs/doctor/spec.md")
		Expect(err).NotTo(HaveOccurred())

		Expect(string(spec)).To(ContainSubstring("VS Code " + read.VSCode + ", read on " + read.Read))
	})
})
