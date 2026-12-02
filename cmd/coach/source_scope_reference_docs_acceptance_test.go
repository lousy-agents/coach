package main

import (
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// scopeSectionText is the CLI contract's --scope text, read raw: from the default-scope sentence to the next level-2
// heading. documentText collapses the newlines the heading is cut at, so it is not used here.
func scopeSectionText() string {
	GinkgoHelper()
	_, afterDefault, found := strings.Cut(repositoryText("docs/cli-codesignal.md"), "Default `--scope` is `production`.")
	Expect(found).To(BeTrue(), "the default-scope sentence is missing")
	section, _, _ := strings.Cut(afterDefault, "\n## ")
	Expect(section).NotTo(ContainSubstring("What you should see"), "the --scope section runs past its heading")
	return section
}

var _ = Describe("the CLI contract names each source_scope value and each coverage reason the code emits, in the right container (#972)", func() {
	It("says each signal carries one of the four source_scope values", func() {
		Expect(scopeSectionText()).To(ContainSubstring("Each signal carries `source_scope`, one of `production`, `test_only`, `unknown`, or `excluded`."))
	})

	It("says coverage.excluded groups the files left out by reason (test_only or excluded) and by language", func() {
		Expect(scopeSectionText()).To(ContainSubstring("`coverage.excluded` counts the files left out of the analysis, grouped by `reason` (`test_only` or `excluded`) and by `language`."))
	})

	It("says where excluded applies under --build-target, and what a Go file without one is", func() {
		Expect(scopeSectionText()).To(ContainSubstring("`excluded` marks a Go file outside the production set of the `--build-target` you name; without `--build-target`, such a file is `unknown`."))
	})

	It("says unsupported-language files are counted under coverage.unsupported, not coverage.excluded, and are diagnostics under --base", func() {
		Expect(scopeSectionText()).To(ContainSubstring("Files in a language Coach does not analyze are counted under `coverage.unsupported` in `--baseline`, with reason `unsupported_language` and the file extension in `language`; under `--base`, each is a diagnostic of kind `unsupported_language`."))
	})

	It("says a Go or TypeScript file under a directory named testdata is excluded, left out under production and labelled excluded under all (#1080)", func() {
		Expect(scopeSectionText()).To(ContainSubstring("A Go, TypeScript or TSX file with a directory named `testdata` in its path is `excluded` whatever the build target or tsconfig says, because the Go tool and the project analysis leave such directories out: `--scope production` counts it in `coverage.excluded` and does not analyze it, and `--scope all` analyzes it with that label."))
	})
})
