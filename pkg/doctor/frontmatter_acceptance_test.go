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

// aliasFix is the fix a frontmatter-unparsed notice with reason alias gives.
const aliasFix = `quote the value, as in "**/*.ts"`

func unparsedAt(path string, line, column int, why doctor.NoticeReason) doctor.Notice {
	detail := doctor.NoticeDetail{Reason: why, Line: line, Column: column}
	if why == doctor.ReasonAlias {
		detail.Fix = aliasFix
	}
	return notice(doctor.NoticeFrontmatterUnparsed, path, true, detail)
}

func texts(values ...string) []doctor.RepositoryText {
	out := []doctor.RepositoryText{}
	for _, value := range values {
		out = append(out, doctor.RepositoryText{Text: value})
	}
	return out
}

func applyTo(path string, values ...string) []doctor.ApplyToFact {
	return []doctor.ApplyToFact{{Path: path, Values: texts(values...)}}
}

var _ = Describe("Frontmatter under the library's dialect (AC-6.4, AC-6.6, AC-6.7)", func() {
	DescribeTable("records applyTo as the raw strings it gives, and reports nothing about the frontmatter",
		func(content string, want []doctor.ApplyToFact) {
			report := runListing(doctor.Input{FS: instructionTree(content)})

			Expect(report.Facts.ApplyTo).To(Equal(want))
			expectNotices(report, checkFailed(instructionPath))
		},
		Entry("a double-quoted string", "---\napplyTo: \"**/*.ts\"\n---\n# TS\n", applyTo(instructionPath, "**/*.ts")),
		Entry("a single-quoted string with a doubled quote", "---\napplyTo: 'it''s/**'\n---\n", applyTo(instructionPath, "it's/**")),
		Entry("a plain string", "---\napplyTo: src/**\n---\n", applyTo(instructionPath, "src/**")),
		Entry("a plain string with a comment after it", "---\napplyTo: src/** # TypeScript\n---\n", applyTo(instructionPath, "src/**")),
		Entry("a plain string holding # with no space before it", "---\napplyTo: a#b\n---\n", applyTo(instructionPath, "a#b")),
		Entry("one string holding commas, as Copilot reads a list of globs", "---\napplyTo: '**/*.ts, **/*.tsx'\n---\n", applyTo(instructionPath, "**/*.ts, **/*.tsx")),
		Entry("an empty quoted string", "---\napplyTo: ''\n---\n", applyTo(instructionPath, "")),
		Entry("a flow list of plain and quoted strings", "---\napplyTo: [a, \"b, c\", 'd']\n---\n", applyTo(instructionPath, "a", "b, c", "d")),
		Entry("a flow list with a trailing comma", "---\napplyTo: [a, ]\n---\n", applyTo(instructionPath, "a")),
		Entry("an empty flow list", "---\napplyTo: []\n---\n", applyTo(instructionPath)),
		Entry("a block list at the left margin", "---\napplyTo:\n- a\n- \"b\"\n---\n", applyTo(instructionPath, "a", "b")),
		Entry("an indented block list with comments", "---\napplyTo: # globs\n  - a # first\n  # between\n  - 'b'\n---\n", applyTo(instructionPath, "a", "b")),
		Entry("YAML 1.1 booleans, which YAML 1.2 reads as strings", "---\napplyTo: [yes, no, on, off, y, n]\n---\n", applyTo(instructionPath, "yes", "no", "on", "off", "y", "n")),
		Entry("double-quoted escapes", "---\napplyTo: \"a\\tb\\u00e9\\x41\\\\\\\"\"\n---\n", applyTo(instructionPath, "a\tbéA\\\"")),
		Entry("a space before the colon and a tab after it", "---\napplyTo :\tsrc\n---\n", applyTo(instructionPath, "src")),
		Entry("CRLF line endings", "---\r\napplyTo: src\r\n---\r\nbody\r\n", applyTo(instructionPath, "src")),
		Entry("delimiters with trailing spaces", "--- \napplyTo: src\n---\t\n", applyTo(instructionPath, "src")),
		Entry("a leading UTF-8 BOM, which is stripped first (AC-6.1)", "\uFEFF---\napplyTo: src\n---\n", applyTo(instructionPath, "src")),
		Entry("keys the library does not read, whatever their values", "---\nname: ts\ndescription: |\n  applyTo: not-this\n  more: text\ntools:\n  read: true\npaths:\n- x\ndescription2: Use when: always\napplyTo: src\n---\n",
			applyTo(instructionPath, "src")),
		Entry("applyTo with no value", "---\napplyTo:\n---\n", []doctor.ApplyToFact{}),
		Entry("applyTo null", "---\napplyTo: ~\nsee: null\n---\n", []doctor.ApplyToFact{}),
		Entry("an empty frontmatter", "---\n---\n# Body\n", []doctor.ApplyToFact{}),
		Entry("a frontmatter with no closing line, which is no frontmatter", "---\napplyTo: \"**\"\n# Body\n", []doctor.ApplyToFact{}),
		Entry("an opening line with text after ---, which is no frontmatter", "---x\napplyTo: \"**\"\n---\n", []doctor.ApplyToFact{}),
		Entry("a lone CR after the opening ---, which does not end a line (OQ-15)", "---\rapplyTo: src\r---\r", []doctor.ApplyToFact{}),
		Entry("a second BOM, which is text, before the opening line", "\uFEFF\uFEFF---\napplyTo: src\n---\n", []doctor.ApplyToFact{}),
		Entry("no frontmatter", "# Body\n\napplyTo: src\n", []doctor.ApplyToFact{}),
		Entry("a lone CR in the value of a key the library does not read (review round 1, M1)", "---\ndescription: one\rtwo\napplyTo: src\n---\n", applyTo(instructionPath, "src")),
		Entry("a control character in a list item below a key the library does not read (M1)", "---\ntags:\n- a\x01b\napplyTo: src\n---\n", applyTo(instructionPath, "src")),
		Entry("a plain value starting with a dash that a space does not follow (M6)", "---\napplyTo: -foo\n---\n", applyTo(instructionPath, "-foo")),
		Entry("a key holding # with no space before it (M6)", "---\nc#lang: x\napplyTo: src\n---\n", applyTo(instructionPath, "src")),
		Entry("a lone dot, which no core-schema form reads as a number (M6)", "---\napplyTo: .\n---\n", applyTo(instructionPath, ".")),
		Entry("an upper-case hex escape (M6)", "---\napplyTo: \"\\u00E9\\x4A\"\n---\n", applyTo(instructionPath, "éJ")),
		Entry("NULL, the core schema's upper-case null (M6)", "---\napplyTo: NULL\n---\n", []doctor.ApplyToFact{}),
		Entry("a quoted value of escapes longer than 1,024 bytes once decoded, cut on copy (H1)", "---\napplyTo: \""+strings.Repeat("\\t", 2000)+"\"\n---\n",
			[]doctor.ApplyToFact{{Path: instructionPath, Values: []doctor.RepositoryText{{Text: strings.Repeat("\t", 1024), Truncated: true}}}}),
	)

	DescribeTable("emits a frontmatter-unparsed notice at the first point that does not parse, and records nothing from the frontmatter",
		func(content string, line, column int, why doctor.NoticeReason) {
			report := runListing(doctor.Input{FS: instructionTree(content)})

			Expect(report.Facts.ApplyTo).To(BeEmpty())
			expectNotices(report, unparsedAt(instructionPath, line, column, why), checkFailed(instructionPath))
			Expect(report.Complete).To(BeFalse())
		},
		Entry("an unquoted glob that starts with *, which is an alias", "---\napplyTo: **/*.ts\n---\n", 2, 10, doctor.ReasonAlias),
		Entry("an alias in a key the library reads", "---\nsee: *docs\n---\n", 2, 6, doctor.ReasonAlias),
		Entry("an anchor", "---\napplyTo: &globs src\n---\n", 2, 10, doctor.ReasonAnchor),
		Entry("an anchor on a list item", "---\napplyTo:\n- &g src\n---\n", 3, 3, doctor.ReasonAnchor),
		Entry("a tag, even !!str", "---\napplyTo: !!str 1\n---\n", 2, 10, doctor.ReasonTag),
		Entry("a key given twice", "---\napplyTo: a\napplyTo: b\n---\n", 3, 1, doctor.ReasonDuplicateKey),
		Entry("a key the library does not read given twice", "---\nname: a\napplyTo: b\nname: c\n---\n", 4, 1, doctor.ReasonDuplicateKey),
		Entry("the merge key", "---\n<<: {applyTo: x}\n---\n", 2, 1, doctor.ReasonUnsupportedKey),
		Entry("a quoted key", "---\n\"applyTo\": a\n---\n", 2, 1, doctor.ReasonUnsupportedKey),
		Entry("a complex key", "---\n? applyTo\n: a\n---\n", 2, 1, doctor.ReasonUnsupportedKey),
		Entry("a key that starts with a character YAML reserves (review round 1, M2)", "---\n@foo: x\napplyTo: src\n---\n", 2, 1, doctor.ReasonUnsupportedKey),
		Entry("a key that starts with a block scalar indicator (M2)", "---\n|foo: x\napplyTo: src\n---\n", 2, 1, doctor.ReasonUnsupportedKey),
		Entry("a boolean", "---\napplyTo: true\n---\n", 2, 10, doctor.ReasonNotAString),
		Entry("a number", "---\nrequires: 1.5\n---\n", 2, 11, doctor.ReasonNotAString),
		Entry("a hexadecimal number", "---\napplyTo: 0x1F\n---\n", 2, 10, doctor.ReasonNotAString),
		Entry("a flow mapping", "---\napplyTo: {x: 1}\n---\n", 2, 10, doctor.ReasonNotAString),
		Entry("a plain value holding a colon and a space, which is a mapping", "---\napplyTo: a: b\n---\n", 2, 10, doctor.ReasonNotAString),
		Entry("a nested list on the key's line", "---\napplyTo: - a\n---\n", 2, 10, doctor.ReasonNotAString),
		Entry("an indented mapping", "---\napplyTo:\n  x: 1\n---\n", 3, 3, doctor.ReasonNotAString),
		Entry("an empty list item", "---\napplyTo:\n- a\n-\n---\n", 4, 1, doctor.ReasonNotAString),
		Entry("a null list item", "---\napplyTo:\n- ~\n---\n", 3, 3, doctor.ReasonNotAString),
		Entry("a number in a flow list", "---\napplyTo: [a, 1]\n---\n", 2, 14, doctor.ReasonNotAString),
		Entry("a nested flow list", "---\nreferences: [a, [b]]\n---\n", 2, 17, doctor.ReasonNotAString),
		Entry("a block scalar", "---\napplyTo: |\n  src\n---\n", 2, 10, doctor.ReasonMultilineValue),
		Entry("a plain value folded over two lines", "---\napplyTo: src\n  lib\n---\n", 3, 3, doctor.ReasonMultilineValue),
		Entry("a quoted value left open at the end of its line", "---\napplyTo: \"src\n  lib\"\n---\n", 2, 10, doctor.ReasonMultilineValue),
		Entry("a flow list left open at the end of its line", "---\napplyTo: [a,\n  b]\n---\n", 2, 10, doctor.ReasonMultilineValue),
		Entry("a list item continued on a deeper line", "---\napplyTo:\n- a\n  b\n---\n", 4, 3, doctor.ReasonMultilineValue),
		Entry("an unknown escape", "---\napplyTo: \"a\\qb\"\n---\n", 2, 12, doctor.ReasonInvalidScalar),
		Entry("an escape for half of a surrogate pair", "---\napplyTo: \"\\ud800\"\n---\n", 2, 11, doctor.ReasonInvalidScalar),
		Entry("text after a closing quote", "---\napplyTo: \"a\" b\n---\n", 2, 14, doctor.ReasonInvalidScalar),
		Entry("a comment right after a closing quote", "---\napplyTo: \"a\"#b\n---\n", 2, 13, doctor.ReasonInvalidScalar),
		Entry("a reserved first character", "---\napplyTo: @src\n---\n", 2, 10, doctor.ReasonInvalidScalar),
		Entry("an empty item in a flow list", "---\napplyTo: [a,,b]\n---\n", 2, 13, doctor.ReasonInvalidScalar),
		Entry("a scalar instead of a mapping", "---\nhello\n---\n", 2, 1, doctor.ReasonNotAMapping),
		Entry("a list instead of a mapping", "---\n- a\n---\n", 2, 1, doctor.ReasonNotAMapping),
		Entry("a line at the margin that is not a key", "---\napplyTo: a\nfoo\n---\n", 3, 1, doctor.ReasonNotAMapping),
		Entry("a key with no space after its colon, which is a plain scalar", "---\napplyTo:a\n---\n", 2, 1, doctor.ReasonNotAMapping),
		Entry("indented keys", "---\n  applyTo: a\n---\n", 2, 1, doctor.ReasonIndentation),
		Entry("a tab indenting a list the library reads", "---\napplyTo:\n\t- a\n---\n", 3, 1, doctor.ReasonIndentation),
		Entry("list items at two indents", "---\napplyTo:\n  - a\n    - b\n---\n", 4, 5, doctor.ReasonIndentation),
		Entry("a document end line", "---\napplyTo: a\n...\n---\n", 3, 1, doctor.ReasonDocumentMarker),
		Entry("a directive", "---\n%YAML 1.2\napplyTo: a\n---\n", 2, 1, doctor.ReasonDocumentMarker),
		Entry("a closing line with text after ---", "---\napplyTo: a\n---x\n", 3, 4, doctor.ReasonDocumentMarker),
		Entry("a lone CR inside a value, which is a control character (OQ-15)", "---\napplyTo: a\rb\n---\n", 2, 11, doctor.ReasonControlCharacter),
		Entry("a control character in a key line", "---\nname\x01: a\n---\n", 2, 5, doctor.ReasonControlCharacter),
		Entry("a line and column counted after the BOM, so it does not shift them (AC-6.1)", "\uFEFF---\napplyTo: **\n---\n", 2, 10, doctor.ReasonAlias),
		Entry("a line counted with CRLF endings (AC-6.2)", "---\r\nname: a\r\napplyTo: *x\r\n---\r\n", 3, 10, doctor.ReasonAlias),
		Entry("a brace glob in a flow list, whose braces YAML reads as a flow mapping (M6)", "---\napplyTo: [src/*.{ts}]\n---\n", 2, 11, doctor.ReasonInvalidScalar),
		Entry("an item at the margin below items that are indented (M6)", "---\napplyTo:\n  - a\n- b\n---\n", 4, 1, doctor.ReasonIndentation),
		Entry("a mapping line below a list item, which continues the item (M6)", "---\napplyTo:\n- a\n  x: 1\n---\n", 4, 3, doctor.ReasonMultilineValue),
		Entry("a comment where a flow list's next item should be (review round 2, R2-L4)", "---\napplyTo: [a, # x]\n---\n", 2, 10, doctor.ReasonMultilineValue),
		Entry("a control character in an item at the margin (R2-L3)", "---\napplyTo:\n- a\x01b\n---\n", 3, 4, doctor.ReasonControlCharacter),
		Entry("a control character in an indented item (R2-L3)", "---\napplyTo:\n  - a\x01b\n---\n", 3, 6, doctor.ReasonControlCharacter),
		Entry("a control character in a margin line that is not a key (R2-L3)", "---\nhel\x01lo\n---\n", 2, 4, doctor.ReasonControlCharacter),
		Entry("a key that starts with a backtick (R2-L6)", "---\n`foo: x\napplyTo: src\n---\n", 2, 1, doctor.ReasonUnsupportedKey),
		Entry("a key that starts with > (R2-L6)", "---\n>foo: x\napplyTo: src\n---\n", 2, 1, doctor.ReasonUnsupportedKey),
		Entry("a key that starts with a comma (R2-L6)", "---\n,foo: x\napplyTo: src\n---\n", 2, 1, doctor.ReasonUnsupportedKey),
		Entry("a DEL character in a value (M6)", "---\napplyTo: a\x7fb\n---\n", 2, 11, doctor.ReasonControlCharacter),
		Entry("an octal number (M6)", "---\napplyTo: 0o17\n---\n", 2, 10, doctor.ReasonNotAString),
		Entry("a signed integer (M6)", "---\napplyTo: -1\n---\n", 2, 10, doctor.ReasonNotAString),
		Entry("an upper-case infinity (M6)", "---\napplyTo: .INF\n---\n", 2, 10, doctor.ReasonNotAString),
		Entry("a float with a signed exponent (M6)", "---\napplyTo: 1e+5\n---\n", 2, 10, doctor.ReasonNotAString),
	)

	When("the frontmatter gives an alias", func() {
		It("says in the notice how to fix it: quote the value (review round 1, L7)", func() {
			report := runListing(doctor.Input{FS: instructionTree("---\napplyTo: **/*.ts\n---\n")})

			Expect(report.Notices[0].Detail).To(Equal(doctor.NoticeDetail{
				Reason: doctor.ReasonAlias, Line: 2, Column: 10, Fix: aliasFix,
			}))
		})
	})

	When("the agent file is not a markdown file", func() {
		It("reads no frontmatter from it", func() {
			tree := fstest.MapFS{".claude/settings.json": {Data: []byte("---\napplyTo: **\n---\n")}}

			report := runListing(doctor.Input{FS: tree})

			Expect(report.Facts.ApplyTo).To(BeEmpty())
			expectNotices(report, checkFailed(".claude/settings.json"))
		})
	})

	DescribeTable("reads the frontmatter of an agent file whose name ends in .MD, in upper case (review round 2, R2-L6)",
		func(path string) {
			report := runListing(doctor.Input{FS: fstest.MapFS{path: {Data: []byte("---\napplyTo: src\n---\n")}}})

			Expect(report.Facts.ApplyTo).To(Equal(applyTo(path, "src")))
		},
		Entry("AGENTS.MD", "AGENTS.MD"),
		Entry("a Claude agent", ".claude/agents/x.MD"),
	)

	When("a file is not an agent file", func() {
		It("reads nothing from it", func() {
			recorded := &recordingFS{tree: fstest.MapFS{"docs/guide.md": {Data: []byte("---\napplyTo: src\n---\n")}}}

			report := runListing(doctor.Input{FS: recorded})

			Expect(report.Facts.ApplyTo).To(BeEmpty())
			Expect(recorded.opened()).To(BeEmpty())
		})
	})

	When("applyTo values are long or many (DR-15, AC-2.7)", func() {
		It("cuts a value to 1,024 bytes on a character boundary, marks that value truncated, and counts the values after the 100th (M4)", func() {
			long := strings.Repeat("a", 1023) + "é"
			items := make([]string, 101)
			for i := range items {
				items[i] = "x"
			}
			content := "---\napplyTo: [" + long + ", " + strings.Join(items, ", ") + "]\n---\n"

			report := runListing(doctor.Input{FS: instructionTree(content)})

			Expect(report.Facts.ApplyTo).To(HaveLen(1))
			fact := report.Facts.ApplyTo[0]
			Expect(fact.Values).To(HaveLen(100))
			Expect(fact.Values[0]).To(Equal(doctor.RepositoryText{Text: strings.Repeat("a", 1023), Truncated: true}))
			Expect(fact.Values[1]).To(Equal(doctor.RepositoryText{Text: "x"}))
			Expect(fact.ValuesLeftOut).To(Equal(2))
			Expect(fact.LeftOut).To(BeFalse())
		})

		It("keeps a value of exactly 1,024 bytes and a list of exactly 100 whole", func() {
			exact := strings.Repeat("b", 1024)
			items := make([]string, 99)
			for i := range items {
				items[i] = "x"
			}
			content := "---\napplyTo: [" + exact + ", " + strings.Join(items, ", ") + "]\n---\n"

			report := runListing(doctor.Input{FS: instructionTree(content)})

			Expect(report.Facts.ApplyTo).To(HaveLen(1))
			Expect(report.Facts.ApplyTo[0].Values).To(HaveLen(100))
			Expect(report.Facts.ApplyTo[0].Values[0]).To(Equal(doctor.RepositoryText{Text: exact}))
			Expect(report.Facts.ApplyTo[0].ValuesLeftOut).To(BeZero())
		})
	})

	When("several agent paths lead to one file through links", func() {
		It("opens and parses it once, and records applyTo at each path in path order (consensus panel Q16)", func() {
			recorded := &recordingFS{tree: fstest.MapFS{
				"shared/ts.instructions.md":              {Data: []byte("---\napplyTo: src\n---\n")},
				".github/instructions/a.instructions.md": link("../../shared/ts.instructions.md"),
				".github/instructions/b.instructions.md": link("../../shared/ts.instructions.md"),
			}}

			report := runListing(doctor.Input{FS: recorded})

			Expect(report.Facts.ApplyTo).To(Equal([]doctor.ApplyToFact{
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
