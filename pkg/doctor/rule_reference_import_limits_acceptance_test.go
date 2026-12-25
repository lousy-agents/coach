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

// These rows are what the import rules' reference entries tell a reader today. #1422 and #1460 will change some of
// them; a row that fails then says which page to correct with it.
var _ = Describe("what the import rules' reference entries say about how an import is written", func() {
	DescribeTable("a missing file is reported", func(line string, reported bool) {
		found := subjectsOf(runOnce(doctor.Input{FS: docsTree(line + "\n")}), malformedImport)

		Expect(found).To(HaveLen(map[bool]int{true: 1, false: 0}[reported]))
	},
		Entry("at the start of a line, with an extension", "@docs/gone.md", true),
		Entry("after three spaces", "   @docs/gone.md", true),
		Entry("at the start of a line, with ./ and no extension", "@./Makefile", true),
		Entry("not at the start of a line with no extension", "@Makefile", false),
		Entry("not in a list item", "- git workflow @docs/gone.md", false),
		Entry("not right after a list marker", "- @docs/gone.md", false),
		Entry("in a list item with ./", "- git workflow @./docs/gone.md", true),
		Entry("not in a sentence", "See @docs/gone.md for more", false),
		Entry("not with a comma after it", "@docs/gone.md,", false),
		Entry("with ./ and a comma after it", "@./docs/a.md,", true),
		Entry("not with a space in it that has no backslash", "@Design Docs/gone.md", false),
		Entry("with ./ and such a space", "@./Design Docs/gone.md", true),
		Entry("not after four spaces", "    @docs/gone.md", false),
		Entry("with ./ after four spaces", "    @./docs/gone.md", true),
		Entry("not in a comment on one line", "<!-- @docs/gone.md -->", false),
		Entry("in an HTML block", "<details>\n@docs/gone.md\n</details>", true),
		Entry("in a <pre> block", "<pre>\n@docs/gone.md\n</pre>", true),
		Entry("not with a #section and no ./", "@docs/a.md#setup", false),
		Entry("with ./ and a #section, although the file without it is there", "@./docs/a.md#setup", true),
		Entry("in a comment where it starts its line", "<!--\n@docs/gone.md\n-->", true),
	)

	It("too-deep and external imports are missed in a list item the same way", func() {
		deep := fstest.MapFS{"CLAUDE.md": file("@1.md"), "1.md": file("@2.md"), "2.md": file("@3.md"), "3.md": file("@4.md"),
			"4.md": file("- @5.md\n- @./6.md\n")}

		Expect(subjectsOf(runOnce(doctor.Input{FS: deep}), tooDeepImport)).To(ConsistOf("./6.md"))
		Expect(subjectsOf(runOnce(doctor.Input{FS: docsTree("- @C:/team/rules.md\n- @~/x.md\n")}), externalImport)).To(ConsistOf("~/x.md"))
	})

	It("an import through a link out of the repository is missed in a list item without ./", func() {
		tree := docsTree("- @docs/shared.md\n- @./docs/shared.md\n")
		tree["docs/shared.md"] = &fstest.MapFile{Mode: fs.ModeSymlink, Data: []byte("../../shared.md")}

		Expect(subjectsOf(runOnce(doctor.Input{FS: tree}), externalImport)).To(ConsistOf("./docs/shared.md"))
	})

	It("an import of a file outside the repository leaves the report complete", func() {
		Expect(runOnce(doctor.Input{FS: docsTree("@~/x.md\n")}).Complete).To(BeTrue())
	})

	It("a CLAUDE.md that is a link out of the repository counts as missing", func() {
		tree := fstest.MapFS{".claude/settings.json": file("{}"),
			"CLAUDE.md": &fstest.MapFile{Mode: fs.ModeSymlink, Data: []byte("../CLAUDE.md")}}

		Expect(subjectsOf(runOnce(doctor.Input{FS: tree}), "doctor/missing-claude-md")).To(HaveLen(1))
	})

	It("in the middle of a line a folder reads as prose and a file that is too large does not", func() {
		tree := docsTree("see @docs and @LICENSE\n")
		tree["LICENSE"] = file(strings.Repeat("x", 2<<20))

		Expect(subjectsOf(runOnce(doctor.Input{FS: tree}), unreadImport)).To(ConsistOf("LICENSE"))
	})

	It("a CLAUDE.local.md stops the import checks from reading AGENTS.md, as it stops Claude Code", func() {
		tree := fstest.MapFS{"AGENTS.md": file("@docs/gone.md\n"), ".claude/settings.json": file("{}")}
		Expect(subjectsOf(runOnce(doctor.Input{FS: tree}), malformedImport)).To(HaveLen(1))

		tree["CLAUDE.local.md"] = file("@~/x.md\n")
		tree[".gitignore"] = file("CLAUDE.local.md\n")
		Expect(runOnce(doctor.Input{FS: tree}).Findings).To(BeEmpty())
	})
})
