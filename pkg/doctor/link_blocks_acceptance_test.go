package doctor_test

import (
	"strings"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Which text is code or a comment, where no link is read (AC-10.2, docs/doctor/spec.md, \"References\")", func() {
	DescribeTable("a link in code, however the code is written, gives no finding",
		func(content string) {
			Expect(brokenIn(agentsTree(content, nil))).To(BeEmpty())
		},
		Entry("a fence indented four spaces under a numbered step", "1. Add an entry:\n\n    ```md\n    [a](gone.md)\n    ```\n"),
		Entry("a fence right after the numbered step's text", "1. Add an entry:\n    ```md\n    [a](gone.md)\n    ```\n"),
		Entry("a fence indented by a tab under a bullet", "- Add an entry:\n\n\t```md\n\t[a](gone.md)\n\t```\n"),
		Entry("a tilde fence under a numbered step", "1. Add an entry:\n\n    ~~~\n    [a](gone.md)\n    ~~~\n"),
		Entry("a fence in a nested bullet", "- a\n  - b:\n\n    ```md\n    [a](gone.md)\n    ```\n"),
		Entry("a fence in a nested bullet, indented further", "- a\n  - b:\n\n      ~~~\n      [a](gone.md)\n\n      [b](gone.md)\n      ~~~\n"),
		Entry("a fence in a block quote", "> ```md\n> [a](gone.md)\n> ```\n"),
		Entry("a fence in a block quote with no space after its mark", ">~~~\n>[a](gone.md)\n>~~~\n"),
		Entry("a fence in a bullet in a block quote", "> - x\n>\n>   ~~~\n>   [a](gone.md)\n>   ~~~\n"),
		Entry("a fence on the bullet's own line", "- ```md\n  [a](gone.md)\n  ```\n"),
		Entry("a fence on a numbered item's own line, in a bullet's", "- 1) ~~~\n     [a](gone.md)\n     ~~~\n"),
		Entry("a fence that a longer one closes", "```\n[a](gone.md)\n`````\n"),
		Entry("a fence that a shorter one does not close", "````\n```\n[a](gone.md)\n````\n"),
		Entry("a fence that the other character does not close", "~~~\n```\n[a](gone.md)\n~~~\n"),
		Entry("a fence that a line with text after the marks does not close", "```\n``` md\n[a](gone.md)\n```\n"),
		Entry("a fence that never closes", "```md\n[a](gone.md)\n\n[b](gone.md)\n"),
		Entry("a fence with a blank line in it, whose blanks are CRLF", "```\r\n\r\n[a](gone.md)\r\n```\r\n"),
		Entry("a code span in two backticks", "Write `` `[a](gone.md)` `` here.\n"),
		Entry("a code span over two lines", "Write `[a](gone.md)\nand more` here.\n"),
		Entry("a code span over two lines of a block quote", "> Write `x\n> [a](gone.md)` here.\n"),
		Entry("a code span whose text holds a longer run of backticks", "`x `` [a](gone.md)`\n"),
		Entry("a code span whose text ends in a backslash, which escapes nothing in code", "`x\\` and `[a](gone.md)`\n"),
		Entry("a code span after a comment that holds a backtick", "x <!-- it`s --> Write `[a](gone.md)`\n"),
		Entry("a code span after a comment that starts its line and holds a backtick", "<!-- it`s --> Write `[a](gone.md)`\n"),
		Entry("an indented block", "Like this:\n\n    [a](gone.md)\n"),
		Entry("an indented block with a blank line in it", "Like this:\n\n    x\n\n\n    [a](gone.md)\n"),
		Entry("a block indented by a tab", "Like this:\n\n\t[a](gone.md)\n"),
		Entry("a block indented by a space and a tab", "Like this:\n\n \t[a](gone.md)\n"),
		Entry("an indented block at the start of the file", "    [a](gone.md)\n"),
		Entry("an indented block right after a heading", "# Example\n    [a](gone.md)\n"),
		Entry("an indented block right after an underlined heading", "Example\n---\n    [a](gone.md)\n"),
		Entry("an indented block right after a rule", "x\n\n* * *\n    [a](gone.md)\n"),
		Entry("an indented block right after a fence", "```\n```\n    [a](gone.md)\n"),
		Entry("an indented block right after a comment", "<!-- example -->\n    [a](gone.md)\n"),
		Entry("an indented block in a numbered step", "1. Like this:\n\n       [a](gone.md)\n"),
		Entry("an indented block in a block quote", "> Like this:\n>\n>     [a](gone.md)\n"),
		Entry("an indented block on a bullet's own line", "-     [a](gone.md)\n"),
		Entry("an indented block after a bullet with no text and a blank line, which end it", "-\n\n     [a](gone.md)\n"),
		Entry("an indented block in a bullet, by a tab and two spaces", "- x\n\n\t  [a](gone.md)\n"),
		Entry("an indented block whose text starts with >, right after a block quote", "> # x\n    > [a](gone.md)\n"),
		Entry("an indented block whose text reads as a bullet", "x\n\n    - [a](gone.md)\n"),
		Entry("an indented block after a line that a - with no space starts", "-x\n\n    [a](gone.md)\n"),
		Entry("an indented block on the line of a second numbered item", "1. a\n2.     [a](gone.md)\n"),
		Entry("a fence whose marks indented by four spaces do not close it", "```\n    ```\n[a](gone.md)\n```\n"),
		Entry("a <pre> block with an end tag that is not whole", "<pre>\n</pre x\n[a](gone.md)\n</pre>\n"),
		Entry("a <pre> block", "<pre>\n[a](gone.md)\n\n[b](gone.md)\n</pre>\n"),
		Entry("a <pre> block with an attribute, in upper case", "  <PRE class=\"x\">\n[a](gone.md)\n</PRE>\n"),
		Entry("a <pre> block on one line", "<pre>[a](gone.md)</pre>\n"),
		Entry("a <pre> that ends its line", "<pre\nclass=x>[a](gone.md)</pre>\n"),
		Entry("a <pre> block right after text", "x\n<pre>\n[a](gone.md)\n</pre>\n"),
		Entry("a <pre> block in a bullet", "- <pre>\n  [a](gone.md)\n  </pre>\n"),
		Entry("a <pre> block that never closes", "<pre>\n[a](gone.md)\n"),
		Entry("a <script> block", "<script>\nx = `[a](gone.md)`\n</script>\n"),
		Entry("a <style> block", "<style>\n/* [a](gone.md) */\n</style>\n"),
		Entry("a <textarea> block", "<textarea>\n\n[a](gone.md)\n</textarea>\n"),
		Entry("a comment that starts a line and never ends, which a renderer shows nothing after", "<!-- [a](gone.md)\n\n[b](gone.md)\n"),
		Entry("a comment that starts a line in a bullet", "- <!-- x\n\n  [a](gone.md) -->\n"),
		Entry("a second comment on the line that ends one", "<!-- a --> <!-- b\n\n[a](gone.md) -->\n"),
		Entry("a comment over two lines of a paragraph", "x <!-- a\n[a](gone.md) -->\n"),
		Entry("a line indented four columns after the text that follows a comment (panel round 19, Q3)", "<!-- x --> See this:\n    [a](gone.md)\n"),
		Entry("the same, after a comment over two lines", "<!--\nx --> See this:\n    [a](gone.md)\n"),
		Entry("the same, in a bullet", "- <!-- x --> See this:\n\n      [a](gone.md)\n"),
		Entry("a fence on a numbered item's line, right after text", "x\n1. ```\n   [a](gone.md)\n   ```\n"),
		Entry("a tilde fence whose first line holds backticks", "~~~ `x`\n[a](gone.md)\n~~~\n"),
		Entry("an indented block right after a rule of dashes", "---\n    [a](gone.md)\n"),
		Entry("an indented block right after a comment that ends a paragraph", "x\n<!-- c -->\n    [a](gone.md)\n"),
		Entry("an indented block right after an underlined heading, by one dash", "x\n-\n    [a](gone.md)\n"),
		Entry("an indented block right after a rule of _", "___\n    [a](gone.md)\n"),
		Entry("a fence on the line of a bullet marked with +", "+ ```\n  [a](gone.md)\n  ```\n"),
		Entry("a fence on the line of an item whose number has nine digits", "123456789. ```\n           [a](gone.md)\n           ```\n"),
		Entry("a fence four spaces after a bullet's mark", "-    ```\n     [a](gone.md)\n     ```\n"),
		Entry("a comment that holds --", "x <!-- a -- [a](gone.md) -->\n"),
	)

	DescribeTable("a link beside code or a comment is read",
		func(content string) {
			Expect(brokenIn(agentsTree(content, nil))).To(Equal([]string{"gone.md"}))
		},
		Entry("a second paragraph of a numbered step, which four spaces do not make code", "1. Step\n\n    See [a](gone.md)\n"),
		Entry("a second paragraph of a bullet, after a tab", "- Step\n\n\tSee [a](gone.md)\n"),
		Entry("a second paragraph of a bullet in a bullet", "- a\n  - b\n\n    [a](gone.md)\n"),
		Entry("a paragraph's next line, however far it is indented", "Like this:\n      [a](gone.md)\n"),
		Entry("a bullet's next line, indented less than its text", "- Like\n[a](gone.md)\n"),
		Entry("a block quote's next line, with no mark", "> Like\n[a](gone.md)\n"),
		Entry("a block quote's next line, with no mark and four spaces", "> Like\n    [a](gone.md)\n"),
		Entry("after a fence in a bullet that ends with its bullet", "- ```\n  x\n\n[a](gone.md)\n"),
		Entry("after a fence in a block quote that ends with its quote", "> ```\n> x\n[a](gone.md)\n"),
		Entry("after a numbered step's fence", "1. x\n\n    ```\n    [a](x.md)\n    ```\n\n    [a](gone.md)\n"),
		Entry("after a fence that a longer one closes", "```\n[a](x.md)\n````\n[a](gone.md)\n"),
		Entry("after three backticks that hold one more, which open a code span and no fence", "``` x ``` [a](gone.md)\n"),
		Entry("after three backticks with a backtick after them, whose line opens no fence", "``` a`b\n\n[a](gone.md)\n"),
		Entry("after an indented block", "x\n\n    [a](x.md)\n\n[a](gone.md)\n"),
		Entry("after a bullet with no text and a blank line, which end it", "-\n\n  [a](gone.md)\n"),
		Entry("in a bullet whose first line has no text", "-\n  [a](gone.md)\n"),
		Entry("an unpaired backtick before it", "a ` b [a](gone.md)\n"),
		Entry("backtick runs of two lengths around it", "a ` b [a](gone.md) `` c\n"),
		Entry("backticks in two paragraphs around it", "a ` b\n\n[a](gone.md) ` c\n"),
		Entry("a backtick in a bullet and one in the next around it", "- a ` b [a](gone.md)\n- c ` d\n"),
		Entry("a backtick in a heading and one in its text around it", "# a ` [a](gone.md)\nc ` d\n"),
		Entry("a backtick above an underlined heading's line and one below it", "a ` [a](gone.md)\n===\nc ` d\n"),
		Entry("a backtick above a rule and one below it", "a ` [a](gone.md)\n***\nc ` d\n"),
		Entry("an escaped backtick before it", "\\` [a](gone.md) `\n"),
		Entry("a comment that holds a backtick before it, and code after it", "<!-- don`t --> see [a](gone.md) and `x`\n"),
		Entry("after a comment on a line of its own", "<!-- [a](x.md)\n-->\n[a](gone.md)\n"),
		Entry("after a comment's end, on its line", "<!-- [a](x.md)\n--> [a](gone.md)\n"),
		Entry("after an empty comment", "<!--> [a](gone.md) -->\n"),
		Entry("after an empty comment with a dash more", "x <!---> [a](gone.md) -->\n"),
		Entry("a comment that starts in a paragraph and never ends", "x <!-- [a](gone.md)\n"),
		Entry("a comment that starts in a paragraph and ends in the next", "x <!-- [a](gone.md)\n\ny -->\n"),
		Entry("a link whose text holds a comment", "[a <!-- ]( --> b](gone.md)\n"),
		Entry("after a <pre> block", "<pre>\n[a](x.md)\n</pre>\n[a](gone.md)\n"),
		Entry("in a <pre> that starts inside a line, as CommonMark reads it", "x <pre>[a](gone.md)</pre>\n"),
		Entry("in a tag whose name only starts with pre", "<preview>\n\n[a](gone.md)\n"),
		Entry("in a <div>, after a blank line", "<div>\n\n[a](gone.md)\n\n</div>\n"),
		Entry("in a <div>, with no blank line", "<div>\n[a](gone.md)\n</div>\n"),
		Entry("right before a fence", "[a](gone.md)\n```\n[b](x.md)\n```\n"),
		Entry("in a heading", "### [a](gone.md) ###\n"),
		Entry("a line after seven #, which make no heading, so four spaces go on a paragraph", "####### x\n    [a](gone.md)\n"),
		Entry("a line after a # with no space, which makes no heading", "#x\n    [a](gone.md)\n"),
		Entry("a line after dashes with text after them, which underline nothing", "x\n-- y\n    [a](gone.md)\n"),
		Entry("a line after = below a block quote, which underlines nothing outside it", "> x\n===\n    [a](gone.md)\n"),
		Entry("a line after two *, which are two bullets and no rule", "* *\n    [a](gone.md)\n"),
		Entry("a line after a * with no text, which starts no bullet inside a paragraph", "x\n*\n      [a](gone.md)\n"),
		Entry("a number of ten digits, which starts no list", "1234567890.     [a](gone.md)\n"),
		Entry("a bullet's paragraph after three spaces and a tab, which reach column 4", "- x\n\n   \t[a](gone.md)\n"),
		Entry("a block quote's text after four spaces, the first of which is its mark's", ">    [a](gone.md)\n"),
		Entry("a later paragraph of a bullet whose first line has no text", "-\n  x\n\n     [a](gone.md)\n"),
		Entry("after a <pre> block on one line", "<pre>x</pre>\n[a](gone.md)\n"),
		Entry("a paragraph's next line, one line after the text that follows a comment", "<!-- x --> See\nthis:\n    [a](gone.md)\n"),
		Entry("with a title that holds parentheses", "[a](gone.md \"see (here)\")\n"),
		Entry("after struck-out text at the start of a line, which opens no fence", "~~old~~ see [a](gone.md)\n"),
		Entry("in a later paragraph of a bullet marked with *", "* x\n\n    [a](gone.md)\n"),
		Entry("backtick runs of two lengths around it, the longer first", "a `` b [a](gone.md) ` c\n"),
		Entry("after a fence in a block quote that a blank line ends", "> ```\n> x\n\n> [a](gone.md)\n"),
		Entry("a number that starts no list inside a paragraph", "In\n2026.     [a](gone.md)\n"),
	)

	DescribeTable("a link that goes on over the lines of a list item or a block quote",
		func(content, target string, line, column int) {
			found := findingsOf(runOnce(doctor.Input{FS: agentsTree(content, nil)}), brokenReference)

			Expect(found).To(HaveLen(1))
			Expect(found[0].Subject.Text).To(Equal(target))
			Expect([]int{found[0].Range.StartLine, found[0].Range.StartColumn, found[0].Range.EndLine, found[0].Range.EndColumn}).
				To(Equal([]int{line, column, line, column + len(target)}))
			Expect(found[0].Evidence.Text).To(Equal("[a\nb](" + target + ")"))
		},
		Entry("a block quote, whose marks are not part of it", "x\n\n> [a\n> b](gone.md)\n", "gone.md", 4, 6),
		Entry("a bullet", "- [a\n  b](gone.md)\n", "gone.md", 2, 6),
		Entry("a block quote, CRLF", "> [a\r\n> b](gone.md)\r\n", "gone.md", 2, 6),
	)

	It("goes on with a link in a line of a block quote that has no mark", func() {
		Expect(brokenIn(agentsTree("> [a\nb](gone.md)\n", nil))).To(Equal([]string{"gone.md"}))
	})

	It("finds a target that stands on the next line of a block quote", func() {
		Expect(brokenIn(agentsTree("> [a](\n> gone.md\n> \"a\n> title\")\n", nil))).To(Equal([]string{"gone.md"}))
	})

	// Panel round 19, Q4, is open: until it is decided, a line nested too deep is code.
	DescribeTable("a line nested 32 lists or quotes deep is read, and one nested deeper is code (panel round 19, Q4)",
		func(content string, broken ...string) {
			Expect(brokenIn(agentsTree(content, nil))).To(ConsistOf(broken))
		},
		Entry("32 quotes", strings.Repeat("> ", 32)+"[a](gone.md)\n", "gone.md"),
		Entry("33 quotes", strings.Repeat("> ", 33)+"[a](gone.md)\n"),
		Entry("32 bullets", strings.Repeat("- ", 32)+"[a](gone.md)\n", "gone.md"),
		Entry("33 bullets", strings.Repeat("- ", 33)+"[a](gone.md)\n"),
		Entry("a 33rd bullet in 32 quotes", strings.Repeat("> ", 32)+"- [a](gone.md)\n"),
		Entry("a later line of the 33rd", strings.Repeat("> ", 33)+"x\n"+strings.Repeat("> ", 33)+"\n"+strings.Repeat("> ", 33)+"[a](gone.md)\n"),
		Entry("a line after them that is nested 32 deep", strings.Repeat("> ", 33)+"[a](x.md)\n"+strings.Repeat("> ", 32)+"\n"+strings.Repeat("> ", 32)+"[a](gone.md)\n", "gone.md"),
		Entry("a line after them that is not nested", strings.Repeat("> ", 40)+"[a](x.md)\n\n[a](gone.md)\n", "gone.md"),
	)

	DescribeTable("a block that frontmatter leaves open ends with it (review round 2, R2-L1)",
		func(frontmatter string) {
			Expect(brokenIn(agentsTree("---\n"+frontmatter+"---\n\nSee [a](gone.md)\n", nil))).To(Equal([]string{"gone.md"}))
		},
		Entry("a fence", "description: |\n  ```sh\n  go test\n"),
		Entry("a <pre>", "description: |\n  <pre>\n  x\n"),
		Entry("a comment", "description: |\n  <!-- x\n"),
		Entry("a fence in a list", "x:\n  - ~~~\n"),
		Entry("a fence, in frontmatter that does not parse", "description: *x\n```\n"),
	)

	It("reads a line after frontmatter as a line of the body, which four spaces make code", func() {
		Expect(brokenIn(agentsTree("---\nname: x\n---\n    [a](gone.md)\n", nil))).To(BeEmpty())
	})

	It("ends no block at a --- that closes no frontmatter", func() {
		Expect(brokenIn(agentsTree("x\n\n```\n---\n[a](gone.md)\n```\n", nil))).To(BeEmpty())
	})
})
