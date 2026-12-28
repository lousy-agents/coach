package noshow_test

import (
	"io/fs"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/noshow"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const (
	ignoredProblem = "This @import names a file that is not there and that git ignores, so Claude Code loads nothing for it here, and no other clone has the file unless someone adds it there."
	ignoredAdvice  = "If everyone needs these instructions, keep them in a file that git tracks, and import that. If each person is meant to supply their own, the import can stay. Do not create a file only to clear this finding."

	submoduleProblem = "This @import names a file in a git submodule that is not checked out: its folder is empty or not there, so Claude Code loads nothing for the import here."
	submoduleAdvice  = "Check out the submodule, with `git submodule update --init --recursive` or with `submodules: recursive` for actions/checkout, or import a file outside it. Do not create a file only to clear this finding."
)

// sharedModule is a .gitmodules that names one submodule.
const sharedModule = "[submodule \"shared\"]\n\tpath = vendor/shared\n"

// warnsIgnored is the verdict on an import of a missing file that git ignores, or that a submodule not checked out may hold.
var warnsIgnored = verdict{malformedImport, noshow.SeverityMedium, false, noshow.ConfidenceHigh, noshow.BasisDeterministic}

var _ = Describe("An import of a missing file that git ignores (the maintainer, 2026-12-27; #1488)", func() {
	ignoring := func(rules, content string) fstest.MapFS {
		return claudeTree(content, fstest.MapFS{".gitignore": file(rules), "docs/a.md": file("")})
	}

	DescribeTable("warns, and says that git ignores the file", func(rules, name string) {
		report := runOnce(noshow.Input{FS: ignoring(rules, "@"+name+"\n")})

		Expect(report.Complete).To(BeTrue())
		Expect(report.Findings).To(HaveLen(1))
		finding := report.Findings[0]
		Expect(verdictOf(finding)).To(Equal(warnsIgnored))
		Expect(finding.Subject.Text).To(Equal(name))
		Expect([]string{finding.Problem, finding.Remediation}).To(Equal([]string{ignoredProblem, ignoredAdvice + notAnImport}))
		Expect(report.Facts.Edges[0].Status).To(Equal(noshow.EdgeMissingTarget))
	},
		Entry("the file itself", "docs/mine.md\n", "docs/mine.md"),
		Entry("a pattern", "*.local.md\n", "docs/me.local.md"),
		Entry("a folder above it that is not there", "private/\n", "private/mine.md"),
		Entry("a folder above it that is there", "docs/\n", "docs/mine.md"),
		Entry("a configuration file", "local.json\n", "local.json"),
		Entry("a name with ./ and no extension", "/notes\n", "./notes"),
		Entry("code in a folder that is there", "docs/gen.ts\n", "docs/gen.ts"),
	)

	DescribeTable("goes by every ignore rule of the run", func(in noshow.Input, want verdict) {
		in.FS = claudeTree("@docs/mine.md\n", fstest.MapFS{".gitignore": file("docs/mine.md\n")})
		if in.Ignore.InfoExclude != nil {
			in.FS = claudeTree("@docs/mine.md\n", nil)
		}

		report := runOnce(in)

		Expect(report.Findings).To(HaveLen(1))
		Expect(verdictOf(report.Findings[0])).To(Equal(want))
	},
		Entry("an exclude file that the caller gives", noshow.Input{Ignore: noshow.IgnoreInput{InfoExclude: []byte("docs/mine.md\n")}}, warnsIgnored),
		Entry("none, when the caller turns them off", noshow.Input{Ignore: noshow.IgnoreInput{Disable: true}}, blocks),
	)

	It("reads the .gitignore of a folder below the root", func() {
		tree := fstest.MapFS{"pkg/CLAUDE.md": file("@mine.md\n"), "pkg/.gitignore": file("/mine.md\n")}

		Expect(verdictOf(runOnce(noshow.Input{FS: tree}).Findings[0])).To(Equal(warnsIgnored))
	})

	It("looks where a link leads", func() {
		tree := ignoring("private/\n", "@docs/mine.md\n")
		tree["docs/mine.md"] = link("../private/mine.md")

		Expect(verdictOf(runOnce(noshow.Input{FS: tree}).Findings[0])).To(Equal(warnsIgnored))
	})

	It("warns for a link to nothing that git ignores itself, as a clone without the link does (review of PR 1492, L2)", func() {
		tree := ignoring("mine.md\n", "@mine.md\n")
		tree["mine.md"] = link("gone.md")

		Expect(verdictOf(runOnce(noshow.Input{FS: tree}).Findings[0])).To(Equal(warnsIgnored))
	})

	It("warns in the settings' other reading too, so that the run stays complete", func() {
		tree := ignoring("mine.md\n", "@docs/mine.md\n@mine.md\n")
		tree[".gitignore"] = file("mine.md\n")
		tree[sharedSettings] = excludingSettings("**/app/CLAUDE.md")

		Expect(runOnce(noshow.Input{FS: tree}).Complete).To(BeTrue())
	})

	It("names a mark after the path too", func() {
		report := runOnce(noshow.Input{FS: ignoring("local.json\n", "See @local.json, now\n")})

		Expect(verdictOf(report.Findings[0])).To(Equal(warnsIgnored))
		Expect(report.Findings[0].Remediation).To(Equal(ignoredAdvice + missingMarkAdvice + notAnImport))
	})

	DescribeTable("blocks as before", func(rules, name string) {
		report := runOnce(noshow.Input{FS: ignoring(rules, "@"+name+"\n")})

		Expect(report.Findings).To(HaveLen(1))
		Expect(verdictOf(report.Findings[0])).To(Equal(blocks))
	},
		Entry("a missing file that no rule matches", "docs/mine.md\n", "docs/other.md"),
		Entry("one that a ! pattern keeps", "docs/*\n!docs/mine.md\n", "docs/mine.md"),
		Entry("one that a ! pattern keeps under one that matches all", "*\n!*.md\n", "mine.md"),
		Entry("one whose name a rule gives to folders alone (review of PR 1492, M2)", "*/\n!docs/\n", "STYLE.md"),
		Entry("the same, by its own name", "docs/b.md/\n", "./docs/b.md"),
		Entry("one in a folder that the walk skips and git does not ignore", "other/\n", "node_modules/pkg/rules.md"),
		Entry("one with backslashes, which loads nothing in any clone", "docs/mine.md\n", `docs\mine.md`),
	)

	It("keeps the low finding of a name that may be a package or code", func() {
		report := runOnce(noshow.Input{FS: ignoring("*.js\n", "@org/chart.js\n")})

		Expect(report.Findings).To(HaveLen(1))
		Expect(verdictOf(report.Findings[0])).To(Equal(mayBeAnother))
	})

	It("follows one that is there", func() {
		tree := ignoring("docs/mine.md\n", "@docs/mine.md\n")
		tree["docs/mine.md"] = file("@gone.md\n")

		report := runOnce(noshow.Input{FS: tree})

		Expect(importedFiles(report)).To(Equal([]string{"docs/mine.md"}))
		Expect(subjectsOf(report, malformedImport)).To(Equal([]string{"gone.md"}))
	})

	It("blocks past the fourth level, where the file loads in no clone", func() {
		tree := importChain("@mine.md\n")
		tree[".gitignore"] = file("mine.md\n")

		report := runOnce(noshow.Input{FS: tree})

		Expect(report.Findings).To(HaveLen(1))
		Expect([]any{report.Findings[0].RuleID, report.Findings[0].Blocking}).To(Equal([]any{tooDeepImport, true}))
		Expect(report.Findings[0].Problem).To(Equal(tooDeepProblem + " " + ignoredProblem))
		Expect(report.Findings[0].Remediation).NotTo(ContainSubstring("the import can stay"))
	})

	DescribeTable("warns in a submodule that is not checked out (consensus panel round 32, Q1)", func(name, moreAdvice, modules string, more fstest.MapFS) {
		tree := claudeTree("See @"+name+"\n", more)
		tree[".gitmodules"] = file(modules)

		for _, fsys := range []fs.FS{tree, struct{ fs.FS }{tree}} {
			report := runOnce(noshow.Input{FS: fsys})

			Expect(report.Complete).To(BeTrue())
			Expect(report.Findings).To(HaveLen(1))
			Expect(verdictOf(report.Findings[0])).To(Equal(warnsIgnored))
			Expect(report.Findings[0].Problem).To(Equal(submoduleProblem))
			Expect(report.Findings[0].Remediation).To(Equal(submoduleAdvice + moreAdvice + notAnImport))
		}
	},
		Entry("whose folder is not there", "vendor/shared/a.md", "", sharedModule, nil),
		Entry("whose folder is empty", "vendor/shared/a.md", "", sharedModule, fstest.MapFS{"vendor/shared": emptyFolder}),
		Entry("with punctuation after the path", "vendor/shared/a.md。", missingMarkAdvice, sharedModule, nil),
		Entry("in a submodule of one that is checked out, which --recursive brings (L20)", "vendor/shared/in/a.md", "", sharedModule,
			fstest.MapFS{"vendor/shared/.git": file("gitdir: x\n"), "vendor/shared/.gitmodules": file("[submodule \"in\"]\n\tpath = in\n")}),
		Entry("in a folder of one that is checked out", "vendor/shared/in/a.md", "", sharedModule+"[submodule \"in\"]\n\tpath = vendor/shared/in\n",
			fstest.MapFS{"vendor/shared/b.md": file("")}),
	)

	DescribeTable("blocks as for any missing file in what only looks like one", func(modules string, more fstest.MapFS) {
		tree := claudeTree("See @vendor/shared/a.md\n", more)
		tree[".gitmodules"] = file(modules)

		report := runOnce(noshow.Input{FS: tree})

		Expect(report.Complete).To(BeTrue())
		Expect(report.Findings).To(HaveLen(1))
		Expect(verdictOf(report.Findings[0])).To(Equal(blocks))
		Expect(report.Findings[0].Problem).To(Equal(missingProblem))
	},
		Entry("a submodule that is checked out", sharedModule, fstest.MapFS{"vendor/shared/b.md": file("")}),
		Entry("one that holds only git's own file", sharedModule, fstest.MapFS{"vendor/shared/.git": file("gitdir: x")}),
		Entry("an empty folder that .gitmodules does not name", "", fstest.MapFS{"vendor/shared": emptyFolder}),
		Entry("a folder that is not there beside one that it names", "[submodule \"b\"]\n\tpath = vendor/b\n", nil),
	)

	It("blocks past the fourth level in a submodule that is not checked out, where the file loads in no clone", func() {
		tree := importChain("@shared/a.md\n")
		tree[".gitmodules"] = file("[submodule \"shared\"]\n\tpath = shared\n")

		report := runOnce(noshow.Input{FS: tree})

		Expect(report.Findings).To(HaveLen(1))
		Expect([]any{report.Findings[0].RuleID, report.Findings[0].Blocking}).To(Equal([]any{tooDeepImport, true}))
	})

	It("keeps the low finding of a name in a submodule that may be a package", func() {
		tree := claudeTree("See @org/chart.js\n", fstest.MapFS{".gitmodules": file("[submodule \"org\"]\n\tpath = org\n")})

		Expect(verdictOf(runOnce(noshow.Input{FS: tree}).Findings[0])).To(Equal(mayBeAnother))
	})

	It("warns for one in a submodule that git ignores", func() {
		tree := ignoring("*.local.md\n", "@shared/a.local.md\n")
		tree[".gitmodules"] = file("[submodule \"shared\"]\n\tpath = shared\n")

		Expect(verdictOf(runOnce(noshow.Input{FS: tree}).Findings[0])).To(Equal(warnsIgnored))
	})
})
