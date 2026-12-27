package doctor_test

import (
	"fmt"
	"os"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// To doctor only a line feed ends a line (DR-10), where Claude Code ends one at a carriage return alone too.
var readOtherwise = map[string]string{
	"a\r\r    @x.md\r":                                "DR-10",
	"```\na\r```\r\n@x.md\n":                          "DR-10",
	"See @docs/x.md[^1] now.\r\r[^1]: x \"a\r\rb\"\r": "DR-10",
	// Far from anything people write, and listed in docs/doctor/claude-code-imports.md.
	"a < b **c *@x.md* > d** e\n":            "emphasis in bold that a > ends",
	"1.   - a\n    ```\n@x.md\n":             "a fence four columns in, below two items on one line",
	"- Run this:\n    ```\ncat @x.md\n```\n": "a fence deeper than its item's text, with code that is not",
	"<b>**@docs/x.md*</b>\n":                 "emphasis that opens with more marks than it closes with",
	"<div\n\n@x.md\n":                        "a tag with no >",
	"- a\n  *\n`cat @x.md now`\n":            "an empty bullet, then a line at the margin",
}

// The rows are what Claude Code 2.1.358 loaded, observed on 2026-12-25 (docs/doctor/claude-code-imports.md). To check a
// newer version, record its rows and see which of these fail.
var _ = Describe("which files an instruction file imports, as Claude Code 2.1.358 loaded them (consensus panel round 22)", func() {
	observed := readObservedImports()

	for _, row := range observed.Texts {
		It(fmt.Sprintf("%s: %q", row.About, row.Text), func() {
			got := importedFiles(runOnce(doctor.Input{FS: row.tree()}))

			if reason, found := readOtherwise[row.Text]; found {
				Expect(got).NotTo(Equal(sorted(row.Loaded)), "this row agrees now: take it off the list for "+reason)
				return
			}
			Expect(got).To(Equal(sorted(row.Loaded)))
		})
	}

	for _, row := range observed.Trees {
		It(row.About, func() {
			got := row.imported(importedFiles(runOnce(doctor.Input{FS: row.tree()})))

			Expect(got).To(Equal(row.imported(row.Loaded)))
		})
	}

	It("a file whose extension is on Claude Code's list", func() {
		report := runOnce(doctor.Input{FS: filesNamed(observed.LoadedExtensions)})

		Expect(importedFiles(report)).To(HaveLen(len(observed.LoadedExtensions)))
		expectNoFindings(report)
	})

	It("no file with any other extension", func() {
		report := runOnce(doctor.Input{FS: filesNamed(observed.ExtensionsNotLoaded)})

		Expect(importedFiles(report)).To(BeEmpty())
	})

	It("names the version and date it was checked on in the spec", func() {
		spec, err := os.ReadFile("../../docs/doctor/spec.md")
		Expect(err).NotTo(HaveOccurred())

		Expect(string(spec)).To(ContainSubstring("Claude Code " + observed.ClaudeCode + ", observed on " + observed.Observed))
	})
})
