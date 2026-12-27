package doctor_test

import (
	"fmt"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("The forms of an @ mention in a Claude Code command or skill (Claude Code 2.1.358; review of coach PR 1481, H1, M4 and M5)", func() {
	const (
		skill = ".claude/skills/pdf/SKILL.md"
		// manyLetters has more places where a sentence may go on than doctor looks at.
		manyLetters = "docs/a一b二c三d四e五f六g七h八i九j.md"
	)
	treeWith := func(path, content string) fstest.MapFS {
		return fstest.MapFS{path: file(content), "CLAUDE.md": file("Text.\n"), "docs/x.md": file("Text.\n"), "docs/my notes.md": file("Text.\n"), "docs/my old notes.md": file(""), "docs/re\u0301sume\u0301.md": file(""), "docs/第１章.md": file(""), "docs/(x)": file(""), "docs/$id.md": file(""), manyLetters: file(""),
			"src/app/(auth)/page.tsx": file(""), "docs/设计.md": file(""), "docs/résumé.md": file(""), "app/@modal/page.tsx": file(""), "docs/a (old).md": file(""),
			"app/[id]/page.tsx": file(""), "app/[x]": file(""), ".claude/skills/pdf/own.md": file("Text.\n"), ".claude/commands/own.md": file("Text.\n")}
	}
	findingsIn := func(path, content string) []string {
		report := runOnce(doctor.Input{FS: treeWith(path, content)})
		Expect(report.Complete).To(BeTrue())
		found := []string{}
		for _, each := range findingsOf(report, brokenMention) {
			Expect(each.Blocking).To(Equal(each.Severity == doctor.SeverityHigh))
			found = append(found, fmt.Sprintf("%s %s", each.Subject.Text, each.Severity))
		}
		return found
	}

	for _, mark := range []string{".", ",", ";", ":", "!", "?", ")", "]", "}", ">", "*", "**", "~~", "'", `"`, "`", "|", "/", "-", "+", "=", "%", "&", "^", "…", "。", "，", "」", "”", "’", "™", ".**", `,"`, ".)", "#", "#L10-20", "#setup", "#L10.", "#L10-20#setup"} {
		It("does not hold the mark after the path: "+mark, func() {
			Expect(findingsIn(reviewCommand, "Read @./docs/x.md"+mark+" now\n")).To(BeEmpty())
			Expect(findingsIn(reviewCommand, "Read @docs/gone.md"+mark+" now\n")).To(Equal([]string{"docs/gone.md medium"}))
		})
	}

	DescribeTable("names a file in more ways than one",
		func(path, there, missing, want string) {
			Expect(findingsIn(path, there+"\n")).To(BeEmpty())
			Expect(findingsIn(path, missing+"\n")).To(Equal([]string{want}))
		},
		Entry("in double quotes, with a space", reviewCommand, `Read @"docs/my notes.md" now`, `Read @"docs/no notes.md" now`, "docs/no notes.md medium"),
		Entry("in double quotes, with space at its ends", reviewCommand, `Read @" docs/x.md " now`, `Read @" docs/gone.md " now`, "docs/gone.md medium"),
		Entry("in double quotes, with lines after it", reviewCommand, `Read @"docs/x.md#L1" now`, `Read @"docs/gone.md#L1" now`, "docs/gone.md medium"),
		Entry("from the project's folder", reviewCommand, "@${CLAUDE_PROJECT_DIR}/docs/x.md", "@${CLAUDE_PROJECT_DIR}/docs/gone.md", "${CLAUDE_PROJECT_DIR}/docs/gone.md medium"),
		Entry("from the skill's folder", skill, "@${CLAUDE_SKILL_DIR}/own.md", "@${CLAUDE_SKILL_DIR}/gone.md", "${CLAUDE_SKILL_DIR}/gone.md medium"),
		Entry("from the skill's folder and up", skill, "@${CLAUDE_SKILL_DIR}/../../commands/own.md", "@${CLAUDE_SKILL_DIR}/../own.md", "${CLAUDE_SKILL_DIR}/../own.md medium"),
		Entry("from the skill's folder in a command, which has none", reviewCommand, "@docs/x.md", "@${CLAUDE_SKILL_DIR}/own.md", "${CLAUDE_SKILL_DIR}/own.md medium"),
		Entry("from the skill's folder in a command, where the root holds the file", reviewCommand, "@CLAUDE.md", "@${CLAUDE_SKILL_DIR}/CLAUDE.md", "${CLAUDE_SKILL_DIR}/CLAUDE.md medium"),
		Entry("from the project's folder, where the file is beside the skill", skill, "@./docs/x.md", "@${CLAUDE_PROJECT_DIR}/own.md", "${CLAUDE_PROJECT_DIR}/own.md medium"),
		Entry("with a name in brackets in a folder that is not there", reviewCommand, "@docs/x.md", "@pages/[slug]/page.tsx", "pages/[slug]/page.tsx medium"),
		Entry("with a word of an argument's name that holds a space, which Claude Code does not fill in", reviewCommand,
			"---\narguments: [\"a b\", slug]\n---\n@docs/$slug.md @\"docs/$a b.md\"", "---\narguments: [\"a b\", slug]\n---\n@docs/$a.md", "docs/$a.md medium"),
		Entry("with a letter after an argument's number", reviewCommand, "@docs/x.md", "@docs/$1a.md", "docs/$1a.md medium"),
		Entry("after quotes that do not end", reviewCommand, "@\"docs/none.md\n@docs/x.md", "@\"docs/none.md\n@docs/gone.md", "docs/gone.md medium"),
		Entry("with a name in brackets", reviewCommand, "@app/[id]/page.tsx", "@app/[slug]/page.tsx", "app/[slug]/page.tsx medium"),
		Entry("a file of a kind that no import loads, in a folder that is there", reviewCommand, "@docs/x.md", "@docs/gone.prisma", "docs/gone.prisma medium"),
		Entry("a file of such a kind in a folder that is not", reviewCommand, "@docs/x.md", "@infra/main.tf", "infra/main.tf low"),
		Entry("in a folder in brackets, with a line number", reviewCommand, "@docs/x.md", "@src/app/(auth)/gone.tsx:3", "src/app/(auth)/gone.tsx:3 medium"),
		Entry("in a folder that starts with @", reviewCommand, "@app/@modal/page.tsx", "@app/@modal/gone.tsx", "app/@modal/gone.tsx medium"),
		Entry("with text of a script without spaces after it", reviewCommand, "@docs/x.md", "@docs/gone.md然后x", "docs/gone.md然后x medium"),
		Entry("an .mdx file", reviewCommand, "@docs/x.md", "@guides/gone.mdx", "guides/gone.mdx medium"),
		Entry("a file in a folder whose name starts with a dot", reviewCommand, "@docs/x.md", "@.cursor/rules/x.mdc", ".cursor/rules/x.mdc medium"),
		Entry("a file whose name starts with a dot", reviewCommand, "@docs/x.md", "@.env", ".env medium"),
		Entry("with a line number, where no file has the path", reviewCommand, "@docs/x.md", "@docs/gone.md:12", "docs/gone.md:12 medium"),
	)

	DescribeTable("is none where the path is that of a file and Claude Code all the same loads nothing, which does not block",
		func(content, subject string) {
			Expect(findingsIn(reviewCommand, content+"\n")).To(Equal([]string{subject + " medium"}))
		},
		Entry("in brackets", "See (@docs/x.md).", "docs/x.md"),
		Entry("in brackets, with a name in brackets at its end", "See (@app/[x]).", "app/[x]"),
		Entry("in bold", "**@docs/x.md**", "docs/x.md"),
		Entry("in italics", "_@docs/x.md_", "docs/x.md"),
		Entry("in bold made with _", "See __@docs/x.md__", "docs/x.md"),
		Entry("in italics in brackets", "(_@docs/x.md_)", "docs/x.md"),
		Entry("in quotes", `"@docs/x.md"`, "docs/x.md"),
		Entry("in a tag on the same line", "<ctx>@docs/x.md</ctx>", "docs/x.md"),
		Entry("in quotes of its own, in brackets", `(@"docs/my notes.md")`, "docs/my notes.md"),
		Entry("from the project's folder, in brackets", "(@${CLAUDE_PROJECT_DIR}/docs/x.md)", "${CLAUDE_PROJECT_DIR}/docs/x.md"),
		Entry("right after a letter of a script without spaces", "请阅读@docs/x.md。", "docs/x.md"),
		Entry("right after another mention", "@docs/my\\ notes.md,@docs/x.md", "docs/x.md"),
		Entry("with a line number", "See @docs/x.md:12 for it", "docs/x.md:12"),
		Entry("with a second # after it", "See @docs/x.md#setup#more for it", "docs/x.md#setup#more"),
		Entry("with an 's", "See @docs/x.md's rules", "docs/x.md's"),
		Entry("with a name in brackets and a line number", "See @app/[id]/page.tsx:3", "app/[id]/page.tsx:3"),
		Entry("in brackets, with a folder in brackets", "See (@src/app/(auth)/page.tsx).", "src/app/(auth)/page.tsx"),
		Entry("in bold, with a folder in brackets", "**@src/app/(auth)/page.tsx**", "src/app/(auth)/page.tsx"),
		Entry("with a folder in brackets, and a line number", "See @src/app/(auth)/page.tsx:10", "src/app/(auth)/page.tsx:10"),
		Entry("in brackets, with a folder that starts with @", "(@app/@modal/page.tsx)", "app/@modal/page.tsx"),
		Entry("in brackets, in Chinese", "(@docs/设计.md)", "docs/设计.md"),
		Entry("in a sentence in Chinese", "按照@docs/设计.md执行", "docs/设计.md"),
		Entry("in a sentence in Chinese that goes on with letters", "按照@docs/设计.md执行go", "docs/设计.md"),
		Entry("in brackets, with accents", "(@docs/résumé.md)", "docs/résumé.md"),
		Entry("in bold, with accents and a line number", "**@docs/résumé.md**:3", "docs/résumé.md"),
		Entry("with letters of other scripts and then text", "看@docs/x.md设计a文b档c件d的e内f容g和h其i他", "docs/x.md"),
		Entry("in brackets, with accents of their own", "(@docs/re\u0301sume\u0301.md)", "docs/re\u0301sume\u0301.md"),
		Entry("in brackets, with a digit of another script", "(@docs/第１章.md)", "docs/第１章.md"),
		Entry("in brackets, with a whole name in brackets", "(@docs/(x))", "docs/(x)"),
		Entry("in a sentence in Chinese that goes on for long", "看@docs/设计.md然后继续做一件事情吧x", "docs/设计.md"),
		Entry("in a sentence in Chinese, with letters of both scripts by turns", "看@"+manyLetters+"然后x", manyLetters),
		Entry("in brackets, with an @ after it", "(@docs/x.md@here)", "docs/x.md"),
		Entry("with a letter right after it in a script without spaces", "See @docs/x.md然后继续x", "docs/x.md然后继续x"),
		Entry("with two spaces in the path, and lines", "See @docs/my old notes.md#L1-2 first", "docs/my old notes.md"),
		Entry("in brackets, with a call after it", "(@docs/x.md(see it))", "docs/x.md"),
		Entry("in brackets, with a note after it", "(@docs/x.md[1])", "docs/x.md"),
		Entry("with a tag right after it, as in a table", "| @docs/x.md<br>then | b |", "docs/x.md<br>then"),
		Entry("with a space in the path", "See @docs/my notes.md first", "docs/my notes.md"),
		Entry("with a space and brackets in the path, and a mark after it", "See @docs/a (old).md, then", "docs/a (old).md"),
		Entry("with a space in the path from the project's folder", "See @${CLAUDE_PROJECT_DIR}/docs/my notes.md", "${CLAUDE_PROJECT_DIR}/docs/my notes.md"),
		Entry("with text of a script without spaces", "参考 @docs/x.md，然后继续x", "docs/x.md，然后继续x"),
	)

	DescribeTable("is none, and gives nothing",
		func(content string) { Expect(findingsIn(reviewCommand, content+"\n")).To(BeEmpty()) },
		Entry("an email address", "Write to me@docs/x.md"),
		Entry("a scope or a name after :, -, + or =, or after a letter or a digit and _ (consensus panel round 29, Q1)", "npm:@docs/x.md name_@docs/x.md a1__@docs/x.md é_@docs/x.md a-@docs/x.md +@docs/x.md k=@docs/x.md"),
		Entry("after a slash or a backslash, or a second @", `/@docs/x.md \@docs/x.md @@docs/x.md`),
		Entry("in a code span", "`@docs/x.md` and `(@docs/x.md)`"),
		Entry("a missing file in brackets", "(@docs/gone.md)"),
		Entry("an argument in brackets, though a file has its name", "---\narguments: id\n---\n(@docs/$id.md)"),
		Entry("a missing file in quotes in brackets, though a shorter path is there", `(@"docs/x.md然后x")`),
		Entry("a file with a space in its name in code", "` See @docs/my notes.md ` and ` @docs/x.md<br>y `"),
		Entry("a file with a space in its name over two lines", "See @docs/my\nnotes.md"),
		Entry("a file with a space in its name, far after the @", "See @docs/my or a b c d notes.md"),
		Entry("inside a path in quotes that never was one", "@\"see\n@docs/gone.md\n\" x"),
		Entry("quotes that do not end", `Read @"docs/gone.md now`),
		Entry("a path in quotes that starts where another ends", `@"some words @"docs/gone.md" x`),
		Entry("an argument at the end of a path", "---\narguments: id\n---\n@./docs/$id"),
		Entry("an argument in frontmatter that doctor cannot read", "---\narguments: id\n- x\n---\n@docs/$id.md"),
		Entry("a call, or a name with a version", "Use @console.log or @docs/release-1.2"),
		Entry("the folder above", `@.. @../.. @"../.."`),
		Entry("empty quotes", `@"" and @" " x`),
		Entry("an @ alone", "@ @. @/ @#x x"),
		Entry("a line number after something else", "@media:12 @me@example.org:80"),
	)

	DescribeTable("holds a placeholder for a name, so it names no file until someone fills it in",
		func(path string) { Expect(findingsIn(reviewCommand, "Create @"+path+" now\n")).To(BeEmpty()) },
		Entry("<feature>", "docs/<feature>/spec.md"),
		Entry("{feature}", "docs/{feature}.md"),
		Entry("{{feature}}", "docs/{{feature}}.md"),
		Entry("a glob", "docs/**/*.test.ts"),
		Entry("in the home folder", "~/notes/<day>.md"),
	)

	DescribeTable("holds no placeholder for a name",
		func(path string) {
			Expect(findingsIn(reviewCommand, "Create @"+path+" now\n")).To(Equal([]string{path + " medium"}))
		},
		Entry("a < alone", "docs/a<b.md"),
		Entry("a { alone", "docs/a{b.md"),
		Entry("a ?", "docs/a?.md"),
	)

	It("gives nothing for a path that git ignores, one in a folder that no clone holds, or one that a command makes and git ignores", func() {
		tree := treeWith(reviewCommand, "@.planning/STATE.md @dist/out.md @node_modules/a/b.md @docs/gone.md\n")

		report := runOnce(doctor.Input{FS: ignoring(".planning/\n/dist\n", tree)})

		Expect(subjectsOf(report, brokenMention)).To(Equal([]string{"docs/gone.md"}))
		Expect(report.Complete).To(BeTrue())
	})

	It("blocks on a file beside the skill even where git ignores the path from the root", func() {
		tree := treeWith(skill, "@own.md\n")

		report := runOnce(doctor.Input{FS: ignoring("/own.md\n", tree)})

		Expect(findingsOf(report, brokenMention)).To(ConsistOf(HaveField("Blocking", true)))
	})

	DescribeTable("with a backslash blocks only where a file has the path with a / there (consensus panel round 27)",
		func(content, want string) {
			Expect(findingsIn(reviewCommand, content+"\n")).To(Equal([]string{want}))
		},
		Entry("between folders", `@docs\x.md`, `docs\x.md high`),
		Entry("after a dot", `@.\docs\x.md`, `.\docs\x.md high`),
		Entry("in quotes", `@"docs\my notes.md"`, `docs\my notes.md high`),
		Entry("before a space", `@docs/my\ notes.md`, "docs/my notes.md high"),
		Entry("before each of two spaces", `@docs/my\ old\ notes.md`, "docs/my old notes.md high"),
		Entry("where no file has the path", `@docs\gone.md`, `docs\gone.md medium`),
	)

	It("reads a Windows path as one outside the repository", func() {
		report := runOnce(doctor.Input{FS: treeWith(reviewCommand, `@C:\\work\\a.md`)})

		Expect(report.Findings).To(BeEmpty())
		expectNotices(report, notice(doctor.NoticeImportOutsideRoot, reviewCommand, true, doctor.NoticeDetail{Reason: doctor.ReasonAbsolute, Line: 1, Column: 1}))
	})

	DescribeTable("gives a notice of a file outside the repository",
		func(content string, reason doctor.NoticeReason, column int) {
			tree := treeWith(reviewCommand, content)
			tree["shared"] = link("../shared")

			report := runOnce(doctor.Input{FS: tree})

			Expect(report.Findings).To(BeEmpty())
			Expect(report.Notices).To(ContainElement(notice(doctor.NoticeImportOutsideRoot, reviewCommand, true, doctor.NoticeDetail{Reason: reason, Line: 1, Column: column})))
		},
		Entry("in the home folder, with no extension", "@~/notes", doctor.ReasonHome, 1),
		Entry("above the root, with no extension", "@../notes", doctor.ReasonAboveRoot, 1),
		Entry("through a link, with no extension", "@shared", doctor.ReasonSymlink, 1),
		Entry("in a comment after a !", "Now !<!-- @~/x.md -->", doctor.ReasonHome, 11),
	)

	It("gives no notice of a file outside the repository in a shell command, whose output takes its place", func() {
		Expect(runOnce(doctor.Input{FS: treeWith(reviewCommand, "Now !`cat @~/x.md @~/y.md` go\n")}).Complete).To(BeTrue())
	})

	It("says how each kind can be mended", func() {
		for content, words := range map[string]string{
			"(@docs/x.md)": "put a space before the @", "@docs/x.md:12": "#L10-20", "@docs/x.md然后x": "put a space after its path", "@docs/my notes.md": "in double quotes", `@docs/my\ notes.md`: "in double quotes", `@docs\gone.md`: "Write / between folders",
			"@docs/gone.md": "the mention can stay", "@infra/main.tf": "Doctor cannot tell",
		} {
			found := findingsOf(runOnce(doctor.Input{FS: treeWith(reviewCommand, content+"\n")}), brokenMention)
			Expect(found).To(ConsistOf(HaveField("Remediation", ContainSubstring(words))), content)
		}
	})

	It("quotes the shorter path that it found, and no more of the text", func() {
		found := findingsOf(runOnce(doctor.Input{FS: treeWith(reviewCommand, "(@docs/x.md[1])\n")}), brokenMention)

		Expect(found).To(HaveLen(1))
		Expect(found[0].Evidence.Text).To(Equal("@docs/x.md"))
		Expect(*found[0].Range).To(Equal(doctor.Range{StartLine: 1, StartColumn: 2, EndLine: 1, EndColumn: 12}))
	})

	It("ends a finding for a path over two lines where the path ends, and still reads what stands in it", func() {
		found := findingsOf(runOnce(doctor.Input{FS: treeWith(reviewCommand, "@\"docs/gone.md\n@docs/none.md x \"b\n")}), brokenMention)

		Expect(found).To(HaveLen(2))
		Expect(*found[0].Range).To(Equal(doctor.Range{StartLine: 1, StartColumn: 1, EndLine: 2, EndColumn: 18}))
		Expect(*found[1].Range).To(Equal(doctor.Range{StartLine: 2, StartColumn: 1, EndLine: 2, EndColumn: 14}))
	})
})
