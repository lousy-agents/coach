package main

import (
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/internal/codesignalcli/sourcescope"
)

// scopeSectionText is the CLI contract's --scope text: from the default-scope sentence to the next level-2 heading.
func scopeSectionText() string {
	GinkgoHelper()
	_, afterDefault, found := strings.Cut(documentText("docs/cli-codesignal.md"), "Default `--scope` is `production`.")
	Expect(found).To(BeTrue(), "the default-scope sentence is missing")
	section, _, _ := strings.Cut(afterDefault, "\n## ")
	return section
}

var _ = Describe("the CLI contract names each source_scope value and each coverage.excluded reason the code emits (#972)", func() {
	It("names every source_scope value the classifier assigns", func() {
		section := scopeSectionText()

		for _, value := range []string{sourcescope.Production, sourcescope.TestOnly, sourcescope.Excluded, sourcescope.Unknown} {
			Expect(section).To(ContainSubstring("`"+value+"`"), "the --scope text does not name the source_scope value %s", value)
		}
	})

	It("names coverage.excluded and each reason it groups by, with the language field holding the extension for unsupported files", func() {
		section := scopeSectionText()

		Expect(section).To(ContainSubstring("`coverage.excluded`"))
		for _, reason := range []string{sourcescope.TestOnly, sourcescope.Excluded, "unsupported_language"} {
			Expect(section).To(ContainSubstring("`"+reason+"`"), "the --scope text does not name the coverage.excluded reason %s", reason)
		}
		Expect(section).To(ContainSubstring("the file extension in `language`"))
	})
})
