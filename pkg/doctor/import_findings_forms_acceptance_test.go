package doctor_test

import (
	"strings"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const statusNotText = "not-text"

// onlyFinding returns the one finding content gives beside more, and fails when there is not exactly one.
func onlyFinding(content string, more fstest.MapFS) doctor.Finding {
	GinkgoHelper()
	return onlyFindingIn(claudeTree(content, more))
}

func onlyFindingIn(tree fstest.MapFS) doctor.Finding {
	GinkgoHelper()
	report := runOnce(doctor.Input{FS: tree})
	Expect(report.Findings).To(HaveLen(1))
	Expect(report.Complete).To(BeTrue())
	return report.Findings[0]
}

// onlyOutsideFinding is onlyFinding for an import of a file outside the repository, which leaves the run incomplete.
func onlyOutsideFinding(content string) doctor.Finding {
	GinkgoHelper()
	report := runOnce(doctor.Input{FS: claudeTree(content, nil)})
	Expect(report.Findings).To(HaveLen(1))
	Expect(report.IncompleteCauses).To(Equal([]doctor.IncompleteCause{{Code: doctor.NoticeImportOutsideRoot, Count: 1}}))
	return report.Findings[0]
}

var _ = Describe("What doctor says of an import Claude Code does not load (consensus panel round 22; Claude Code 2.1.358)", func() {
	Describe("a missing file blocks when its path is clearly one, wherever the import stands", func() {
		DescribeTable("it is reported", func(content, subject string) {
			finding := onlyFinding(content, nil)

			Expect(finding.RuleID).To(Equal(malformedImport))
			Expect(finding.Blocking).To(BeTrue())
			Expect(finding.Confidence).To(Equal(doctor.ConfidenceHigh))
			Expect(finding.Subject.Text).To(Equal(subject))
		},
			Entry("at the start of a line", "@docs/gone.md\n", "docs/gone.md"),
			Entry("in a sentence", "Read @docs/gone.md first\n", "docs/gone.md"),
			Entry("in a list item", "- git workflow @docs/gone.md\n", "docs/gone.md"),
			Entry("right after a list marker", "* @docs/gone.md\n", "docs/gone.md"),
			Entry("in a paragraph that goes on after four spaces", "Read\n    @docs/gone.md\n", "docs/gone.md"),
			Entry("in a list item's second paragraph", "1. Read\n\n    @docs/gone.md\n", "docs/gone.md"),
			Entry("in a heading", "## See @docs/gone.md\n", "docs/gone.md"),
			Entry("in a quote", "> See @docs/gone.md\n", "docs/gone.md"),
			Entry("in emphasis", "See **@docs/gone.md** first\n", "docs/gone.md"),
			Entry("in a link's text", "See [the rules @docs/gone.md](https://example.com)\n", "docs/gone.md"),
			Entry("in a table", "| a | b |\n| - | - |\n| @docs/gone.md | c |\n", "docs/gone.md"),
			Entry("with no extension and ./ in a sentence", "Read @./Makefile first\n", "./Makefile"),
		)

		It("is reported with ../ and no extension", func() {
			report := runOnce(doctor.Input{FS: fstest.MapFS{"app/CLAUDE.md": file("Read @../docs/rules first\n")}})

			Expect(subjectsOf(report, malformedImport)).To(Equal([]string{"../docs/rules"}))
		})

		It("leaves a path that rises above the root to the external rule", func() {
			finding := onlyOutsideFinding("Read @../gone.md first\n")

			Expect([]any{finding.RuleID, finding.Blocking}).To(Equal([]any{externalImport, false}))
		})
	})

	Describe("a #section, which Claude Code drops", func() {
		It("does not keep an import from finding its file", func() {
			report := runOnce(doctor.Input{FS: docsTree("See @./docs/a.md#setup and @docs/a.md#a#b\n")})

			expectNoFindings(report)
			Expect(importedFiles(report)).To(Equal([]string{"docs/a.md"}))
		})

		It("is quoted as evidence and left out of the subject when the file is missing", func() {
			finding := onlyFinding("@docs/gone.md#setup\n", nil)

			Expect(finding.Subject.Text).To(Equal("docs/gone.md"))
			Expect(finding.Evidence.Text).To(Equal("@docs/gone.md#setup"))
			Expect(finding.Range).To(Equal(&doctor.Range{StartLine: 1, EndLine: 1, StartColumn: 1, EndColumn: 20}))
		})
	})

	Describe("punctuation after a path", func() {
		It("is cut after .md, so an import in a sentence works", func() {
			report := runOnce(doctor.Input{FS: docsTree("Read @docs/a.md, then (see @docs/a.md). Or @docs/a.md!\n")})

			expectNoFindings(report)
			Expect(report.Facts.Edges).To(HaveLen(3))
		})

		It("is left out of the subject when the .md file is missing", func() {
			Expect(onlyFinding("Read @docs/gone.md, then\n", nil).Subject.Text).To(Equal("docs/gone.md"))
		})

		It("stays part of any other name, so an import of a file that is there loads nothing, and the finding says why", func() {
			finding := onlyFinding("Scripts are in @package.json, and\n", fstest.MapFS{"package.json": file("{}")})

			Expect([]any{finding.RuleID, finding.Blocking, finding.Subject.Text}).To(Equal([]any{malformedImport, true, "package.json,"}))
			Expect(finding.Problem).To(And(ContainSubstring("The file is there"), ContainSubstring("punctuation")))
			Expect(finding.Remediation).To(ContainSubstring("ut a space right after the path"))
			Expect(finding.Problem + finding.Remediation).NotTo(ContainSubstring("package.json"))
		})

		DescribeTable("is told apart from a missing file, for each mark a sentence puts there", func(written string) {
			finding := onlyFinding("a @"+written+" b\n", fstest.MapFS{"data.json": file("{}")})

			Expect(finding.Problem).To(ContainSubstring("The file is there"))
		},
			Entry(nil, "data.json."), Entry(nil, "data.json,"), Entry(nil, "data.json;"), Entry(nil, "data.json:"), Entry(nil, "data.json!"),
			Entry(nil, "data.json?"), Entry(nil, "data.json)"), Entry(nil, "data.json]"), Entry(nil, "data.json}"), Entry(nil, "data.json)."),
			Entry(nil, "./data.json,"),
		)

		It("is named in the fix when the file is missing too", func() {
			finding := onlyFinding("Scripts are in @package.json, and\n", nil)

			Expect(finding.Problem).To(ContainSubstring("does not exist"))
			Expect(finding.Remediation).To(ContainSubstring("ut a space right after the path"))
		})

		It("reports a folder as a folder, with a comma after it too", func() {
			finding := onlyFinding("See @./docs, too\n", fstest.MapFS{"docs/a.md": file("")})

			Expect([]any{finding.RuleID, finding.Blocking}).To(Equal([]any{unreadImport, false}))
		})

		It("makes no path of a call, whose closing mark belongs to it", func() {
			report := runOnce(doctor.Input{FS: claudeTree("Mark it @Import(app.json) or @Use(rules.md), or @Get[a.json].\n", nil)})

			expectNoFindings(report)
			Expect(report.Facts.Edges).To(BeEmpty())
		})
	})

	Describe("a backslash that is not before a space, where Claude Code ends the path", func() {
		It("reports a path written with backslashes, and says why it loads nothing", func() {
			finding := onlyFinding(`@docs\a.md`+"\n", fstest.MapFS{"docs/a.md": file("")})

			Expect([]any{finding.RuleID, finding.Blocking, finding.Subject.Text}).To(Equal([]any{malformedImport, true, `docs\a.md`}))
			Expect(finding.Evidence.Text).To(Equal(`@docs\a.md`))
			Expect(finding.Problem).To(ContainSubstring("backslash"))
			Expect(finding.Remediation).To(ContainSubstring("Write / between folders"))
		})

		It("leaves out the mark after such a path in a sentence", func() {
			Expect(onlyFinding(`Read @docs\gone.md, then`, nil).Subject.Text).To(Equal(`docs\gone.md`))
		})

		It("reports it although a file has that very name, since Claude Code does not load it", func() {
			Expect(onlyFinding(`@docs\a.md`, fstest.MapFS{`docs\a.md`: file("")}).Subject.Text).To(Equal(`docs\a.md`))
		})

		It("follows the file the part before it names", func() {
			report := runOnce(doctor.Input{FS: claudeTree(`@rules\a.md`, fstest.MapFS{"rules": file("@gone.md\n")})})

			Expect(importedFiles(report)).To(Equal([]string{"rules"}))
			Expect(subjectsOf(report, malformedImport)).To(Equal([]string{"gone.md"}))
		})

		It("reports a name whose _ is escaped, which Claude Code cuts there", func() {
			Expect(onlyFinding(`See @docs/my\_file.md first`, fstest.MapFS{"docs/my_file.md": file("")}).Subject.Text).To(Equal(`docs/my\_file.md`))
		})

		It("leaves a path outside the repository to the external rule", func() {
			Expect(onlyOutsideFinding(`@~/notes\a.md`).RuleID).To(Equal(externalImport))
		})

		DescribeTable("says nothing of", func(content string) {
			report := runOnce(doctor.Input{FS: claudeTree(content, nil)})

			expectNoFindings(report)
			Expect(report.Facts.Edges).To(BeEmpty())
		},
			Entry("a token that is not clearly a path", `Run @team\all now`),
			Entry("an @ with a backslash before it, which is text", `Write \@docs/gone.md`),
		)

		It("reports a path that starts with ..\\ too, though .. itself lies outside the tree", func() {
			report := runOnce(doctor.Input{FS: docsTree(`@..\docs\a.md`)})

			Expect(subjectsOf(report, malformedImport)).To(Equal([]string{`..\docs\a.md`}))
			Expect(report.Findings).To(HaveLen(1))
			Expect(report.Findings[0].Problem).To(ContainSubstring("backslash"))
		})

		It("reads a backslash at a line's end as the line break it is", func() {
			report := runOnce(doctor.Input{FS: docsTree("@docs/a.md\\\nnext\n")})

			expectNoFindings(report)
			Expect(importedFiles(report)).To(Equal([]string{"docs/a.md"}))
		})
	})

	Describe("text in a list item that is code, a comment, HTML or a link's title, which Claude Code reads for imports although its documentation says that it skips code", func() {
		DescribeTable("a file that is there is followed, as Claude Code loads it", func(content string) {
			report := runOnce(doctor.Input{FS: claudeTree(content, fstest.MapFS{"a.md": file("@gone.md\n")})})

			Expect(importedFiles(report)).To(Equal([]string{"a.md"}))
			Expect(subjectsOf(report, malformedImport)).To(Equal([]string{"gone.md"}))
		},
			Entry("in a code span", "- run `cat @a.md | sort` first\n"),
			Entry("in a comment", "- text <!-- @a.md --> more\n"),
			Entry("in an attribute", "- text <a title=\" @a.md \">b</a>\n"),
			Entry("in a link's title", "- [b](c \"see @a.md now\")\n"),
			Entry("in a code span after a comment that starts its line", "<!-- a --> `cat @a.md | sort`\n"),
		)

		DescribeTable("a missing one is never reported, since its author wrote it as code or a note", func(content string) {
			report := runOnce(doctor.Input{FS: claudeTree(content, fstest.MapFS{"docs/a.txt": file(""), "logo.png": file("")})})

			expectNoFindings(report)
			Expect(report.Facts.Edges).To(BeEmpty())
			Expect(report.Complete).To(BeTrue())
		},
			Entry("in a code span", "- run `cat @./gone.md | sort` first\n"),
			Entry("in a code span, with ./ and the span's end after it", "- run `cat @./gone.md`\n"),
			Entry("in a comment", "- text <!-- @docs/gone.md --> more\n"),
			Entry("in an attribute", "- text <a title=\" @docs/gone.md \">b</a>\n"),
			Entry("in a code span, a folder", "- run `ls @./docs now`\n"),
			Entry("in a code span, a file that is not text", "- run `open @logo.png now`\n"),
			Entry("in a code span, a home path", "- run `cat @~/notes.md now`\n"),
			Entry("in a code span, an absolute path", "- run `cat @/etc/x.md now`\n"),
			Entry("in a code span, with backslashes", "- run `type @docs\\gone.md now`\n"),
			Entry("in a code span, with punctuation", "- run `cat @data.json, now`\n"),
		)

		It("does not count them toward max_edges, so a list of commands hides no other import", func() {
			tree := claudeTree(strings.Repeat("- `npm i @types/node`\n", 9), fstest.MapFS{".claude/rules/z.md": file("@gone.md\n")})

			report := runOnce(doctor.Input{FS: tree, Limits: doctor.Limits{MaxEdges: 2}})

			Expect(subjectsOf(report, malformedImport)).To(Equal([]string{"gone.md"}))
			Expect(report.Complete).To(BeTrue())
		})

		It("still finds what stands after them when the imports are at max_edges", func() {
			tree := claudeTree("@gone.md and @reviewer\n\n- `npm i @types/node`\n", nil)

			Expect(runOnce(doctor.Input{FS: tree, Limits: doctor.Limits{MaxEdges: 1}}).Complete).To(BeTrue())
		})

		It("is less sure of one that is there and could not be read", func() {
			tree := claudeTree("- run ` @big.md `\n", fstest.MapFS{"big.md": file(strings.Repeat("a", 65))})

			report := runOnce(doctor.Input{FS: tree, Limits: doctor.Limits{MaxFileBytes: 64}})

			Expect(report.Findings).To(HaveLen(1))
			Expect([]any{report.Findings[0].RuleID, report.Findings[0].Confidence}).To(Equal([]any{unreadImport, doctor.ConfidenceMedium}))
		})

		It("records one import once, though both the text and the code around it hold it", func() {
			report := runOnce(doctor.Input{FS: docsTree("- **Rules:** @docs/a.md#setup<br>\n")})

			Expect(edgeStatuses(report)).To(Equal([][2]string{{"docs/a.md", "ok"}}))
		})

		It("reports the same missing file once when it is written as text", func() {
			Expect(onlyFinding("- see **the @docs/gone.md** file\n", nil).Evidence.Text).To(Equal("@docs/gone.md"))
		})

		It("gives no finding for one past the fourth level", func() {
			tree := importChain("- `cat @5.md now`\n")
			tree["5.md"] = file("")

			expectNoFindings(runOnce(doctor.Input{FS: tree}))
		})
	})

	Describe("a file that is there and that Claude Code does not load", func() {
		It("reports a file with no text extension, which does not block", func() {
			report := runOnce(doctor.Input{FS: claudeTree("The logo is @docs/logo.png here\n", fstest.MapFS{"docs/logo.png": file("@gone.md\n")})})

			Expect(report.Findings).To(HaveLen(1))
			finding := report.Findings[0]
			Expect([]any{finding.RuleID, finding.Blocking, finding.Confidence}).To(Equal([]any{unreadImport, false, doctor.ConfidenceMedium}))
			Expect(finding.Problem).To(ContainSubstring("extension"))
			Expect(report.Facts.Edges[0].Status).To(Equal(doctor.EdgeStatus(statusNotText)))
			Expect(report.Facts.Edges[0].To).To(Equal("docs/logo.png"))
			Expect(report.Complete).To(BeTrue())
		})

		It("never opens such a file", func() {
			fsys := newImportRecordingFS(claudeTree("@docs/logo.png\n", fstest.MapFS{"docs/logo.png": file("")}))

			runOnce(doctor.Input{FS: fsys})

			Expect(fsys.calls("open:docs/logo.png")).To(BeZero())
		})

		DescribeTable("a folder", func(content string, findings int) {
			report := runOnce(doctor.Input{FS: docsTree(content)})

			Expect(findingsOf(report, unreadImport)).To(HaveLen(findings))
			Expect(report.Findings).To(HaveLen(findings))
		},
			Entry("is reported when the path is clearly one", "See @./docs for more\n", 1),
			Entry("is prose otherwise, in a sentence", "See @docs for more\n", 0),
			Entry("is prose otherwise, at the start of a line too", "@docs\n", 0),
		)
	})

	Describe("an import past the fourth level, which Claude Code never loads", func() {
		It("blocks, as a missing file does", func() {
			tree := importChain("See @5.md here\n")
			tree["5.md"] = file("")

			report := runOnce(doctor.Input{FS: tree})

			Expect(report.Findings).To(HaveLen(1))
			finding := report.Findings[0]
			Expect([]any{finding.RuleID, finding.RuleVersion, finding.Blocking, finding.Severity, finding.Path}).To(Equal(
				[]any{tooDeepImport, 8, true, doctor.SeverityHigh, "4.md"}))
		})

		It("counts a file whose name is no clear path, since it is an import", func() {
			tree := importChain("See @rules here\n")
			tree["rules"] = file("")

			Expect(subjectsOf(runOnce(doctor.Input{FS: tree}), tooDeepImport)).To(Equal([]string{"rules"}))
		})

		DescribeTable("never blocks for what no level would load", func(content, rule string) {
			tree := importChain(content)
			tree["docs/logo.png"] = file("")

			report := runOnce(doctor.Input{FS: tree})

			Expect(report.Findings).To(HaveLen(1))
			Expect([]any{report.Findings[0].RuleID, report.Findings[0].Blocking}).To(Equal([]any{rule, false}))
		},
			Entry("a home path", "@~/x.md\n", externalImport),
			Entry("an absolute path", "@/etc/x.md\n", externalImport),
			Entry("a path that rises above the root", "@../x.md\n", externalImport),
			Entry("a folder", "@./docs\n", unreadImport),
			Entry("a file that is not text", "@docs/logo.png\n", unreadImport),
		)
	})

	It("reads frontmatter for no import, as Claude Code cuts it off before it looks", func() {
		report := runOnce(doctor.Input{FS: fstest.MapFS{
			".claude/rules/a.md": file("---\ndescription: The team @docs/gone.md owns this\nsee: @./gone.md\n---\nSee @docs/also-gone.md\n"),
		}})

		Expect(subjectsOf(report, malformedImport)).To(Equal([]string{"docs/also-gone.md"}))
		Expect(findingsOf(report, malformedImport)[0].Range.StartLine).To(Equal(5))
	})
})

// importChain is a tree whose CLAUDE.md imports 1.md, and so on to 4.md, at the fourth level, which holds last.
func importChain(last string) fstest.MapFS {
	return fstest.MapFS{"CLAUDE.md": file("@1.md"), "1.md": file("@2.md"), "2.md": file("@3.md"), "3.md": file("@4.md"), "4.md": file(last)}
}
