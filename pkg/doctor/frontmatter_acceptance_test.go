package doctor_test

import (
	"strings"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const instructionPath = ".github/instructions/ts.instructions.md"

// instructionTree holds one Copilot instruction file with content, which a built-in check applies to.
func instructionTree(content string) fstest.MapFS {
	return fstest.MapFS{instructionPath: {Data: []byte(content)}}
}

func checkFailed(path string) doctor.Notice {
	return notice(doctor.NoticeCheckFailed, path, true, reason(doctor.ReasonChecksNotImplemented))
}

func unparsedAt(path string, line, column int, why doctor.NoticeReason) doctor.Notice {
	return notice(doctor.NoticeFrontmatterUnparsed, path, true, doctor.NoticeDetail{Reason: why, Line: line, Column: column, Fix: fixes[why]})
}

// fixes are what each frontmatter-unparsed notice says to do.
var fixes = map[doctor.NoticeReason]string{
	doctor.ReasonInvalidYAML:     `write each value so that it is valid YAML, in quotes where it holds a special character, as in "**/*.ts"`,
	doctor.ReasonNotAMapping:     "write the frontmatter as key: value lines, or start the file with something other than ---",
	doctor.ReasonTooLong:         "keep the frontmatter under 65,536 characters",
	doctor.ReasonTooManyAliases:  "write each value out where it is used, with no YAML alias",
	doctor.ReasonTooDeep:         "write the values with less nesting",
	doctor.ReasonLeadingComma:    "put quotes around the value that starts with a comma, or remove the comma",
	doctor.ReasonUnsupportedYAML: "write the frontmatter as plain key: value lines, with no character from U+10F700 to U+10F804 in it",
}

func texts(values ...string) []doctor.RepositoryText {
	out := []doctor.RepositoryText{}
	for _, value := range values {
		out = append(out, doctor.RepositoryText{Text: value})
	}
	return out
}

// missingReferences returns the frontmatter values of AGENTS.md, holding content, that name files that are not there.
func missingReferences(content string) []string { return brokenIn(agentsTree(content, nil)) }

var _ = Describe("The frontmatter of a file that is no rule and no Copilot instruction file (AC-6.4, AC-6.6; issue #1463)", func() {
	DescribeTable("gives the files that see, references and requires name, as Claude Code reads YAML",
		func(content string, want ...string) {
			Expect(missingReferences(content)).To(Equal(want))
		},
		Entry("text", "---\nsee: docs/a.md\n---\n", "docs/a.md"),
		Entry("quotes", "---\nsee: \"docs/a.md\"\nrequires: 'docs/b.md'\n---\n", "docs/a.md", "docs/b.md"),
		Entry("a list", "---\nreferences:\n  - docs/a.md\n  - \"docs/b.md\"\n---\n", "docs/a.md", "docs/b.md"),
		Entry("a flow list over lines", "---\nreferences: [\n  docs/a.md,\n  docs/b.md\n]\n---\n", "docs/a.md", "docs/b.md"),
		Entry("a list in a list", "---\nreferences: [docs/a.md, [docs/b.md]]\n---\n", "docs/a.md", "docs/b.md"),
		Entry("a value on the next line", "---\nsee:\n  docs/a.md\n---\n", "docs/a.md"),
		Entry("a folded block", "---\nsee: >-\n  docs/a.md\n---\n", "docs/a.md"),
		Entry("an anchor and its alias", "---\nsee: &a docs/a.md\nrequires: *a\n---\n", "docs/a.md", "docs/a.md"),
		Entry("a key in quotes, one with an escape", "---\n\"see\": docs/a.md\n\"re\\x71uires\": docs/b.md\n---\n", "docs/a.md", "docs/b.md"),
		Entry("a merge key", "---\n<<: {see: docs/a.md}\n---\n", "docs/a.md"),
		Entry("a key given twice, whose last value counts", "---\nsee: docs/a.md\nsee: docs/b.md\n---\n", "docs/b.md"),
		Entry("another value that needs quotes", "---\ndescription: Use when: x\nsee: docs/a.md\n---\n", "docs/a.md"),
		Entry("a value that needs quotes itself", "---\nsee: docs/a[1].md: x\nrequires: docs/@b.md\n---\n", "docs/@b.md"),
		Entry("numbers and keys beside text", "---\nreferences: [1, docs/a.md, {x: docs/b.md}]\n---\n", "docs/a.md"),
		Entry("a closing line with text after its dashes", "---\nsee: docs/a.md\n---x\n", "docs/a.md"),
		Entry("CRLF line ends after a BOM", "\uFEFF---\r\nsee: docs/a.md\r\n---\r\n", "docs/a.md"),
	)

	DescribeTable("places each where it is written, quotes included",
		func(content string, at doctor.Range) {
			found := findingsOf(runOnce(doctor.Input{FS: agentsTree(content, nil)}), "doctor/broken-reference")

			Expect(found).To(HaveLen(1))
			Expect(found[0].Range).To(HaveValue(Equal(at)))
		},
		Entry("text, a comment after it", "---\nsee: docs/a.md # c\n---\n", onLine(2, 6, 15)),
		Entry("quotes", "---\nsee: \"docs/a.md\"\n---\n", onLine(2, 6, 17)),
		Entry("a list item after text that is not ASCII", "---\n\"é\": \"é\"\nsee: [\"é\", docs/a.md]\n---\n", onLine(3, 13, 22)),
		Entry("a tag before it", "---\nsee: !!str docs/a.md\n---\n", onLine(2, 12, 21)),
		Entry("an alias", "---\nx: &a docs/a.md\nsee: *a\n---\n", onLine(3, 6, 8)),
		Entry("a folded block", "---\nsee: >-\n  docs/a.md\n---\n", doctor.Range{StartLine: 2, EndLine: 3, StartColumn: 6, EndColumn: 12}),
		Entry("a value that Claude Code puts quotes around, below another one", "---\nx: a: \"b\"\nsee: docs/@b.md\n---\n", onLine(3, 6, 16)),
		Entry("a list item below a line indented with a tab, which it takes for two spaces", "---\nx: a: b\nsee:\n\t- docs/a.md\n---\n", onLine(4, 4, 13)),
		Entry("a byte that is not UTF-8 before it", "---\nsee: [\"\xff\", docs/a.md]\n---\n", onLine(2, 12, 21)),
	)

	DescribeTable("gives nothing where a key names no file",
		func(content string) {
			report := runOnce(doctor.Input{FS: agentsTree(content, nil)})

			expectNoFindings(report)
			Expect(report.Notices).To(BeEmpty())
		},
		Entry("no value", "---\nsee:\n---\n"), Entry("null", "---\nsee: ~\n---\n"), Entry("a number", "---\nsee: 5\n---\n"),
		Entry("a mapping", "---\nsee: {a: docs/a.md}\n---\n"), Entry("an empty list", "---\nsee: []\n---\n"),
		Entry("an empty frontmatter", "---\n---\n# Body\n"), Entry("no closing line", "---\nsee: docs/a.md\n# Body\n"),
		Entry("an opening line with text", "---x\nsee: docs/a.md\n---\n"),
		Entry("a rule between two texts, which is no frontmatter anyone writes", "---\nSome text: here\nmore\n---\n"),
		Entry("broken YAML that no key doctor reads is in", "---\ntitle: \"x\n---\n"),
		Entry("broken YAML that has the word see in it", "---\ntitle: \"see: x\n---\n"),
		Entry("paths, which only a rule has, in a list of keys", "---\n- paths: docs/a.md\n---\n"),
		Entry("applyTo and paths, which no agent reads there", "---\napplyTo: [a\npaths: {b\n---\n"),
	)

	DescribeTable("gets a notice that makes the run incomplete when doctor could not read a key it looks for, at the first such key",
		func(content string, line, column int, why doctor.NoticeReason) {
			report := runOnce(doctor.Input{FS: agentsTree(content, nil)})

			expectNoFindings(report)
			expectNotices(report, unparsedAt("AGENTS.md", line, column, why))
			Expect(report.Complete).To(BeFalse())
		},
		Entry("broken YAML", "---\nsee: \"docs/a.md\n---\n", 2, 1, doctor.ReasonInvalidYAML),
		Entry("broken YAML, the key in quotes below another", "---\nx: \"a\" b\n  'requires': docs/a.md\n---\n", 3, 3, doctor.ReasonInvalidYAML),
		Entry("the first of two keys", "---\nx: \"a\" b\nrequires: a.md\nsee: b.md\n---\n", 3, 1, doctor.ReasonInvalidYAML),
		Entry("a list of keys", "---\n- see: docs/a.md\n---\n", 2, 3, doctor.ReasonNotAMapping),
		Entry("two documents", "---\na: b\n...\nsee: docs/a.md\n---\n", 4, 1, doctor.ReasonNotAMapping),
		Entry("too much text", "---\nsee: docs/a.md\n# "+strings.Repeat("a", 65536)+"\n---\n", 2, 1, doctor.ReasonTooLong),
		Entry("too many aliases", "---\nx: &a b\ny: ["+strings.Repeat("*a, ", 11)+"]\nsee: docs/a.md\n---\n", 4, 1, doctor.ReasonTooManyAliases),
		Entry("too much nesting", "---\nx: "+strings.Repeat("[", 17)+strings.Repeat("]", 17)+"\nsee: docs/a.md\n---\n", 3, 1, doctor.ReasonTooDeep),
		Entry("a character that the library puts in for others", "---\nx: \U0010f701\nsee: docs/a.md\n---\n", 3, 1, doctor.ReasonUnsupportedYAML),
		Entry("two keys, the one first that doctor looks for first", "---\nx: @\ny:\n  - \"a\" b\nsee: a\nrequires: b\n---\n", 5, 1, doctor.ReasonInvalidYAML),
		Entry("a comma that starts a value", "---\nsee: ,docs/a.md\n---\n", 2, 1, doctor.ReasonLeadingComma),
		Entry("a line and column counted after a BOM (AC-6.1)", "\uFEFF---\nsee: \"x\n---\n", 2, 1, doctor.ReasonInvalidYAML),
	)

	It("reads the references of a Copilot instruction file as VS Code reads the file", func() {
		report := runOnce(doctor.Input{FS: instructionTree("---\nsee: docs/a.md\nreferences: [docs/b.md, \"docs/c.md\"]\nrequires: &a docs/d.md\n---\n[x](docs/e.md)\n")})

		Expect(subjectsOf(report, "doctor/broken-reference")).To(Equal([]string{"docs/a.md", "docs/b.md", "docs/c.md", "docs/e.md"}))
	})

	It("says nothing of a reference key it could not read in a skill, whose references it does not check", func() {
		skill := ".claude/skills/x/SKILL.md"
		report := runOnce(doctor.Input{FS: fstest.MapFS{skill: file("---\nname: \"x\" y\nsee: docs/a.md\n---\n")}})

		expectNotices(report, notCheckedAll(skill)...)
	})

	It("gives a reference of a file that both agents read once, as Claude Code reads it", func() {
		tree := instructionTree("---\nsee: !!str docs/a.md\n---\n")
		tree["AGENTS.md"] = link(instructionPath)

		Expect(subjectsOf(runOnce(doctor.Input{FS: tree}), "doctor/broken-reference")).To(Equal([]string{"docs/a.md"}))
	})

	DescribeTable("says so when a Copilot instruction file nests too deep to read, where a key it looks for is written",
		func(line string, want ...doctor.Notice) {
			report := runOnce(doctor.Input{FS: instructionTree("---\nx: " + strings.Repeat("[", 1001) + "\n" + line)})

			Expect(keyFindings(report)).To(BeEmpty())
			expectNotices(report, append(want, notCheckedAll(instructionPath)...)...)
		},
		Entry("applyTo", "applyTo: \"a\"\n---\n", unparsedAt(instructionPath, 3, 1, doctor.ReasonTooDeep)),
		Entry("a reference key", "requires: a\n---\n", unparsedAt(instructionPath, 3, 1, doctor.ReasonTooDeep)),
		Entry("only the name of one", "# applyTo\n---\n"),
		Entry("only the name of one, at the end of the file", "applyTo"),
	)

	It("looks for the links of a Copilot instruction file below the line that VS Code ends its frontmatter at", func() {
		content := "---\ndescription: a ---\n[across\n---\u00a0\nthe end](docs/b.md)\n"

		Expect(subjectsOf(runOnce(doctor.Input{FS: instructionTree(content)}), "doctor/broken-reference")).To(BeEmpty())
		Expect(missingReferences(content)).To(Equal([]string{"docs/b.md"}))
	})

	It("looks for them where the other agent starts reading when the file is another agent's too", func() {
		tree := instructionTree("---\ndescription: a ---\n[across\n---\u00a0\nthe end](docs/b.md)\n")
		tree["AGENTS.md"] = link(instructionPath)

		Expect(subjectsOf(runOnce(doctor.Input{FS: tree}), "doctor/broken-reference")).To(Equal([]string{"docs/b.md"}))
	})
})

var _ = Describe("What facts.apply_to and facts.rule_paths record", func() {
	When("the agent file is not a markdown file", func() {
		It("reads no frontmatter from it", func() {
			tree := fstest.MapFS{".claude/settings.json": {Data: []byte("---\napplyTo: **\nsee: [x\n---\n")}}

			report := runListing(doctor.Input{FS: tree})

			Expect(report.Facts.ApplyTo).To(BeEmpty())
			expectNotices(report, checkFailed(".claude/settings.json"))
		})
	})

	It("reads the frontmatter of an agent file whose name ends in .MD, in upper case (review round 2, R2-L6)", func() {
		report := runListing(doctor.Input{FS: fstest.MapFS{"docs/AGENTS.md": link("../AGENTS.MD"), "AGENTS.MD": file("---\nsee: \"x\n---\n")}})

		Expect(report.Notices).To(ContainElement(unparsedAt("docs/AGENTS.md", 2, 1, doctor.ReasonInvalidYAML)))
	})

	When("a file is not an agent file", func() {
		It("reads nothing from it", func() {
			recorded := &recordingFS{tree: fstest.MapFS{"docs/guide.md": {Data: []byte("---\napplyTo: src\n---\n")}}}

			report := runListing(doctor.Input{FS: recorded})

			Expect(report.Facts.ApplyTo).To(BeEmpty())
			Expect(recorded.opened()).To(BeEmpty())
		})
	})

	When("patterns are long or many (DR-15, AC-2.7)", func() {
		It("cuts one to 1,024 bytes on a character boundary, marks it truncated, and counts those after the 100th (M4)", func() {
			long := strings.Repeat("a", 1023) + "é"

			report := runListing(doctor.Input{FS: ruleTree("---\npaths: [" + long + strings.Repeat(", x", 101) + "]\n---\n")})

			Expect(report.Facts.RulePaths).To(HaveLen(1))
			fact := report.Facts.RulePaths[0]
			Expect(fact.Values).To(HaveLen(100))
			Expect(fact.Values[0]).To(Equal(doctor.RepositoryText{Text: strings.Repeat("a", 1023), Truncated: true}))
			Expect(fact.Values[1]).To(Equal(doctor.RepositoryText{Text: "x"}))
			Expect(fact.ValuesLeftOut).To(Equal(2))
			Expect(fact.LeftOut).To(BeFalse())
		})

		It("keeps one of exactly 1,024 bytes and a list of exactly 100 whole", func() {
			exact := strings.Repeat("b", 1024)

			report := runListing(doctor.Input{FS: ruleTree("---\npaths: [" + exact + strings.Repeat(", x", 99) + "]\n---\n")})

			Expect(report.Facts.RulePaths).To(HaveLen(1))
			Expect(report.Facts.RulePaths[0].Values).To(HaveLen(100))
			Expect(report.Facts.RulePaths[0].Values[0]).To(Equal(doctor.RepositoryText{Text: exact}))
			Expect(report.Facts.RulePaths[0].ValuesLeftOut).To(BeZero())
		})

		It("cuts a long applyTo the same way", func() {
			report := runListing(doctor.Input{FS: instructionTree("---\napplyTo: \"" + strings.Repeat("\\t", 2000) + "\"\n---\n")})

			Expect(report.Facts.ApplyTo).To(Equal([]doctor.PathPatterns{{Path: instructionPath, Values: []doctor.RepositoryText{{Text: strings.Repeat("\t", 1024), Truncated: true}}}}))
		})
	})

	DescribeTable("gives what a file holds that .gitignore links to, which the run reads before it knows who loads it",
		func(path, content string, rulePaths, applyTo []doctor.PathPatterns) {
			report := runOnce(doctor.Input{FS: fstest.MapFS{path: file(content), ".gitignore": link(path)}})

			Expect(report.Facts.RulePaths).To(Equal(rulePaths))
			Expect(report.Facts.ApplyTo).To(Equal(applyTo))
		},
		Entry("a rule", rulePath, "---\npaths: a.js\n---\n", patterns(rulePath, "a.js"), []doctor.PathPatterns{}),
		Entry("a Copilot instruction file", instructionPath, "---\napplyTo: a.js\n---\n", []doctor.PathPatterns{}, patterns(instructionPath, "a.js")),
	)

	When("several agent paths lead to one file through links", func() {
		It("opens and parses it once, and records applyTo at each path in path order (consensus panel Q16)", func() {
			recorded := &recordingFS{tree: fstest.MapFS{
				"shared/ts.instructions.md":              {Data: []byte("---\napplyTo: src\n---\n")},
				".github/instructions/a.instructions.md": link("../../shared/ts.instructions.md"),
				".github/instructions/b.instructions.md": link("../../shared/ts.instructions.md"),
			}}

			report := runListing(doctor.Input{FS: recorded})

			Expect(report.Facts.ApplyTo).To(Equal([]doctor.PathPatterns{
				{Path: ".github/instructions/a.instructions.md", Values: texts("src")},
				{Path: ".github/instructions/b.instructions.md", Values: texts("src")},
			}))
			Expect(recorded.opened()).To(Equal([]string{"shared/ts.instructions.md"}))
		})

		It("gives each path's entry its own values, so a caller that edits one entry leaves the others as read (review round 3, R3-L1)", func() {
			tree := fstest.MapFS{
				"shared/ts.instructions.md":              {Data: []byte("---\napplyTo: src\n---\n")},
				".github/instructions/a.instructions.md": link("../../shared/ts.instructions.md"),
				".github/instructions/b.instructions.md": link("../../shared/ts.instructions.md"),
			}
			report := runListing(doctor.Input{FS: tree})

			report.Facts.ApplyTo[0].Values[0].Text = "edited"

			Expect(report.Facts.ApplyTo[1].Values).To(Equal(texts("src")))
		})
	})
})
