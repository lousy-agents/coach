package doctor_test

import (
	"fmt"
	"os"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// The rows are what Claude Code 2.1.358 loaded, observed on 2026-12-25 (docs/doctor/claude-code-imports.md). To check a
// newer version, record its rows and see which of these fail.
var _ = Describe("which files an instruction file imports, as Claude Code 2.1.358 loaded them (consensus panel round 22)", func() {
	observed := readObservedImports()

	// To doctor only a line feed ends a line (DR-10), where Claude Code ends one at a carriage return alone too.
	differs := map[string]string{
		"a\r\r    @x.md\r":       "DR-10",
		"```\na\r```\r\n@x.md\n": "DR-10",
		// Far from anything people write, and listed in docs/doctor/claude-code-imports.md.
		"a < b **c *@x.md* > d** e\n":            "emphasis in bold that a > ends",
		"1.   - a\n    ```\n@x.md\n":             "a fence four columns in, below two items on one line",
		"- Run this:\n    ```\ncat @x.md\n```\n": "a fence deeper than its item's text, with code that is not",
		"<div\n\n@x.md\n":                        "a tag with no >",
		"- a\n  *\n`cat @x.md now`\n":            "an empty bullet, then a line at the margin",
	}

	for _, row := range observed.Texts {
		It(fmt.Sprintf("%s: %q", row.About, row.Text), func() {
			got := importedFiles(runOnce(doctor.Input{FS: row.tree()}))

			if reason, found := differs[row.Text]; found {
				Expect(got).NotTo(Equal(sorted(row.Loaded)), "this row agrees now: take it off the list for "+reason)
				return
			}
			Expect(got).To(Equal(sorted(row.Loaded)))
		})
	}

	// What the report does not say yet, or never will, of a file that is there and that Claude Code does not load.
	unsaid := map[string]string{
		"ビルドは @Makefile。\n":                "a mark after a name with no extension (#1468)",
		"@docs/x.md's rules\n":             "letters after an apostrophe (#1468)",
		"详见 `@docs/x.md`。\n":               "code",
		"\"`@docs/x.md`\"\n":               "code",
		"- 详见 ` @docs/x.md。`\n":            "code",
		"详见 [规则](@docs/x.md)。\n":           "a link's address",
		"&quot;@docs/x.md&quot;\n":         "a quote written as &quot;",
		"see &quot;the @docs/x.md&quot;\n": "a quote written as &quot;",
	}

	for _, row := range observed.Texts {
		if row.About != "text that touches a path" || len(row.Loaded) > 0 {
			continue
		}
		It(fmt.Sprintf("says so where text that touches a path keeps it from loading (#1487): %q", row.Text), func() {
			said := subjectsOf(runOnce(doctor.Input{FS: row.tree()}), malformedImport)

			if unsaid[row.Text] != "" {
				Expect(said).To(BeEmpty(), "this row has a finding now: take it off the list for "+unsaid[row.Text])
				return
			}
			Expect(said).NotTo(BeEmpty())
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
