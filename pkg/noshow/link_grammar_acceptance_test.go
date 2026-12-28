package noshow_test

import (
	"strings"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/noshow"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Which text is a Markdown link (docs/noshow/spec.md, \"References\")", func() {
	DescribeTable("a link, whose target is",
		func(content string, targets ...string) {
			Expect(brokenIn(agentsTree(content, nil))).To(Equal(targets))
		},
		Entry("plain", "[a](gone.md)", "gone.md"),
		Entry("with empty text", "[](gone.md)", "gone.md"),
		Entry("an image", "![a](gone.png)", "gone.png"),
		Entry("in a list item, a heading and a table", "- [a](1.md)\n## [b](2.md)\n| [c](3.md) |\n", "1.md", "2.md", "3.md"),
		Entry("in angle brackets, which may hold spaces", "[a](<my notes.md>)", "my notes.md"),
		Entry("with balanced parentheses", "[a](docs/a(1).md)", "docs/a(1).md"),
		Entry("with escaped parentheses", `[a](docs/a\(1.md)`, `docs/a\(1.md`),
		Entry("with an escaped angle bracket", `[a](<a\>b.md>)`, `a\>b.md`),
		Entry("with spaces around it", "[a](  gone.md  )", "gone.md"),
		Entry("on the next line", "[a](\ngone.md\n)", "gone.md"),
		Entry("on the next line, CRLF", "[a](\r\ngone.md\r\n)", "gone.md"),
		Entry("before a double-quoted title", `[a](gone.md "the \" title")`, "gone.md"),
		Entry("before a single-quoted title", "[a](gone.md 'a ) title')", "gone.md"),
		Entry("before a title in parentheses", "[a](gone.md (title))", "gone.md"),
		Entry("before a title over two lines", "[a](gone.md \"the\ntitle\")", "gone.md"),
		Entry("in a quote, after a space and a tab, which are three columns together", "> \t[a](gone.md)", "gone.md"),
		Entry("with tabs around it", "[a](\tgone.md\t)", "gone.md"),
		Entry("before a title that holds code", "[a](gone.md \"use `x`\") [b](lost.md)", "gone.md", "lost.md"),
		Entry("after text with brackets of its own", "[a [b] c](gone.md)", "gone.md"),
		Entry("after text with an escaped bracket", `[a \] b](gone.md)`, "gone.md"),
		Entry("after text over two lines", "[a\nb](gone.md)", "gone.md"),
		Entry("after an open bracket that closes nothing", "[a [b](gone.md)", "gone.md"),
		Entry("inside brackets that are no link", "[see [a](gone.md)]", "gone.md"),
		Entry("the inner of two nested links, since a link holds no link", "[a [b](in.md) c](out.md)", "in.md"),
		Entry("after a link inside brackets that are no link", "[see [a](in.md)] [b](gone.md)", "in.md", "gone.md"),
		Entry("both an image and the link around it", "[![a](badge.svg)](gone.md)", "badge.svg", "gone.md"),
		Entry("an image whose text holds a link, which stays an image", "![a [b](in.md) c](out.png)", "in.md", "out.png"),
		Entry("in frontmatter, which is scanned like the rest", "---\ndescription: see [a](gone.md)\n---\n", "gone.md"),
	)

	DescribeTable("not a link",
		func(content string) {
			Expect(brokenIn(agentsTree(content, nil))).To(BeEmpty())
		},
		Entry("a target with a space", "[a](my notes.md)"),
		Entry("a target with a space after a backslash, which escapes only punctuation", `[a](my\ notes.md)`),
		Entry("a target with DEL in it", "[a](go\x7Fne.md)"),
		Entry("a target after a lone CR, which ends no line (OQ-15)", "[a](\rgone.md)"),
		Entry("a target whose open parenthesis a space cuts off", "[a](gone(.md )"),
		Entry("a title in parentheses that holds one", "[a](gone.md (ti(tle))"),
		Entry("a target that never ends", "[a](gone.md"),
		Entry("a target with an open parenthesis", "[a](gone(.md)"),
		Entry("more than 32 nested parentheses", "[a]("+strings.Repeat("(", 33)+strings.Repeat(")", 33)+")"),
		Entry("a target with a control character", "[a](go\x01ne.md)"),
		Entry("an angle bracket that never closes", "[a](<gone.md)"),
		Entry("an angle bracket over two lines", "[a](<gone\n.md>)"),
		Entry("an angle bracket inside angle brackets", "[a](<go<ne.md>)"),
		Entry("a title with no space before it", `[a](<gone.md>"title")`),
		Entry("a title that never ends", `[a](gone.md "title)`),
		Entry("a title that never ends before the next one", `[a](gone.md "title) [b](<x`),
		Entry("text after the title", `[a](gone.md "title" x)`),
		Entry("a title with a blank line", "[a](gone.md \"ti\n\ntle\")"),
		Entry("a blank line before the target", "[a](\n\ngone.md)"),
		Entry("a space before the target's parenthesis", "[a] (gone.md)"),
		Entry("no opening bracket", "a](gone.md)"),
		Entry("an escaped opening bracket", `\[a](gone.md)`),
		Entry("an escaped closing bracket", `[a\](gone.md)`),
		Entry("text with a blank line in it", "[a\n\nb](gone.md)"),
		Entry("text with a line of a tab in it", "[a\n\t\nb](gone.md)"),
		Entry("text with a blank line in it, CRLF", "[a\r\n\r\nb](gone.md)"),
		Entry("a reference to a definition, which this version does not read", "[a][b]\n\n[b]: gone.md\n"),
		Entry("an address in angle brackets", "<gone.md>"),
	)

	DescribeTable("a link with no target, which names the file's own folder and so is never broken",
		func(content string) {
			Expect(brokenIn(agentsTree(content, nil))).To(BeEmpty())
		},
		Entry("no target", "[a]()"),
		Entry("an empty target in angle brackets", "[a](<>)"),
	)

	It("reads 32 nested parentheses", func() {
		target := strings.Repeat("(", 32) + strings.Repeat(")", 32)

		Expect(brokenIn(agentsTree("[a]("+target+")", nil))).To(Equal([]string{target}))
	})

	DescribeTable("a target found under its reading as an address or as written gives no finding",
		func(target, name string) {
			Expect(brokenIn(agentsTree("[a]("+target+")", fstest.MapFS{name: file("")}))).To(BeEmpty())
			Expect(brokenIn(agentsTree("[a]("+target+")", nil))).To(HaveLen(1))
		},
		Entry("a fragment", "a.md#part", "a.md"),
		Entry("a query", "a.md?plain=1", "a.md"),
		Entry("a query and a fragment", "a.md?plain=1#L3", "a.md"),
		Entry("a name that holds #", "c#.md", "c#.md"),
		Entry("a name that holds ?", "why?.md", "why?.md"),
		Entry("a percent-encoded space", "my%20notes.md", "my notes.md"),
		Entry("a percent-encoding that ends the target", "a.m%64", "a.md"),
		Entry("a percent-encoded name outside ASCII", "caf%C3%A9.md", "café.md"),
		Entry("a name that holds a percent-encoding", "my%20notes.md", "my%20notes.md"),
		Entry("a percent sign that encodes nothing", "100%.md", "100%.md"),
		Entry("a percent-encoded #", "c%23.md", "c#.md"),
		Entry("an escaped underscore", `my\_notes.md`, "my_notes.md"),
		Entry("escaped parentheses", `a\(1\).md`, "a(1).md"),
		Entry("an escaped slash, which stays a slash (panel round 18, Q15)", `docs\/a.md`, "docs/a.md"),
		Entry("an escaped dot", `a\.md`, "a.md"),
		Entry("a named entity", "R&amp;D.md", "R&D.md"),
		Entry("a decimal entity", "a&#98;.md", "ab.md"),
		Entry("a hexadecimal entity", "a&#X62;.md", "ab.md"),
		Entry("an entity for a semicolon", "a&semi;b.md", "a;b.md"),
		Entry("an entity whose & is escaped", `R\&amp;D.md`, "R&amp;D.md"),
		Entry("an entity with no semicolon, which is none", "R&ampD.md", "R&ampD.md"),
		Entry("an unknown entity", "R&nope;D.md", "R&nope;D.md"),
		Entry("an entity's name with more letters after it", "R&notit;D.md", "R&notit;D.md"),
		Entry("a name that holds an entity", "R&amp;D.md", "R&amp;D.md"),
		Entry("a percent-encoded slash", "docs%2Fa.md", "docs/a.md"),
		Entry("lower-case hex digits", "caf%c3%a9.md", "café.md"),
		Entry("a backslash in a name", `docs\a.md`, `docs\a.md`),
	)

	DescribeTable("text that CommonMark reads as no entity is not decoded",
		func(target, name string) {
			Expect(brokenIn(agentsTree("[a]("+target+")", fstest.MapFS{name: file("")}))).To(Equal([]string{target}))
		},
		Entry("with no semicolon", "R&ampD.md", "R&D.md"),
		Entry("with letters after an entity's name", "R&notit;D.md", "R¬it;D.md"),
	)

	DescribeTable("a backslash is never a separator (AC-5.2)",
		func(target string) {
			Expect(brokenIn(agentsTree("[a]("+target+")", fstest.MapFS{"docs/a.md": file("")}))).To(Equal([]string{target}))
			Expect(brokenIn(agentsTree("---\nsee: '"+target+"'\n---\n", fstest.MapFS{"docs/a.md": file("")}))).To(Equal([]string{target}))
		},
		Entry("between two names", `docs\a.md`),
		Entry("after a dot segment", `.\docs\a.md`),
		Entry("percent-encoded", `docs%5Ca.md`),
		Entry("escaped itself", `docs\\a.md`),
	)

	It("reads a frontmatter value percent-encoded and with no Markdown escapes or entities", func() {
		tree := fstest.MapFS{"my notes.md": file(""), "R&D.md": file(""), "docs/a.md": file("")}

		Expect(brokenIn(agentsTree("---\nsee: [my%20notes.md, R&amp;D.md, 'docs\\/a.md']\n---\n", tree))).To(Equal([]string{"R&amp;D.md", `docs\/a.md`}))
	})

	It("reads a frontmatter value's backslash as part of the name, since YAML has no Markdown escapes", func() {
		tree := agentsTree("---\nsee: 'my\\_notes.md'\n---\n", fstest.MapFS{"my_notes.md": file("")})

		Expect(brokenIn(tree)).To(Equal([]string{`my\_notes.md`}))
	})

	It("reads a target longer than 4,096 bytes, which names no file on Linux or macOS, as missing without asking the FS", func() {
		long := strings.Repeat("a/", 2100) + "x.md"
		fsys := newImportRecordingFS(agentsTree("[a]("+long+")\n", nil))

		found := findingsOf(runOnce(noshow.Input{FS: fsys}), brokenReference)

		Expect(found).To(HaveLen(1))
		Expect(found[0].Subject.Truncated).To(BeTrue())
		Expect(fsys.calls("lstat:a")).To(BeZero())
	})

	It("asks the FS about a target of 4,096 bytes and not of 4,097", func() {
		folders := strings.Repeat(strings.Repeat("a", 127)+"/", 31)
		at := folders + strings.Repeat("b", 4096-len(folders)-128) + "/" + strings.Repeat("c", 127)
		Expect(at).To(HaveLen(4096))
		fsys := newImportRecordingFS(agentsTree("[a]("+at+")\n", nil))
		past := newImportRecordingFS(agentsTree("[a]("+at+"c)\n", nil))

		Expect(subjectsOf(runOnce(noshow.Input{FS: fsys}), brokenReference)).To(HaveLen(1))
		Expect(subjectsOf(runOnce(noshow.Input{FS: past}), brokenReference)).To(HaveLen(1))

		Expect(fsys.calls("lstat:" + strings.Repeat("a", 127))).NotTo(BeZero())
		Expect(past.calls("lstat:" + strings.Repeat("a", 127))).To(BeZero())
	})

	It("cuts a link's text and target to 1,024 bytes each and replaces invalid UTF-8 (AC-2.7, DR-10)", func() {
		content := "[" + strings.Repeat("x", 2000) + "](g\xffone.md)"

		found := findingsOf(runOnce(noshow.Input{FS: agentsTree(content, nil)}), brokenReference)

		Expect(found).To(HaveLen(1))
		Expect(found[0].Subject).To(Equal(noshow.RepositoryText{Text: "g\uFFFDone.md"}))
		Expect(found[0].Evidence.Text).To(HaveLen(1024))
		Expect(found[0].Evidence.Truncated).To(BeTrue())
	})
})
