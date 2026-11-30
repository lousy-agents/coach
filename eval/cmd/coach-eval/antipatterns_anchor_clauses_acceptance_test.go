package main_test

import (
	"os"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// Whether a Markdown heading has an anchor is what GitHub renders, which is CommonMark plus GitHub's slug: front matter
// is a table and not text, and a line of dashes makes a heading only under a paragraph (GitHub issue #1035). Each row is a
// document and a basis into it; the expectation is what GitHub renders.
var _ = Describe("coach-eval antipatterns: a docs basis's anchor is a heading GitHub renders (GitHub issue #1035)", func() {
	var fixtures, repository string

	BeforeEach(func() {
		fixtures = GinkgoT().TempDir()
		repository = GinkgoT().TempDir()
		Expect(os.MkdirAll(filepath.Join(repository, "docs"), 0o755)).To(Succeed())
	})

	run := func(document, anchor string) generateOutcome {
		Expect(os.WriteFile(filepath.Join(repository, "docs", "doc.md"), []byte(document), 0o644)).To(Succeed())
		expect := expectedWith(`"confidence":"low","basis":"docs/doc.md#` + anchor + `"`)
		writeFixture(fixtures, "reset", expect, variantFiles(reportWithAttributes(reportedSignal{"low", adviceReported}), nil), variantFiles(reportOf(), nil))
		return runAntipatterns(fixtures, cannedCoach(), "--repo", repository)
	}

	const frontMatter = "---\ntitle: Reference\nchanges: \"restructured and condensed\"\n---\n\n"

	DescribeTable("accepts the anchor of a heading GitHub renders",
		func(document, anchor string) {
			Expect(run(document, anchor).exitCode).To(Equal(0))
		},
		Entry("a heading after front matter", frontMatter+"# Real heading\n", "real-heading"),
		Entry("a setext heading after front matter", frontMatter+"Title\n=====\n", "title"),
		Entry("a paragraph and a line of dashes after front matter", frontMatter+"Para text\n---\n", "para-text"),
		Entry("a heading after a line of dashes that never closes, which is a thematic break", "---\n# Heading after an unclosed block\n", "heading-after-an-unclosed-block"),
		Entry("a block of dashes that does not start the file, which is no front matter", "\n---\ntitle: x\n---\n", "title-x"),
		Entry("a line of dashes under a paragraph in a file that does not start with dashes", "Intro line\n---\n", "intro-line"),
		Entry("a heading on the line right after the closing dashes", "---\nkey: v\n---\n# Heading\n", "heading"),
		Entry("a block whose opening line is indented by a space, which is a thematic break and not front matter", " ---\ntitle: x\n---\n", "title-x"),
		Entry("a heading after front matter whose fences have a trailing space", "--- \nkey: v\n---\n# Heading\n", "heading"),
		Entry("a block that opens with three dashes and is closed by four, which does not close it", "---\nkey: v\n----\n", "key-v"),
		Entry("a block that opens with four dashes, which is a thematic break and not front matter", "----\ntitle: x\n----\n", "title-x"),
		Entry("a heading on the line right after the front matter closes", "---\nkey: v\n---\n# Heading\n", "heading"),
		Entry("a line of dashes that is indented, which does not open front matter", " ---\nkey: v\n---\n# Heading\n", "key-v"),
	)

	DescribeTable("refuses what GitHub does not render as a heading",
		func(document, anchor string) {
			outcome := run(document, anchor)

			Expect(outcome.exitCode).To(Equal(2), outcome.stderr)
			Expect(outcome.stderr).To(ContainSubstring(anchor))
		},
		Entry("the last lines of front matter read as a heading by the line of dashes that closes it", frontMatter+"# Real heading\n", "title-reference-changes-restructured-and-condensed"),
		Entry("front matter in a file with Windows line ends", "---\r\ntitle: Reference\r\n---\r\n\r\n# Real heading\r\n", "title-reference"),
		Entry("front matter whose opening line has a trailing space", "--- \nkey: v\n---\n", "key-v"),
		Entry("front matter whose opening line has a trailing tab", "---\t\nkey: v\n---\n", "key-v"),
		Entry("front matter whose closing line has a trailing space", "---\nkey: v\n--- \n", "key-v"),
		Entry("front matter whose closing line has a trailing tab", "---\nkey: v\n---\t\n", "key-v"),
		Entry("a # comment inside front matter", "---\n# a yaml comment\nkey: v\n---\n", "a-yaml-comment"),
		Entry("a line of dashes with a trailing space, which opens front matter", "--- \nkey: v\n---\n# Heading\n", "key-v"),
		Entry("a lone line of dashes, which is a thematic break and not a heading with an empty anchor", "# Title\n\n---\n\n---\n", "-1"),
		Entry("a quote and a line of dashes", "> quote\n---\n", "-quote"),
		Entry("a list item and a line of dashes", "1. item\n---\n", "1-item"),
		Entry("a tab-indented line and a line of dashes, which is indented code", "\tindented line\n---\n", "indented-line"),
	)
})
