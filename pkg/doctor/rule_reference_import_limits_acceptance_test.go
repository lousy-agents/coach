package doctor_test

import (
	"io/fs"
	"strings"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const tooDeepImport = "doctor/too-deep-claude-import"

// These rows are what the import rules' reference entries tell a reader. A row that fails says which page to correct with
// it.
var _ = Describe("what the import rules' reference entries say about how an import is written", func() {
	DescribeTable("a path that loads nothing is reported", func(text string, reported bool) {
		found := subjectsOf(runOnce(doctor.Input{FS: docsTree(text + "\n")}), malformedImport)

		Expect(found).To(HaveLen(map[bool]int{true: 1, false: 0}[reported]))
	},
		Entry("at the start of a line", "@docs/gone.md", true),
		Entry("in a list item", "- git workflow @docs/gone.md", true),
		Entry("in a sentence", "See @docs/gone.md for more", true),
		Entry("in a heading", "# Style @docs/gone.md", true),
		Entry("in a quote", "> @docs/gone.md", true),
		Entry("in bold text", "**@docs/gone.md**", true),
		Entry("with ./ and no extension", "@./Makefile", true),
		Entry("not with no extension and no ./", "@Makefile", false),
		Entry("a package that looks like a file", "use @acme/chart.js", true),
		Entry("not in a code span", "use `@acme/chart.js`", false),
		Entry("not a package", "use @types/node", false),
		Entry("a file that is there, with .md and a comma after it, is fine", "See @docs/a.md, then", false),
		Entry("a path with another extension and a comma after it", "See @docs/a.json, then", true),
		Entry("a path with a backslash between folders", `@docs\a.md`, true),
		Entry("a file that is there, with a #section, is fine", "@docs/a.md#setup", false),
		Entry("a path with a space that has no backslash", "@./Design Docs/gone.md", true),
		Entry("not such a path when the part before the space is no path", "@Design Docs/gone.md", false),
		Entry("not in an indented code block", "    @docs/gone.md", false),
		Entry("not in a fenced code block", "```\n@docs/gone.md\n```", false),
		Entry("not in a comment", "<!--\n@docs/gone.md\n-->", false),
		Entry("not in an HTML block", "<details>\n@docs/gone.md\n</details>", false),
		Entry("in an HTML element after a blank line", "<details>\n\n@docs/gone.md\n\n</details>", true),
		Entry("not in a <pre> block after a blank line", "<pre>\n\n@docs/gone.md\n</pre>", false),
		Entry("not in frontmatter", "---\ndescription: see @docs/gone.md\n---", false),
		Entry("not right after a bracket", "(@docs/gone.md)", false),
		Entry("not in a code span in a list item", "- run ` @docs/gone.md `", false),
	)

	It("an existing file named in a code span in a list item is followed", func() {
		tree := docsTree("- run ` @docs/a.md `\n")
		tree["docs/a.md"] = file("@gone.md\n")

		Expect(subjectsOf(runOnce(doctor.Input{FS: tree}), malformedImport)).To(ConsistOf("gone.md"))
	})

	It("too-deep and external imports are reported in a list item too, when they are clearly paths", func() {
		deep := fstest.MapFS{"CLAUDE.md": file("@1.md"), "1.md": file("@2.md"), "2.md": file("@3.md"), "3.md": file("@4.md"),
			"4.md": file("- @5.md\n- @reviewer\n")}

		Expect(subjectsOf(runOnce(doctor.Input{FS: deep}), tooDeepImport)).To(ConsistOf("5.md"))
		Expect(subjectsOf(runOnce(doctor.Input{FS: docsTree("- @C:/team/rules.md\n- @~/x\n- @/components\n- @/etc/hosts\n")}), externalImport)).
			To(ConsistOf("C:/team/rules.md", "~/x"))
	})

	It("an import through a link out of the repository is reported in a list item", func() {
		tree := docsTree("- @docs/shared.md\n")
		tree["docs/shared.md"] = &fstest.MapFile{Mode: fs.ModeSymlink, Data: []byte("../../shared.md")}

		Expect(subjectsOf(runOnce(doctor.Input{FS: tree}), externalImport)).To(ConsistOf("docs/shared.md"))
	})

	It("an import of a file outside the repository leaves the report incomplete", func() {
		Expect(runOnce(doctor.Input{FS: docsTree("@~/x.md\n")}).Complete).To(BeFalse())
	})

	It("a CLAUDE.md that is a link out of the repository leaves it undecided whether one is missing", func() {
		tree := fstest.MapFS{".claude/settings.json": file("{}"), "CLAUDE.md": link("../CLAUDE.md")}

		report := runOnce(doctor.Input{FS: tree})

		Expect(subjectsOf(report, "doctor/missing-claude-md")).To(BeEmpty())
		Expect(report.Complete).To(BeFalse())
	})

	It("a folder reads as prose without ./, and a file that is too large does not", func() {
		tree := docsTree("@docs\nsee @docs and @LICENSE\n")
		tree["LICENSE"] = file(strings.Repeat("x", 2<<20))

		Expect(subjectsOf(runOnce(doctor.Input{FS: tree}), unreadImport)).To(ConsistOf("LICENSE"))
	})

	It("a CLAUDE.local.md stops the import checks from reading AGENTS.md, as it stops Claude Code", func() {
		tree := fstest.MapFS{"AGENTS.md": file("@docs/gone.md\n"), ".claude/settings.json": file("{}")}
		Expect(subjectsOf(runOnce(doctor.Input{FS: tree}), malformedImport)).To(HaveLen(1))

		tree["CLAUDE.local.md"] = file("@~/x.md\n")
		tree[".gitignore"] = file("CLAUDE.local.md\n")
		Expect(subjectsOf(runOnce(doctor.Input{FS: tree}), malformedImport)).To(BeEmpty())
	})
})
