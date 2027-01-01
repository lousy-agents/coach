package noshow_test

import (
	"context"
	"fmt"
	"maps"
	"runtime"
	"slices"
	"strings"
	"sync/atomic"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/noshow"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// hostileImports are texts whose reading for imports could cost more than one pass, each made of n repeated units.
var hostileImports = map[string]func(n int) string{
	"fence lines":                                            func(n int) string { return "@a\n" + strings.Repeat("````\n", n) },
	"fences that never close":                                func(n int) string { return "@a\n" + strings.Repeat("```````` x\n", n) },
	"unmatched runs of backticks":                            func(n int) string { return "@a " + strings.Repeat("`a``b", n) },
	"runs of backticks that all differ":                      func(n int) string { return "@a " + growing('`', n) },
	"open brackets":                                          func(n int) string { return "@a " + strings.Repeat("[", n) },
	"brackets inside brackets":                               func(n int) string { return "@a " + strings.Repeat("[", n) + strings.Repeat("]", n) },
	"link starts":                                            func(n int) string { return "@a " + strings.Repeat("[a](", n) },
	"images inside images":                                   func(n int) string { return "@a " + strings.Repeat("![", n) + strings.Repeat("](a)", n) },
	"emphasis marks that match nothing":                      func(n int) string { return "@a " + strings.Repeat("a**b", n) + strings.Repeat("c* ", n) },
	"emphasis marks of both kinds":                           func(n int) string { return "@a " + strings.Repeat("*a_ ", n) },
	"emphasis inside emphasis":                               func(n int) string { return "@a " + strings.Repeat("*a **a ", n) + strings.Repeat("a** a* ", n) },
	"one long run of emphasis marks":                         func(n int) string { return "@a " + strings.Repeat("*", n) + "a" + strings.Repeat("*", n) },
	"tags that never close":                                  func(n int) string { return "@a " + strings.Repeat("<a b=\"", n) + strings.Repeat("<a b='", n) },
	"comments that never close":                              func(n int) string { return "@a " + strings.Repeat("a <!-- ", n) },
	"declarations that never close":                          func(n int) string { return "@a " + strings.Repeat("a <!A ", n) },
	"instructions that never close":                          func(n int) string { return "@a " + strings.Repeat("a <? ", n) },
	"CDATA sections that never close":                        func(n int) string { return "@a " + strings.Repeat("a <![CDATA[ ", n) },
	"one long tag":                                           func(n int) string { return "@a <a" + strings.Repeat(" b", n) },
	"link definitions":                                       func(n int) string { return strings.Repeat("[a]: b 'c'\n", n) + "@a\n" },
	"definitions whose title never ends":                     func(n int) string { return strings.Repeat("[a]: b\n'c\n", n) + "@a\n" },
	"a definition with many a > in its address":              func(n int) string { return "[a]: <" + strings.Repeat("> \"b\" c", n) + "\n@a\n" },
	"definitions whose titles end past a blank line":         func(n int) string { return strings.Repeat("[a]: b (c\n\nd)\n", n) + "@a\n" },
	"definitions whose titles never end past a blank line":   func(n int) string { return strings.Repeat("[a]: b (c\n\n", n) + "@a\n" },
	"definitions with one address for the whole line":        func(n int) string { return "[a]: " + strings.Repeat("`b`", n) + "\n@a\n" },
	"paths that touch, forty in one word":                    func(n int) string { return strings.Repeat(strings.Repeat("@a,", 40)+"@a.md ", n/40+1) },
	"definitions in list items, with a tab at the end":       func(n int) string { return strings.Repeat("- [a]: b\t\n\n\n", n) + "@a\n" },
	"a definition in a list item, above blank lines":         func(n int) string { return "- [a]: b\t\n" + strings.Repeat("\n", n) + "@a\n" },
	"titles in list items, with white space after them":      func(n int) string { return strings.Repeat("- [a]: b (c\n\n  d)\f\n\n", n) + "@a\n" },
	"tabs in a definition in a list item":                    func(n int) string { return "- a\n\n  [a]:" + strings.Repeat("\tb", n) + "\n@a\n" },
	"text above tags, line by line":                          func(n int) string { return "a\n<div>@a\n" + strings.Repeat("b @a\n", n) + "---\n" },
	"text above tags, a heading each":                        func(n int) string { return strings.Repeat("a\n<p>@a</p>\n---\n", n) },
	"text above tags, with no underline":                     func(n int) string { return strings.Repeat("a\n<p>@a</p>\n<b>\n\n", n) },
	"definitions, a paragraph each":                          func(n int) string { return strings.Repeat("[a]: b 'c\n\n", n) + "@a\n" },
	"labels":                                                 func(n int) string { return "[a]: b\n\n@a " + strings.Repeat("[a][", n) },
	"tokens":                                                 func(n int) string { return strings.Repeat("@a ", n) },
	"tokens with a backslash":                                func(n int) string { return strings.Repeat(`@a\`, n) },
	"paths right after a character, in one word":             func(n int) string { return strings.Repeat("。@a.md", n) },
	"@s right after a character":                             func(n int) string { return strings.Repeat("。@", n) },
	"tokens in a list item":                                  func(n int) string { return "- " + strings.Repeat("`@a` ", n) },
	"one long token of backslashes":                          func(n int) string { return "@a" + strings.Repeat(`\a`, n) },
	"one long token of punctuation":                          func(n int) string { return "@a" + strings.Repeat(`.`, n) },
	"escapes":                                                func(n int) string { return "@a " + strings.Repeat(`\*@\@`, n) },
	"quotes inside quotes":                                   func(n int) string { return "@a\n" + strings.Repeat(">", n) + " @a" },
	"list items inside list items":                           func(n int) string { return "@a\n" + strings.Repeat("- ", n) + "@a" },
	"tokens cut by a backslash in one word, with code spans": func(n int) string { return strings.Repeat("@a\\b`c`", n) },
	"tokens cut by a backslash in one word, with emphasis":   func(n int) string { return strings.Repeat(`*@a\b*c`, n) },
	"tokens cut by a backslash in one word, with escapes":    func(n int) string { return "@a" + strings.Repeat(`\*\ @a\b`, n) },
	"emphasis openers of every kind before one closer":       func(n int) string { return "@a " + strings.Repeat("a**b *c __d _e ", n) + strings.Repeat("f* ", n) },
	"closers that find no opener":                            func(n int) string { return "@a " + strings.Repeat("_a ", n) + strings.Repeat("b*c* ", n) },
	"comments after a comment":                               func(n int) string { return "<!-- --> @a " + strings.Repeat("<!-- b -->", n) },
	"many such words in a list item":                         func(n int) string { return "- " + strings.Repeat("`"+strings.Repeat(` \ @a\b`, 500)+"` ", n/500+1) },
	"paths cut by a backslash in one word of a list item":    func(n int) string { return "- " + strings.Repeat(`\ @a\b`, n) },
	"tokens that may be packages":                            func(n int) string { return strings.Repeat("@a/b.ts ", n) },
	"stretches between < and > with marks in them":           func(n int) string { return "@a " + strings.Repeat("a < b *c* > ", n) },
	"what starts like a link, with marks after it":           func(n int) string { return "@a *b* " + strings.Repeat("[](a ", n) },
	"what starts like a link, with brackets in it":           func(n int) string { return "@a *b* " + strings.Repeat("[](a(b)", n) },
	"openers between < and > before closers after it": func(n int) string {
		return "@a " + strings.Repeat("_a ", n) + "<" + strings.Repeat("***a", n) + ">" + strings.Repeat("b* ", n)
	},
	"marks in the text of images inside a link":                    func(n int) string { return "@a [" + strings.Repeat("![*a* ", n) + strings.Repeat("](a)", n) + "](a)" },
	"references, each naming a definition":                         func(n int) string { return "[a]: b\n\n@a *b* " + strings.Repeat("[a][a] ", n) },
	"a label that never ends, begun again at each escaped bracket": func(n int) string { return "[a]: b\n\n@a *b* " + strings.Repeat(`\[`, n) },
	"a label with a bracket in it, line by line":                   func(n int) string { return "[[\n" + strings.Repeat("[\n", n) + "@a\n" },
	"a definition whose title cannot end, line by line":            func(n int) string { return "[a]: b (c (\n" + strings.Repeat("(c)\n", n) + "@a\n" },
	"a definition whose title goes on and on":                      func(n int) string { return "[a]: b \"c\n" + strings.Repeat("    c\n", n) + "@a\n" },
	"a label that goes on and on":                                  func(n int) string { return "[a\n" + strings.Repeat("b\n", n) + "@a\n" },
	"definitions, each with code below it":                         func(n int) string { return strings.Repeat("[a]: b\n    c\n", n) + "@a\n" },
	"lines that lists take back in, one by one": func(n int) string {
		return "@a\n" + strings.Repeat("- ", 32) + "a\n" + strings.Repeat("<b "+strings.Repeat("c", 500)+"\n", n/500+1)
	},
	"comments in an HTML block, on one line":                   func(n int) string { return "@a\n\n<div>" + strings.Repeat("<!---->@a", n) },
	"comments in an HTML block, line by line":                  func(n int) string { return "@a\n\n<div>\n" + strings.Repeat("<!-- -->\n", n) },
	"comments in an HTML block that never close":               func(n int) string { return "@a\n\n<div>\n" + strings.Repeat("<!-- @a\n", n) },
	"elements for code in an HTML block":                       func(n int) string { return "@a\n\n<div>" + strings.Repeat("<code></code>@a", n) },
	"elements for code that never close":                       func(n int) string { return "@a\n\n<div>" + strings.Repeat("<code></cod>", n) },
	"end tags in an element for code":                          func(n int) string { return "@a\n\n<div><pre>" + strings.Repeat("</", n) },
	"fences in an HTML block":                                  func(n int) string { return "@a\n\n<div>\n" + strings.Repeat("```\n@a\n```\n@a\n", n) },
	"fences in an HTML block that never close":                 func(n int) string { return "@a\n\n<div>\n" + strings.Repeat("````\n```\n", n) },
	"parts of an HTML block with backticks in each":            func(n int) string { return "@a\n\n<div>" + strings.Repeat("`@a<!---->", n) },
	"many < in an HTML block":                                  func(n int) string { return "@a\n\n<div>" + strings.Repeat("<", n) + strings.Repeat("<a", n) },
	"tokens in an HTML block":                                  func(n int) string { return "@a\n\n<div>\n" + strings.Repeat("@a.md (@b.md)\n", n) },
	"tokens in one word in an HTML block":                      func(n int) string { return "@a\n\n<div>\n" + strings.Repeat("。@a.md", n) },
	"HTML blocks":                                              func(n int) string { return "@a\n\n" + strings.Repeat("<b>\n@a\n\n", n) },
	"paths with nothing between them":                          func(n int) string { return strings.Repeat("@a.md", n) },
	"paths with a mark between them, in words of many of them": func(n int) string { return strings.Repeat(strings.Repeat("@a.md+", 600)+" ", n/600+1) },
	"colons and names after a path":                            func(n int) string { return "@a.md" + strings.Repeat(":b", n) },
	"lines of a tab in a paragraph":                            func(n int) string { return "@a\n" + strings.Repeat("\t\n", n) },
	"lines of a tab in a definition":                           func(n int) string { return "[a]:\n" + strings.Repeat("\t\n", n) + "@a\n" },
	"lines of a tab in a definition's title":                   func(n int) string { return "[a]: b \"c\n" + strings.Repeat("\t\n", n) + "@a\n" },
	"tags on lines of their own":                               func(n int) string { return "@a\n\n" + strings.Repeat("<a b>\n\n", n) },
}

// growing is runs of c of 1, 2, 3 and so on, up to about n bytes.
func growing(c byte, n int) string {
	var text strings.Builder
	for length := 1; text.Len() < n; length++ {
		text.WriteString(strings.Repeat(string(c), length) + " ")
	}
	return text.String()
}

var _ = Describe("What reading a hostile file for imports costs", func() {
	workOf := func(content string) int {
		GinkgoHelper()
		_, work, err := noshow.RunCountingWork(context.Background(), noshow.Input{FS: importedTree(content), Limits: noshow.Limits{MaxFileBytes: 8 << 20, MaxEdges: 100_000}})
		Expect(err).NotTo(HaveOccurred())
		return work
	}

	for _, name := range slices.Sorted(maps.Keys(hostileImports)) {
		text := hostileImports[name]
		It("grows no faster than the text, in work and in memory, for "+name, func() {
			small, large := text(20_000), text(80_000)

			Expect(workOf(large)).To(BeNumerically("<", 5*workOf(small)+1000))
			Expect(workOf(large)).To(BeNumerically(">", len(large)/256))
			Expect(allocatedReading(large)).To(BeNumerically("<", 300*uint64(len(large))+(4<<20)))
		})
	}

	DescribeTable("counts each reading of the text and each mark in it, so none can go on past a deadline unseen", func(unit string, bytesPerUnit int) {
		const units = 50_000
		counted := func(unit string) int { return workOf("- @a "+strings.Repeat(unit, units)) * 256 / units }

		Expect(counted(unit) - counted("bcd ")).To(BeNumerically("~", bytesPerUnit, 3))
	},
		Entry("two runs of backticks, the code span they make, and the text after it", "`b` ", 4*16),
		Entry("two marks of emphasis, with a place for a cut at either end, each matched, and two texts", "*b* ", 8*16),
		Entry("a bracket", "[b] ", 16),
		Entry("a < that may start a tag, the tag, and the text after it", "<b> ", 3*16),
		Entry("a shorter text", "b", -3*6),
	)

	It("counts each look for the mark that opens emphasis", func() {
		const marks = 100_000
		text := "@a " + strings.Repeat("*b ", marks)

		Expect(workOf(text + "b_")).To(BeNumerically("~", workOf(text+"bb")+marks/256, 5))
	})

	It("counts the letters of a path as it does those of a word, and in both readings of a list item the rest of a word that a backslash cuts", func() {
		const words, letters = 10_000, 64
		counted := func(word string) int { return workOf("- @a "+strings.Repeat(word+" ", words)) * 256 / words }
		long := strings.Repeat("b", letters)

		Expect(counted("@a"+long) - counted("@a")).To(BeNumerically("~", counted("ba"+long)-counted("ba"), 3))
		Expect(counted(`@a\b`+long) - counted("@a"+long)).To(BeNumerically(">", 2*letters))
	})

	It("reads the whole text of a list item's paragraph again, and counts that", func() {
		text := "@a " + strings.Repeat("bcd ", 100_000)

		Expect(workOf("- " + text)).To(BeNumerically("~", workOf(text)+len(text)/256, 10))
	})

	It("counts each token and each look for its file", func() {
		Expect(workOf(strings.Repeat("@a ", 250))).To(BeNumerically(">=", workOf(strings.Repeat("a@ ", 250))+2*250))
	})

	DescribeTable("looks at its context at least every longestCheckGap", Serial, func(text func(n int) string) {
		content := text(1 << 20)[:1<<20-64]
		tree := importedTree(content)

		gap := longestGap(func(ctx context.Context) {
			_, err := noshow.Run(ctx, noshow.Input{FS: tree})
			Expect(err).NotTo(HaveOccurred())
		})

		Expect(gap).To(BeNumerically("<", longestCheckGap))
	},
		Entry("marks that open emphasis", func(n int) string { return "@a " + strings.Repeat("*a", n/2) }),
		Entry("marks that open and close emphasis", func(n int) string { return "@a " + strings.Repeat("a*b*", n/4) }),
		Entry("tokens", func(n int) string { return strings.Repeat("@a ", n/3+1) }),
		Entry("tokens in a list item's code spans", func(n int) string { return "- " + strings.Repeat("` @a` ", n/6+1) }),
		Entry("runs of backticks", func(n int) string { return "@a " + strings.Repeat("`a", n/2) }),
		Entry("list markers on one line, before a word", func(n int) string { return "@a\n" + strings.Repeat("- ", n/2-100) + strings.Repeat("x", 200) }),
		Entry("list markers on one line that are a rule", func(n int) string { return "@a\n" + strings.Repeat("* ", n/2) }),
		Entry("a long line that lists take back in", func(n int) string { return "@a\n" + strings.Repeat("- ", 32) + "a\n<b " + strings.Repeat("c", n) }),
		Entry("marks between < and >", func(n int) string { return "@a " + strings.Repeat("<*b*", n/4) }),
		Entry("what may be tags", func(n int) string { return "@a " + strings.Repeat("<", n) }),
		Entry("brackets", func(n int) string { return "@a " + strings.Repeat("[", n) }),
		Entry("a label that never ends, begun again at each escaped bracket", hostileImports["a label that never ends, begun again at each escaped bracket"]),
		Entry("tokens cut by a backslash in one word", hostileImports["tokens cut by a backslash in one word, with code spans"]),
	)

	It("stops soon after its context ends, at whichever look that is", Serial, func() {
		tree := importedTree("- " + strings.Repeat("@a\\b`c` *d*", 80_000))
		stoppedAt := 0

		for ; ; stoppedAt++ {
			var err error
			took := runTime(10*longestCheckGap, func() {
				_, err = noshow.Run(newCountdownContext(stoppedAt), noshow.Input{FS: tree})
			}, func() { Expect(err).To(Or(BeNil(), MatchError(context.Canceled))) })
			if err == nil {
				break
			}
			Expect(took).To(BeNumerically("<", 10*longestCheckGap))
		}

		Expect(stoppedAt).To(BeNumerically(">", 12))
	})

	It("counts the bytes it reads as work, so a deadline is checked while a long file is read", func() {
		Expect(workOf("@a " + strings.Repeat("a* ", 100_000))).To(BeNumerically(">", workOf("@a")+300_000/256))
	})

	It("holds one file's tokens at a time", Serial, func() {
		tree := fstest.MapFS{}
		for i := range 30 {
			tree[fmt.Sprintf(".claude/rules/r%d.md", i)] = file("- " + strings.Repeat("` @a` ", 15_000))
		}
		runtime.GC()
		var before runtime.MemStats
		runtime.ReadMemStats(&before)

		_, held, err := noshow.RunMeasuringHeld(context.Background(), noshow.Input{FS: tree})

		Expect(err).NotTo(HaveOccurred())
		Expect(held-min(held, before.HeapAlloc)).To(BeNumerically("<", 8<<20), "the tokens of all 30 files take some 60 MiB")
	})

	It("reads a file with no @ in it no further", func() {
		Expect(workOf(strings.Repeat("a* ", 100_000))).To(BeNumerically("<", workOf("")+4*300_000/256))
	})
})

// importedTree holds content in a file that CLAUDE.md imports, which only the import checks read.
func importedTree(content string) fstest.MapFS {
	return claudeTree("@big.txt\n", fstest.MapFS{"big.txt": file(content)})
}

func allocatedReading(content string) uint64 {
	tree := importedTree(content)
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	runOnce(noshow.Input{FS: tree, Limits: noshow.Limits{MaxFileBytes: 8 << 20}})
	runtime.ReadMemStats(&after)
	return after.TotalAlloc - before.TotalAlloc
}

// countdownContext is a context that ends once a run has looked at it so many times.
type countdownContext struct {
	context.Context
	looks *atomic.Int64
}

func newCountdownContext(looks int) countdownContext {
	ctx := countdownContext{Context: context.Background(), looks: &atomic.Int64{}}
	ctx.looks.Store(int64(looks))
	return ctx
}

func (e countdownContext) Err() error {
	if e.looks.Add(-1) < 0 {
		return context.Canceled
	}
	return nil
}
