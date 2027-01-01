package noshow_test

import (
	"context"
	"fmt"
	"strings"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/noshow"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// maxBlock is how much frontmatter Claude Code reads, and maxFile how long an agent file may be.
const maxBlock, maxFile = 65536, 1 << 20

// filled returns keys that name paths and see, then as many of unit as frontmatter of maxBlock bytes has room for.
func filled(unit string) string {
	keys := "paths: src/**\nsee: docs/a.md\n"
	return keys + strings.Repeat(unit, (maxBlock-len(keys)-1)/len(unit))
}

// numbered is filled with a unit that holds its number.
func numbered(format string) string {
	var b strings.Builder
	b.WriteString("paths: src/**\n")
	for i := 0; b.Len() < maxBlock-40; i++ {
		fmt.Fprintf(&b, format, i)
	}
	return b.String()
}

func aliasBomb(levels, width int) string {
	b := "a0: &a0 [x]\n"
	for i := 1; i <= levels; i++ {
		b += fmt.Sprintf("a%d: &a%d [%s*a%d]\n", i, i, strings.Repeat(fmt.Sprintf("*a%d, ", i-1), width-1), i-1)
	}
	return b + fmt.Sprintf("paths: *a%d\n", levels)
}

// hostileBlocks are frontmatters made to cost a YAML parser, or a reader of patterns, as much as they can.
var hostileBlocks = []TableEntry{
	Entry("an alias bomb", aliasBomb(9, 9)),
	Entry("an alias bomb of few aliases", aliasBomb(5, 2)),
	Entry("a merge bomb", "a: &a {<<: {paths: x}}\nb: &b {<<: [*a, *a, *a]}\nc: &c {<<: [*b, *b, *b]}\n<<: [*c, *c, *c]\n"),
	Entry("a list that holds itself", "paths: &a [*a]\n"),
	Entry("a mapping that holds itself", "x: &a\n  y: *a\npaths: b\n"),
	Entry("lists nested deep, left open", filled("[")),
	Entry("lists nested deep", "paths: "+strings.Repeat("[", 32000)+"a"+strings.Repeat("]", 32000)+"\n"),
	Entry("mappings nested deep", filled("{a: ")),
	Entry("list items nested deep", "paths:\n  "+strings.Repeat("- ", 32000)+"a\n"),
	Entry("complex keys nested deep", filled("? ")),
	Entry("one long value", "paths: "+strings.Repeat("a", maxBlock-20)+"\n"),
	Entry("one long quoted value of escapes", "paths: \""+strings.Repeat(`\u00e9`, 10000)+"\"\n"),
	Entry("one value over many lines", "paths: a\n"+strings.Repeat(" a\n", 21000)),
	Entry("many keys", numbered("k%d: 1\n")),
	Entry("many anchors", numbered("k%d: &a%[1]d 1\n")),
	Entry("one key again and again", filled("see: a\n")),
	Entry("many list items", "paths:\n"+strings.Repeat("- a\n", 16000)),
	Entry("many items in a flow list", "paths: ["+strings.Repeat("a,", 32000)+"]\n"),
	Entry("many pairs in a flow list", "paths: ["+strings.Repeat("a: b,", 13000)+"]\n"),
	Entry("many items in a flow list on one line behind much white space", "paths: [\n"+strings.Repeat(" ", 32000)+strings.Repeat("a,", 16000)+"]\n"),
	Entry("lists used as keys, below much of another list", "paths: "+strings.Repeat("[", 990)+strings.Repeat(",", 59000)+strings.Repeat("]: b", 989)+"]\n"),
	Entry("lists used as keys, no deeper than noshow reads", "paths: "+strings.Repeat("[", 16)+strings.Repeat(",", 65000)+strings.Repeat("]: b", 15)+"]\n"),
	Entry("many empty lists on one line", "paths:\n- "+strings.Repeat("[]", 32700)+"\n"),
	Entry("many question marks before the key on one line", "x: "+strings.Repeat("? paths", 9000)+"\n"),
	Entry("many documents", filled("...\na\n")),
	Entry("many ends of documents", filled("...\n")),
	Entry("many comments", filled("# c\n")),
	Entry("many blank lines", filled("\n")),
	Entry("many lines that need quotes", filled("x: a: b\n")),
	Entry("many lines that need quotes, CRLF", filled("x: a: b\r\n")),
	Entry("many flow lists on lines of their own, one broken", "paths: a\nx: a: b\n"+strings.Repeat("y: [a]\n", 9000)),
	Entry("many backslashes to double", "paths: a: "+strings.Repeat(`\`, 60000)+"\n"),
	Entry("many tabs", "paths: a: b\n"+strings.Repeat("\t", 60000)+"x\n"),
	Entry("many opening quotes", filled("\"\n")),
	Entry("invalid UTF-8", "paths: \""+strings.Repeat("\xff", maxBlock-20)+"\"\n"),
	Entry("NUL bytes", filled("\x00")),
	Entry("control characters", "paths: "+strings.Repeat("\x01", maxBlock-20)+"\n"),
	Entry("braces with very many results", `paths: "`+strings.Repeat("{a,b}", 13000)+"\"\n"),
	Entry("one pair of braces with very many long results", `paths: "`+strings.Repeat("p", 20000)+"{"+strings.Repeat("a,", 20000)+"}\"\n"),
	Entry("many patterns with many results each", "paths: \""+strings.Repeat("{a,b}{a,b}{a,b}{a,b}{a,b}{a,b}{a,b}{a,b}{a,b}{a,b}{a,b}{a,b},", 1000)+"\"\n"),
	Entry("braces nested deep", `paths: "`+strings.Repeat("{a,", 16000)+"a"+strings.Repeat("}", 16000)+"\"\n"),
	Entry("braces left open", `paths: "`+strings.Repeat("{", 60000)+"\"\n"),
	Entry("braces with nothing in them", `paths: "`+strings.Repeat("{}", 30000)+"\"\n"),
	Entry("very many patterns", `paths: "`+strings.Repeat("a,", 32000)+"\"\n"),
}

func hostileTree(block string) fstest.MapFS {
	content := file("---\n" + block + "\n---\n")
	return fstest.MapFS{rulePath: content, instructionPath: file("---\napplyTo: a\n" + strings.ReplaceAll(block, "paths:", "x:") + "\n---\n"), "AGENTS.md": content}
}

var _ = Describe("Frontmatter made to cost as much as it can (consensus panel round 22; issue #1463)", Serial, func() {
	DescribeTable("ends without a panic, says what it could not decide, and looks at its context at least every longestCheckGap",
		func(block string) {
			var report noshow.Report

			gap := longestGap(func(ctx context.Context) {
				var err error
				report, err = noshow.Run(ctx, noshow.Input{FS: hostileTree(block)})
				Expect(err).NotTo(HaveOccurred())
			}, func() {
				for _, fact := range report.Facts.RulePaths {
					Expect(len(fact.Values)).To(BeNumerically("<=", 100))
				}
			})

			Expect(gap).To(BeNumerically("<", longestCheckGap))
		},
		hostileBlocks,
	)

	DescribeTable("costs memory bounded by its own size", func(block string) {
		used := allocatedBy(func() { runOnce(noshow.Input{FS: hostileTree(block)}) })

		Expect(used).To(BeNumerically("<", 192<<20), "Claude Code's way with CR LF reads each value that needs quotes as YAML of its own, and the parser copies its queue of brackets as it grows")
	},
		hostileBlocks,
	)

	DescribeTable("looks at its context as often while it looks for where a key is written, in a file as long as it may be",
		func(path, key string, length int) {
			tree := fstest.MapFS{path: file("---\nx: " + strings.Repeat("? "+key, length/(len(key)+2)-10) + "\n---\n")}

			gap := longestGap(func(ctx context.Context) {
				_, err := noshow.Run(ctx, noshow.Input{FS: tree})
				Expect(err).NotTo(HaveOccurred())
			})

			Expect(gap).To(BeNumerically("<", longestCheckGap))
		},
		Entry("paths, in a rule", rulePath, "paths", maxFile), Entry("see, in another file", "AGENTS.md", "see", maxFile),
		Entry("applyTo, in a Copilot file as long as noshow compares with YAML", instructionPath, "applyTo", maxBlock),
	)

	It("ends when its context does, in the middle of one file's YAML", func() {
		tree := func(keys string) fstest.MapFS { return ruleTree("---\n" + keys + "---\n") }
		looksAt := func(tree fstest.MapFS) int64 {
			const many = 1 << 30
			ctx := newCountdownContext(many)
			_, err := noshow.Run(ctx, noshow.Input{FS: tree})
			Expect(err).NotTo(HaveOccurred())
			return many - ctx.looks.Load()
		}
		long := tree(numbered("k%d: [a, b]\n"))
		before, whole := looksAt(tree("")), looksAt(long)

		report, err := noshow.Run(newCountdownContext(int(before+whole)/2), noshow.Input{FS: long})

		Expect(whole).To(BeNumerically(">", before+2))
		Expect(err).To(MatchError(context.Canceled))
		Expect(report.Complete).To(BeFalse())
		Expect(report.Facts.RulePaths).To(BeEmpty())
	})
})

var _ = Describe("What YAML that noshow cannot decide says (issue #1463)", func() {
	DescribeTable("gives one notice that makes the run incomplete, with where the key is and what to do, and no finding",
		func(block string, reason noshow.NoticeReason, line int) {
			report := runOnce(noshow.Input{FS: ruleTree("---\n" + block + "---\n")})

			expectNoFindings(report)
			Expect(report.Facts.RulePaths).To(BeEmpty())
			Expect(report.Notices).To(HaveLen(1))
			Expect(report.Notices[0].Code).To(Equal(noshow.NoticeFrontmatterUnparsed))
			Expect(report.Notices[0].Incomplete).To(BeTrue())
			Expect(report.Notices[0].Detail.Reason).To(Equal(reason))
			Expect(report.Notices[0].Detail.Line).To(Equal(line))
			Expect(report.Notices[0].Detail.Column).To(Equal(1))
			Expect(report.Notices[0].Detail.Fix).NotTo(BeEmpty())
		},
		Entry("more aliases than Claude Code surely reads", "x: &a b\ny: ["+strings.Repeat("*a, ", 11)+"]\npaths: a.js\n", noshow.NoticeReason("too_many_aliases"), 4),
		Entry("an alias in long frontmatter", "x: &a "+strings.Repeat("b", 600)+"\npaths: *a\n", noshow.NoticeReason("too_many_aliases"), 3),
		Entry("lists nested deeper than noshow reads", "x: "+strings.Repeat("[", 1500)+strings.Repeat("]", 1500)+"\npaths: a.js\n", noshow.NoticeReason("too_deep"), 3),
		Entry("lists in brackets one deeper than noshow reads", "x: "+strings.Repeat("[", 17)+strings.Repeat("]", 17)+"\npaths: a.js\n", noshow.NoticeReason("too_deep"), 3),
		Entry("a character that noshow uses for its own ends", "x: \U0010f701\npaths: a.js\n", noshow.NoticeReason("unsupported_yaml"), 3),
		Entry("a comma that starts a value", "paths: ,a.js\n", noshow.NoticeReason("leading_comma"), 2),
	)

	DescribeTable("says so at the first reference key when only those are left open",
		func(frontmatter string, excludes string, line, findings int) {
			tree := ruleTree(frontmatter)
			tree[".claude/settings.json"] = file(`{"claudeMdExcludes": [` + excludes + `]}`)
			tree["docs/a.md"] = file("")

			report := runOnce(noshow.Input{FS: tree})

			Expect(findingsOf(report, unreadRulePaths)).To(HaveLen(findings))
			var lines []int
			for _, notice := range report.Notices {
				if notice.Code == noshow.NoticeFrontmatterUnparsed {
					lines = append(lines, notice.Detail.Line)
				}
			}
			if line == 0 {
				Expect(lines).To(BeEmpty())
			} else {
				Expect(lines).To(Equal([]int{line}))
			}
		},
		Entry("a rule that Claude Code cannot parse", "---\npaths: \"a\" b\nx: \"c\nsee: docs/a.md\n---\n", "", 4, 1),
		Entry("a rule that Claude Code cannot parse, with no reference", "---\npaths: \"a\n---\n", "", 0, 1),
		Entry("an excluded rule that Claude Code cannot parse", "---\npaths: \"a\" b\nx: \"c\nsee: docs/a.md\n---\n", `"**/rules/**"`, 4, 0),
		Entry("an excluded rule that noshow cannot decide", "---\npaths: ,a\nsee: docs/a.md\n---\n", `"**/rules/**"`, 3, 0),
		Entry("an excluded rule that noshow cannot decide, with no reference", "---\npaths: ,a\n---\n", `"**/rules/**"`, 0, 0),
		Entry("a rule that noshow cannot decide, both keys", "---\nsee: docs/a.md\npaths: ,a\n---\n", "", 2, 0),
	)

	It("reads lists in brackets 16 deep", func() {
		report := runOnce(noshow.Input{FS: ruleTree("---\nx: " + strings.Repeat("[", 16) + strings.Repeat("]", 16) + "\npaths: a.js\n---\n")})

		Expect(report.Facts.RulePaths).To(Equal(patterns(rulePath, "a.js")))
		Expect(report.Complete).To(BeTrue())
	})

	It("reads ten aliases", func() {
		report := runOnce(noshow.Input{FS: ruleTree("---\nx: &a b.js\ny: [" + strings.Repeat("*a, ", 9) + "]\npaths: *a\n---\n")})

		Expect(report.Facts.RulePaths).To(Equal(patterns(rulePath, "b.js")))
	})
})
