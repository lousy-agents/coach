package noshow_test

import (
	"strings"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/noshow"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const (
	textAfterProblem = "The file is there, but Claude Code reads the text right after this @import as part of the file's name, so it loads nothing. " +
		"A path ends only at white space, and marks such as 。 or a quote, and letters of any script, do not end it."

	gluedProblem = "This @ stands right after another character, such as a quote, a bracket or a letter of a script without spaces. " +
		"The path is that of a file in the repository, but Claude Code reads an @import only at the start of a line, after white space or after a mark of Markdown, so it loads nothing for it."
	gluedAdvice = "If the file is meant to be loaded, put a space before the @ and one after the path. If it is only named, leave out the @, or put the path in a code span."
)

// warnsGlued is the verdict on an @ right after another character.
var warnsGlued = verdict{malformedImport, noshow.SeverityMedium, false, noshow.ConfidenceMedium, noshow.BasisHeuristic}

var _ = Describe("An @path that Claude Code loads nothing for because of the text it touches, though the file is there (Claude Code 2.1.358; #1487)", func() {
	present := fstest.MapFS{
		"docs/x.md": file(""), "docs/y.md": file(""), "package.json": file("{}"), "src/app.ts": file(""), "main.ts": file(""), "Makefile": file(""),
		"docs/设计.md": file(""), "docs/my notes.md": file(""),
	}

	Describe("text right after the path, which becomes part of the name", func() {
		DescribeTable("blocks where a missing file of that name would", func(content, subject string) {
			finding := onlyFinding(content, present)

			Expect(verdictOf(finding)).To(Equal(blocks))
			Expect(finding.Subject.Text).To(Equal(subject))
			Expect(finding.Problem).To(Equal(textAfterProblem))
			Expect(finding.Remediation).To(Equal(marksAdvice + notAnImport))
		},
			Entry("a full stop of Chinese and Japanese", "详见 @docs/x.md。\n", "docs/x.md。"),
			Entry("a comma, and a sentence that goes on", "详见 @docs/x.md，然后运行测试\n", "docs/x.md，然后运行测试"),
			Entry("a bracket that closes", "（见 @docs/x.md）\n", "docs/x.md）"),
			Entry("Japanese", "詳しくは @docs/x.mdを参照してください。\n", "docs/x.mdを参照してください。"),
			Entry("Korean", "자세한 내용은 @docs/x.md를 참고하세요.\n", "docs/x.md를"),
			Entry("ASCII brackets with Chinese in them", "先读 @docs/x.md(必读)\n", "docs/x.md(必读)"),
			Entry("a quote", "see \"the @docs/x.md\"\n", "docs/x.md\""),
			Entry("a full stop and a quote", "\"see @docs/x.md.\"\n", "docs/x.md.\""),
			Entry("a quote and a comma", "say \"read @package.json\", then go\n", "package.json\","),
			Entry("a single quote", "'see @docs/x.md'\n", "docs/x.md'"),
			Entry("curly quotes", "“see @docs/x.md”\n", "docs/x.md”"),
			Entry("a dash", "see @docs/x.md—it helps\n", "docs/x.md—it"),
			Entry("a configuration file", "設定は @package.json。\n", "package.json。"),
			Entry("code in a folder", "コードは @src/app.ts。\n", "src/app.ts。"),
			Entry("a name in Chinese", "见 @docs/设计.md。\n", "docs/设计.md。"),
			Entry("a name with a space", "见 @docs/my\\ notes.md。\n", "docs/my notes.md。"),
			Entry("a mark of emphasis that closes nothing", "see @docs/x.md* now\n", "docs/x.md*"),
			Entry("in a list item", "- 见 @docs/x.md。\n", "docs/x.md。"),
			Entry("a cell of a table and the next", "|File|Use|\n|---|---|\n| @docs/x.md|Style guide |\n", "docs/x.md|Style"),
			Entry("ASCII brackets with a word in them", "@docs/x.md(style)\n", "docs/x.md(style)"),
			Entry("a comma and a word", "@docs/x.md,then\n", "docs/x.md,then"),
			Entry("a semicolon and a word", "@docs/x.md;then\n", "docs/x.md;then"),
			Entry("a bracket that closes and a word", "( @docs/x.md)and\n", "docs/x.md)and"),
			Entry("in bold text", "**详见 @docs/x.md。**\n", "docs/x.md。"),
			Entry("the letters after an apostrophe (#1468)", "Follow @docs/x.md's rules.\n", "docs/x.md's"),
			Entry("the letters after an apostrophe, and a comma (#1468)", "@package.json's, then\n", "package.json's,"),
			Entry("the letters after an apostrophe on code in a folder (#1468)", "@src/app.ts's exports\n", "src/app.ts's"),
			Entry("a footnote's mark (consensus panel round 34, Q3)", "See @docs/x.md[^1] now.\n\n[^1]: A note.\n", "docs/x.md[^1]"),
		)

		It("does not block for code with no folder, which may be no file", func() {
			finding := onlyFinding("コードは @main.ts。\n", present)

			Expect(verdictOf(finding)).To(Equal(mayBeAnother))
			Expect(finding.Remediation).To(HavePrefix(cannotTell))
		})

		DescribeTable("does not block after a name with no extension, or with one that is a word too (consensus panel round 34, Q1)", func(content, subject string) {
			tree := fstest.MapFS{"Makefile": file(""), "LICENSE": file(""), "Cargo.lock": file(""), "docker/Dockerfile": file("")}

			finding := onlyFinding(content, tree)

			Expect(verdictOf(finding)).To(Equal(mayBeAnother))
			Expect(finding.Subject.Text).To(Equal(subject))
			Expect(finding.Problem).To(HavePrefix("The file is there, but Claude Code reads the "))
			Expect(finding.Remediation).To(Equal(cannotTell + marksAdvice + notAnImport))
		},
			Entry("a comma", "Read @Makefile, then go.\n", "Makefile,"),
			Entry("a full stop", "See @LICENSE.\n", "LICENSE."),
			Entry("a bracket", "(see @Makefile)\n", "Makefile)"),
			Entry("a full stop of Chinese", "见 @Makefile。\n", "Makefile。"),
			Entry("Japanese", "@Makefileを参照\n", "Makefileを参照"),
			Entry("a quote", "see \"the @Makefile\"\n", "Makefile\""),
			Entry("the letters after an apostrophe", "@Makefile's targets\n", "Makefile's"),
			Entry("a comma after .lock", "@Cargo.lock, then\n", "Cargo.lock,"),
			Entry("a comma after a name in a folder", "@docker/Dockerfile, then\n", "docker/Dockerfile,"),
			Entry("the letters after an apostrophe on a name in a folder", "@docker/Dockerfile's stages\n", "docker/Dockerfile's"),
		)

		DescribeTable("says of a second path right after the first how to load both (consensus panel round 34, Q3)", func(between string) {
			finding := onlyFinding("@docs/x.md"+between+"@docs/y.md\n", present)

			Expect(verdictOf(finding)).To(Equal(blocks))
			Expect(finding.Subject.Text).To(Equal("docs/x.md" + between + "@docs/y.md"))
			Expect(finding.Problem).To(Equal(eachPathProblem))
			Expect(finding.Remediation).To(Equal(eachPathAdvice + notAnImport))
		},
			Entry("a plus", "+"), Entry("an ampersand", "&"), Entry("a slash", "/"), Entry("nothing", ""),
			Entry("a comma", ","), Entry("a semicolon", ";"), Entry("a bar", "|"),
			Entry("a footnote's mark", "[^1]"), Entry("a footnote's mark and a comma", "[^1],"), Entry("the letters after an apostrophe", "'s+"), Entry("two commas", ",,"), Entry("a hyphen", "-"), Entry("an equals sign", "="), Entry("an arrow", "->"),
			Entry("brackets", "),("), Entry("brackets and a plus", ")+("), Entry("an exclamation mark", "!"), Entry("a colon", ":"), Entry("quotes", "\",\""),
			Entry("a star and a comma", "*,"), Entry("a name that is no file", "+@alice+"), Entry("a slash after an @", "+@/,"), Entry("a word in brackets", "(style),"),
		)

		DescribeTable("blocks on code and a document after it, and warns twice of code beside two other names", func(content string, want verdict, subjects ...string) {
			report := runOnce(noshow.Input{FS: claudeTree(content, present)})

			Expect(subjectsOf(report, malformedImport)).To(Equal(subjects))
			for _, finding := range findingsOf(report, malformedImport) {
				Expect(verdictOf(finding)).To(Equal(want))
			}
		},
			Entry("a document", "@main.ts+@docs/x.md\n", blocks, "main.ts+@docs/x.md"),
			Entry("a line of code and a document", "@main.ts:12,@docs/x.md\n", blocks, "main.ts:12,@docs/x.md"),
			Entry("a missing document and one that is there", "@docs/gone.md+@docs/x.md\n", blocks, "docs/gone.md+@docs/x.md"),
			Entry("two lines of code", "@main.ts:12,@src/app.ts:3\n", warnsGlued, "main.ts:12,@src/app.ts:3"),
			Entry("a line of code and a name", "@main.ts:12,@Makefile\n", mayBeAnother, "main.ts:12,@Makefile"),
			Entry("two", "@main.ts+@Makefile\n@main.ts+@LICENSE\n", mayBeAnother, "main.ts+@Makefile", "main.ts+@LICENSE"),
		)

		DescribeTable("blocks on two paths only when one would block by itself (review of PR 1504, M12)", func(content string, want verdict) {
			tree := claudeTree(content, present)
			tree["logo.png"] = file("")

			report := runOnce(noshow.Input{FS: tree})

			Expect(findingsOf(report, malformedImport)).To(HaveLen(1))
			Expect(verdictOf(findingsOf(report, malformedImport)[0])).To(Equal(want))
		},
			Entry("a name and a folder", "@Makefile,@docs/\n", mayBeAnother), Entry("a folder and a name", "@docs/,@Makefile\n", mayBeAnother),
			Entry("a name and a picture", "@Makefile,@logo.png\n", mayBeAnother), Entry("a picture and a name", "@logo.png,@Makefile\n", mayBeAnother),
			Entry("code and a file outside", "@main.ts,@~/x.md\n", mayBeAnother), Entry("a file outside and code", "@~/x.md,@main.ts\n", mayBeAnother),
			Entry("a document and a folder", "@docs/x.md,@docs/\n", blocks), Entry("a file outside and a document", "@~/x.md,@docs/x.md\n", blocks),
			Entry("a name and a folder, beside a document that is loaded", "@docs/x.md\n\n@docs/x.md,@Makefile,@docs/\n", mayBeAnother),
		)

		DescribeTable("names only the path that is a file's, after a name that is none", func(content, subject string, want verdict) {
			finding := onlyFinding(content, present)

			Expect(verdictOf(finding)).To(Equal(want))
			Expect(finding.Subject.Text).To(Equal(subject))
			Expect(finding.Problem).To(Equal(eachPathProblem))
		},
			Entry("a user", "cc @alice,@docs/x.md\n", "docs/x.md", blocks), Entry("a file that is not there", "@LICENSE+@docs/x.md\n", "docs/x.md", blocks),
			Entry("a name that may be no file either", "@alice,@Makefile\n", "Makefile", mayBeAnother), Entry("a letter's mark", "@R&amp;@docs/x.md\n", "docs/x.md", blocks),
		)

		It("tells the paths apart in a text that a report quotes only in part", func() {
			finding := onlyFinding("@docs/x.md,@docs/y.md,"+strings.Repeat("z", 2000)+"\n", present)

			Expect(finding.Subject.Truncated).To(BeTrue())
			Expect(finding.Problem).To(Equal(eachPathProblem))
		})

		It("says nothing of a second path that claudeMdExcludes names", func() {
			tree := claudeTree("@docs/x.md+@docs/y.md\n", present)
			tree[".claude/settings.json"] = file(`{"claudeMdExcludes": ["/docs/y.md", "**/docs/y.md"]}`)

			Expect(onlyFindingIn(tree).Problem).To(Equal(textAfterProblem))
		})

		DescribeTable("says nothing of a second path where the text after the @ is none", func(content string) {
			finding := onlyFinding(content, present)

			Expect(verdictOf(finding)).To(Equal(blocks))
			Expect([]string{finding.Problem, finding.Remediation}).To(Equal([]string{textAfterProblem, marksAdvice + notAnImport}))
		},
			Entry("a branch", "@docs/x.md@main\n"), Entry("a version", "@package.json@1.0.0\n"), Entry("a user", "@docs/x.md/@alice\n"),
		)

		DescribeTable("blocks after ./ or ../, which only a path starts with", func(at, content string) {
			tree := fstest.MapFS{"CLAUDE.md": file("@a/b.md\n"), "a/b.md": file(""), "Makefile": file(""), "a/LICENSE": file("")}
			tree[at] = file(content)

			finding := onlyFindingIn(tree)
			Expect(verdictOf(finding)).To(Equal(blocks))
			Expect(finding.Problem).To(Equal(textAfterProblem))
		},
			Entry("a name with no extension", "CLAUDE.md", "@./Makefile's targets\n"), Entry("one in a folder", "CLAUDE.md", "@./a/LICENSE's text\n"),
			Entry("a footnote's mark", "CLAUDE.md", "@./Makefile[^1]\n"),
			Entry("one above", "a/b.md", "@../Makefile's targets\n"), Entry("a quote", "CLAUDE.md", "see \"the @./Makefile\"\n"),
		)

		It("says of two paths that rise out of a deep folder, whose text would rise above the root as one, what it says of any two", func() {
			tree := claudeTree("@a/b/c/d.md\n", fstest.MapFS{"docs/x.md": file(""), "README.md": file(""), "a/b/c/d.md": file("@../../../README.md+@../../../docs/x.md\n")})

			finding := onlyFindingIn(tree)

			Expect(verdictOf(finding)).To(Equal(blocks))
			Expect([]string{finding.Problem, finding.Remediation}).To(Equal([]string{eachPathProblem, eachPathAdvice + notAnImport}))
		})

		It("warns once in a file of a name that may be no file", func() {
			tree := claudeTree("@Makefile, @Makefile. and @Makefile's\n", present)
			tree[".claude/CLAUDE.md"] = file("@./gone.md\n")

			report := runOnce(noshow.Input{FS: tree, Limits: noshow.Limits{MaxEdges: 2}})

			Expect(report.Complete).To(BeTrue())
			Expect(subjectsOf(report, malformedImport)).To(ConsistOf("Makefile,", "./gone.md"))
		})

		It("places the whole of what Claude Code reads", func() {
			finding := onlyFinding("见 @docs/x.md。\n", present)

			Expect(finding.Evidence.Text).To(Equal("@docs/x.md。"))
			Expect(finding.Range).To(Equal(&noshow.Range{StartLine: 1, EndLine: 1, StartColumn: 5, EndColumn: 18}))
		})

		It("says of one past the fourth level what else keeps it from loading", func() {
			tree := importChain("见 @5.md。\n")
			tree["5.md"] = file("")

			report := runOnce(noshow.Input{FS: tree})

			Expect(report.Findings).To(HaveLen(1))
			Expect(report.Findings[0].RuleID).To(Equal(tooDeepImport))
			Expect(report.Findings[0].Problem).To(Equal(tooDeepProblem + " " + textAfterProblem))
		})

		It("finds the longest name that is a file's", func() {
			tree := fstest.MapFS{"docs/a.md": file(""), "docs/a.md和b.md": file("")}

			Expect(onlyFinding("见 @docs/a.md和b.md。\n", tree).Subject.Text).To(Equal("docs/a.md和b.md。"))
		})
	})

	Describe("text right after the path of a file that is not there either (consensus panel rounds 29, Q2, and 31, Q2)", func() {
		DescribeTable("gives what the path without the text would", func(content, subject string, want verdict) {
			finding := onlyFinding(content, present)

			Expect(verdictOf(finding)).To(Equal(want))
			Expect(finding.Subject.Text).To(Equal(subject))
			Expect(finding.Problem).To(Equal(missingProblem))
			Expect(finding.Remediation).To(HaveSuffix(missingAdvice + missingMarkAdvice + notAnImport))
		},
			Entry("a full stop", "详见 @docs/gone.md。\n", "docs/gone.md。", blocks),
			Entry("a comma, and a sentence that goes on", "详见 @docs/gone.md，然后运行测试\n", "docs/gone.md，然后运行测试", blocks),
			Entry("a bracket as wide as a letter", "（见 @gone.json）\n", "gone.json）", blocks),
			Entry("a curly quote", "“see @docs/gone.md”\n", "docs/gone.md”", blocks),
			Entry("a quote", "\"see @docs/gone.md\"\n", "docs/gone.md\"", blocks),
			Entry("a full stop and a quote", "\"see @docs/gone.md.\"\n", "docs/gone.md.\"", blocks),
			Entry("Japanese", "詳しくは @docs/gone.mdを参照\n", "docs/gone.mdを参照", blocks),
			Entry("Korean", "자세한 내용은 @docs/gone.md를 참고하세요.\n", "docs/gone.md를", blocks),
			Entry("a single quote", "'see @docs/gone.md'\n", "docs/gone.md'", blocks),
			Entry("the letters after an apostrophe (consensus panel round 34, Q2)", "Follow @docs/gone.md's rules.\n", "docs/gone.md's", blocks),
			Entry("the letters after an apostrophe on what may be a package", "@org/chart.js's API\n", "org/chart.js's", mayBeAnother),
			Entry("the letters after an apostrophe on code with no folder", "@main.py's\n", "main.py's", mayBeAnother),
			Entry("a mark and then Chinese", "先读 @docs/gone.md(必读)\n", "docs/gone.md(必读)", blocks),
			Entry("Japanese after code with no folder", "@main.pyを実行\n", "main.pyを実行", mayBeAnother),
			Entry("a path with ./", "详见 @./gone.md。\n", "./gone.md。", blocks),
			Entry("a second path", "详见 @docs/gone.md、@docs/lost.md。\n", "docs/gone.md、@docs/lost.md。", blocks),
			Entry("a name that may be a package", "用 @org/chart.js。\n", "org/chart.js。", mayBeAnother),
			Entry("code with no folder", "用 @gone.ts。\n", "gone.ts。", mayBeAnother),
		)

		DescribeTable("reads a name of other scripts whole when it ends as a file's does", func(name string) {
			finding := onlyFinding("@"+name+"\n", present)

			Expect(finding.Subject.Text).To(Equal(name))
			Expect(finding.Remediation).To(Equal(missingAdvice + notAnImport))
		},
			Entry(nil, "docs/日本語.md"), Entry(nil, "a.md参照.md"), Entry(nil, "docs/notes_v2.md"),
		)

		It("warns when git ignores the file", func() {
			tree := claudeTree("详见 @docs/mine.md。\n", fstest.MapFS{".gitignore": file("docs/mine.md\n")})

			report := runOnce(noshow.Input{FS: tree})

			Expect(report.Findings).To(HaveLen(1))
			Expect(verdictOf(report.Findings[0])).To(Equal(warnsIgnored))
		})

		It("says nothing of a file that claudeMdExcludes names", func() {
			tree := claudeTree("详见 @docs/x.md。\n", fstest.MapFS{"docs/x.md": file(""), ".claude/settings.json": file(`{"claudeMdExcludes": ["**/docs/x.md"]}`)})

			expectNoFindings(runOnce(noshow.Input{FS: tree}))
		})
	})

	Describe("another character right before the @", func() {
		DescribeTable("warns, and names the file alone", func(content string, column int) {
			finding := onlyFinding(content, present)

			Expect(verdictOf(finding)).To(Equal(warnsGlued))
			Expect([]string{finding.Subject.Text, finding.Evidence.Text}).To(Equal([]string{"docs/x.md", "@docs/x.md"}))
			Expect(finding.Range).To(Equal(&noshow.Range{StartLine: 1, EndLine: 1, StartColumn: column, EndColumn: column + len("@docs/x.md")}))
			Expect(finding.Problem).To(Equal(gluedProblem))
			Expect(finding.Remediation).To(Equal(gluedAdvice))
		},
			Entry("Chinese", "详见@docs/x.md\n", 7),
			Entry("Chinese, with a mark after the path", "详见@docs/x.md。\n", 7),
			Entry("Japanese on both sides", "詳しくは@docs/x.mdを参照\n", 13),
			Entry("a colon as wide as a letter", "请阅读：@docs/x.md\n", 13),
			Entry("brackets as wide as a letter", "（@docs/x.md）\n", 4),
			Entry("brackets", "See (@docs/x.md) first\n", 6),
			Entry("corner brackets", "请先阅读「@docs/x.md」。\n", 16),
			Entry("quotes", "\"@docs/x.md\"\n", 2),
			Entry("a quote and more after the path", "See \"@docs/x.md\", then go\n", 6),
			Entry("single quotes", "'@docs/x.md'\n", 2),
			Entry("curly quotes", "“@docs/x.md”\n", 4),
			Entry("a _ that opens no emphasis", "_@docs/x.md now\n", 2),
			Entry("two of them in brackets", "See (__@docs/x.md) first\n", 8),
			Entry("a dash", "see—@docs/x.md\n", 7),
			Entry("a #section", "详见@docs/x.md#setup\n", 7),
			Entry("in a list item", "- 规则：@docs/x.md\n", 12),
			Entry("in a quote", "> \"@docs/x.md\"\n", 4),
			Entry("a cell of a table with text in the next (review of PR 1492, M5)", "|@docs/x.md|Style guide|\n", 2),
			Entry("brackets and a word right after them", "(@docs/x.md)and more\n", 2),
			Entry("a square bracket", "[@docs/x.md] now\n", 2),
			Entry("a brace", "{@docs/x.md} now\n", 2),
			Entry("a tilde", "~@docs/x.md now\n", 2),
			Entry("a semicolon", "a;@docs/x.md now\n", 3),
			Entry("a comma", "a,@docs/x.md now\n", 3),
			Entry("after a comment on its line", "<!-- 注 -->\"@docs/x.md\"\n", 14),
			Entry("a bracket, with the letters after an apostrophe (#1468)", "(@docs/x.md's rules)\n", 2),
		)

		It("records what the @ names, and does not read it", func() {
			report := runOnce(noshow.Input{FS: claudeTree("详见@docs/x.md\n", fstest.MapFS{"docs/x.md": file("@gone.md\n")})})

			Expect(edgeStatuses(report)).To(Equal([][2]string{{"docs/x.md", "glued"}}))
			Expect(report.Facts.Edges[0].To).To(Equal("docs/x.md"))
			Expect(subjectsOf(report, malformedImport)).To(Equal([]string{"docs/x.md"}))
		})

		It("says nothing where Claude Code loads the file all the same", func() {
			report := runOnce(noshow.Input{FS: claudeTree("@docs/x.md\n\nThe rules (@docs/x.md) come first.\n", present)})

			expectNoFindings(report)
			Expect(edgeStatuses(report)).To(Equal([][2]string{{"docs/x.md", "ok"}}))
		})

		It("still warns past the fourth level, where the @ is no import either", func() {
			tree := importChain("见(@5.md)\n")
			tree["5.md"] = file("")

			report := runOnce(noshow.Input{FS: tree})

			Expect(report.Findings).To(HaveLen(1))
			Expect(verdictOf(report.Findings[0])).To(Equal(warnsGlued))
		})

		It("does not count toward the mentions that max_edges bounds", func() {
			tree := claudeTree(strings.Repeat("(@team/lead)\n", 9)+"\n@gone.md\n", nil)

			report := runOnce(noshow.Input{FS: tree, Limits: noshow.Limits{MaxEdges: 2}})

			Expect(report.Complete).To(BeTrue())
			Expect(subjectsOf(report, malformedImport)).To(Equal([]string{"gone.md"}))
		})
	})

	Describe("what max_edges counts (review of PR 1492, M6)", func() {
		limited := func(content string, more fstest.MapFS) noshow.Report {
			return runOnce(noshow.Input{FS: claudeTree(content, more), Limits: noshow.Limits{MaxEdges: 2}})
		}

		It("counts no path of a file that Claude Code loads, however often it is named", func() {
			report := limited("@docs/x.md\n\n"+strings.Repeat("Read (@docs/x.md) first.\n\n", 9), present)

			expectNoFindings(report)
			Expect(report.Complete).To(BeTrue())
		})

		It("keeps one for each file and target", func() {
			report := limited(strings.Repeat("Read (@docs/x.md) or (@./docs/x.md).\n\n", 9)+"(@docs/y.md)\n", present)

			Expect(subjectsOf(report, malformedImport)).To(Equal([]string{"docs/x.md", "docs/y.md"}))
			Expect(report.Complete).To(BeTrue())
		})

		It("counts no name of a file that is not there (L14)", func() {
			report := limited("(@docs/a.md) (@docs/b.md) (@docs/c.md) (@docs/d.md)\n", nil)

			expectNoFindings(report)
			Expect(report.Complete).To(BeTrue())
		})

		It("counts no path of a file that a later import loads (L14)", func() {
			tree := fstest.MapFS{"docs/z.md": file(""), "docs/x.md": file(""), "docs/y.md": file("")}

			report := limited("(@docs/x.md) (@docs/y.md) (@docs/z.md)\n\n@docs/x.md\n", tree)

			Expect(subjectsOf(report, malformedImport)).To(Equal([]string{"docs/y.md", "docs/z.md"}))
			Expect(report.Complete).To(BeTrue())
		})

		It("decides no reading of claudeMdExcludes, since such a finding never blocks (L15)", func() {
			tree := fstest.MapFS{"docs/z.md": file(""), "docs/x.md": file(""), "docs/y.md": file(""), sharedSettings: settingsWithMore("**/sub/CLAUDE.md"), "sub/CLAUDE.md": file("(@../docs/x.md) (@../docs/y.md) (@../docs/z.md)\n")}

			report := limited("Text.\n", tree)

			Expect(unverifiedIn(report)).To(HaveEach(HaveField("Incomplete", false)))
			Expect(report.Complete).To(BeTrue())
		})

		DescribeTable("never leaves out what blocks for them, and says when it left some of them out", func(more fstest.MapFS, content string) {
			tree := fstest.MapFS{"docs/z.md": file(""), "docs/x.md": file(""), "docs/y.md": file("")}
			for name, given := range more {
				tree[name] = given
			}

			report := limited(content, tree)

			Expect(subjectsOf(report, malformedImport)).To(ContainElement("./gone.md"))
			Expect(report.IncompleteCauses).To(Equal([]noshow.IncompleteCause{{Code: noshow.NoticeLimitReached, Count: 1}}))
		},
			Entry("in the same file", nil, "(@docs/x.md) (@docs/y.md) (@docs/z.md)\n\n@./gone.md\n"),
			Entry("in another file", fstest.MapFS{".claude/CLAUDE.md": file("(@../docs/x.md) (@../docs/y.md) (@../docs/z.md)\n")}, "@./gone.md\n"),
		)
	})

	It("tries the shortest of many paths that one text may hold", func() {
		content := "见 @docs/x.md" + strings.Repeat("和a.md", 12) + "\n"

		Expect(onlyFinding(content, present).Problem).To(Equal(textAfterProblem))
	})

	It("warns for a path with a dot in front in a rule, from the rule's own folder and not from the root", func() {
		tree := fstest.MapFS{".claude/rules/a.md": file("See (@../notes/x.md) and (@./docs/y.md).\n"), ".claude/notes/x.md": file(""), "docs/y.md": file("")}

		Expect(subjectsOf(runOnce(noshow.Input{FS: tree}), malformedImport)).To(Equal([]string{"../notes/x.md"}))
	})

	It("reports each of two paths with only a mark between them", func() {
		report := runOnce(noshow.Input{FS: claudeTree("详见 @docs/x.md、@docs/y.md。\n", present)})

		Expect(subjectsOf(report, malformedImport)).To(Equal([]string{"docs/x.md、@docs/y.md。", "docs/y.md"}))
	})

	It("reports both of two such paths when the first is missing", func() {
		report := runOnce(noshow.Input{FS: claudeTree("详见 @docs/gone.md和@docs/y.md\n", present)})

		Expect(subjectsOf(report, malformedImport)).To(Equal([]string{"docs/gone.md和@docs/y.md", "docs/y.md"}))
	})

	DescribeTable("says nothing", func(content string) {
		report := runOnce(noshow.Input{FS: claudeTree(content, present)})

		expectNoFindings(report)
		Expect(report.Complete).To(BeTrue())
		Expect(importedFiles(report)).To(BeEmpty())
	},
		Entry("where no file has the name, and it has no extension before the letters", "@docs/READMEを参照 @docs/日を参照\n"),
		Entry("where no file has the name before a mark of ASCII alone", "see @docs/gone.md* and @docs/gone.json|\n"),
		Entry("where no file has the name before a mark of ASCII and a word", "see @docs/gone.md|Style and @docs/gone.md(style) and @docs/gone.md,then\n"),
		Entry("where no file has the name before the letters after an apostrophe, and it has no extension", "@alice's, @types/node's and @acme.org's\n"),
		Entry("where no file has the name before a footnote's mark or a second path", "@docs/gone.md[^1] and @docs/gone.md+@docs/lost.md\n"),
		Entry("where text that can go on a file's name follows the path (consensus panel round 34, Q3)", "@docs/x.md-old @docs/x.md=1 @docs/x.md_old @docs/x.md.bak @docs/x.md[1]\n"),
		Entry("of a second @ inside a path", "@scope/@docs/x.md\n"),
		Entry("of an address or a package with its version", "@me@example.org @core@17.0.0 @scope/core@17.0.0\n"),
		Entry("where no file has a name that reads as no path before the mark", "请问 @reviewer。 @types/node。 @team/lead！ @a@b.md。\n"),
		Entry("where no file has the name after a character", "详见@docs/gone.md and (@gone.md)\n"),
		Entry("of a name with no extension right after a character (#1500)", "(@Makefile) and \"@Makefile\"\n"),
		Entry("of a path in a code span", "详见 `@docs/x.md`。\n"),
		Entry("of a path in a code span in a list item, with a mark", "- 详见 ` @docs/x.md。`\n"),
		Entry("of two paths in a code span in a list item, one outside the repository", "- ` @~/x.md,@docs/x.md`\n"),
		Entry("of a path in a code block", "```\n\"@docs/x.md\"\n```\n"),
		Entry("of a path in a comment", "<!--\n\"@docs/x.md\"\n-->\n"),
		Entry("in a link's title", "详见 [规则](docs/x.md \"见(@docs/x.md)\")。\n"),
		Entry("of a folder", "（@docs）\n"),
		Entry("of an address", "me@docs/x.md, a.b@package.json and <me@package.json>\n"),
		Entry("of a scope or a name after :, -, + or =, or after a letter or a digit and _", "npm:@package.json x_@package.json a1__@package.json é_@package.json a-@package.json +@package.json k=@package.json\n"),
		Entry("of an @ that a backslash escapes", "\\@docs/x.md\n"),
	)

	It("follows an import that white space or Markdown sets apart from Chinese text", func() {
		report := runOnce(noshow.Input{FS: claudeTree("详见 @docs/x.md 。\n\n**规则**@docs/y.md\n", present)})

		expectNoFindings(report)
		Expect(importedFiles(report)).To(Equal([]string{"docs/x.md", "docs/y.md"}))
	})
})
