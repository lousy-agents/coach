package noshow_test

import (
	"io/fs"
	"strings"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/noshow"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// verdict is what a finding says of how sure noshow is and of what a caller does with it.
type verdict struct {
	rule       string
	severity   noshow.Severity
	blocking   bool
	confidence noshow.Confidence
	basis      noshow.Basis
}

var (
	blocks       = verdict{malformedImport, noshow.SeverityHigh, true, noshow.ConfidenceHigh, noshow.BasisDeterministic}
	mayBeAnother = verdict{malformedImport, noshow.SeverityLow, false, noshow.ConfidenceLow, noshow.BasisHeuristic}
	neverText    = verdict{unreadImport, noshow.SeverityMedium, false, noshow.ConfidenceHigh, noshow.BasisDeterministic}
)

func verdictOf(finding noshow.Finding) verdict {
	return verdict{finding.RuleID, finding.Severity, finding.Blocking, finding.Confidence, finding.Basis}
}

var _ = Describe("A name after an @ that no file has (consensus panel rounds 23, Q1, and 24, Q2)", func() {
	withFolder := fstest.MapFS{"src/a.txt": file(""), "file.d": file("")}

	DescribeTable("blocks when it is surely meant as a file", func(name string) {
		finding := onlyFinding("See @"+name+" now\n", withFolder)

		Expect(verdictOf(finding)).To(Equal(blocks))
		Expect(finding.Subject.Text).To(Equal(name))
	},
		Entry("a document", "gone.md"), Entry("a document, in capitals", "GONE.MD"),
		Entry(nil, "gone.txt"), Entry(nil, "gone.rst"), Entry(nil, "gone.adoc"), Entry(nil, "gone.asciidoc"),
		Entry("a configuration file", "package.json"), Entry(nil, "gone.yaml"), Entry(nil, "gone.yml"), Entry(nil, "gone.toml"),
		Entry("a document in a folder that is not there", "none/gone.md"),
		Entry("a document in a package's folder that is not there", "none/setup.md"), Entry(nil, "none/setup.txt"),
		Entry("a configuration file in a folder that is there", "src/gone.json"), Entry(nil, "src/none/gone.yaml"),
		Entry("a configuration file with ./, whether or not its folder is there", "./none/gone.json"), Entry(nil, "./gone.toml"),
		Entry("./ and an extension Claude Code loads", "./gone.ts"), Entry("../ in the root's own folder", "./src/../gone.ts"),
		Entry("./ and an extension that is a word", "./gone.org"),
		Entry("./ and no extension, a file Claude Code loads when it is there", "./Makefile"), Entry(nil, "./docs/setup"),
		Entry("code in a folder that is there", "src/gone.ts"), Entry(nil, "src/none/gone.js"),
		Entry("an extension that is a word, in a folder that is there", "src/gone.org"),
	)

	DescribeTable("blocks for ../ and an extension Claude Code loads", func(name string) {
		report := runOnce(noshow.Input{FS: fstest.MapFS{"app/CLAUDE.md": file("See @" + name + "\n")}})

		Expect(report.Findings).To(HaveLen(1))
		Expect(verdictOf(report.Findings[0])).To(Equal(blocks))
	},
		Entry("code", "../gone.ts"), Entry("a configuration file, in a folder that is not there", "../none/gone.yml"),
	)

	It("looks for the first folder from the importing file's own folder", func() {
		report := runOnce(noshow.Input{FS: fstest.MapFS{
			"CLAUDE.md": file("See @src/gone.ts\n"), "app/CLAUDE.md": file("See @src/gone.ts\n"), "app/src/a.txt": file(""),
		}})

		Expect(report.Findings).To(HaveLen(2))
		Expect([]any{report.Findings[0].Path, verdictOf(report.Findings[0])}).To(Equal([]any{"app/CLAUDE.md", blocks}))
		Expect([]any{report.Findings[1].Path, verdictOf(report.Findings[1])}).To(Equal([]any{"CLAUDE.md", mayBeAnother}))
	})

	It("takes a link to a folder for that folder", func() {
		finding := onlyFinding("See @lib/gone.ts\n", fstest.MapFS{"src/a.txt": file(""), "lib": link("src")})

		Expect(verdictOf(finding)).To(Equal(blocks))
	})

	DescribeTable("is reported and does not block when it may be a package, a path alias or a name in code", func(name string) {
		Expect(verdictOf(onlyFinding("See @"+name+" now\n", withFolder))).To(Equal(mayBeAnother))
	},
		Entry("a package", "org/chart.js"), Entry(nil, "vercel/next.js"),
		Entry("a package's configuration file", "tsconfig/strictest/tsconfig.json"), Entry(nil, "acme/eslint-config/base.json"),
		Entry(nil, "org/package.json"), Entry(nil, "none/setup.toml"), Entry(nil, "acme/ci/build.yml"), Entry(nil, "acme/rules.YAML"),
		Entry("a configuration file whose first name is a file and no folder", "file.d/gone.json"),
		Entry("a path alias", "app/utils.ts"),
		Entry("code with no folder", "app.ts"), Entry(nil, "gone.py"), Entry(nil, "gone.rs"), Entry(nil, "gone.html"),
		Entry("an extension that is a word, in a folder that is not there", "notes/x.org"),
		Entry("a first name that is a file and no folder", "file.d/gone.ts"),
	)

	DescribeTable("gives nothing when it reads as something else", func(name string) {
		report := runOnce(noshow.Input{FS: claudeTree("Use @"+name+" here\n", withFolder)})

		expectNoFindings(report)
		Expect(report.Facts.Edges).To(BeEmpty())
		Expect(report.Complete).To(BeTrue())
	},
		Entry("a domain", "acme.org"), Entry("a decorator", "mock.patch"), Entry("a decorator, before a comma", "app.patch,"),
		Entry(nil, "gone.text"), Entry(nil, "gone.pl"), Entry(nil, "gone.bash"), Entry(nil, "gone.log"), Entry(nil, "gone.for"),
		Entry(nil, "gone.make"), Entry(nil, "gone.diff"), Entry(nil, "gone.lock"), Entry(nil, "gone.config"),
		Entry("a second @", "project@fosstodon.org"), Entry("a second @, in a document's name", "a@b.md"), Entry("a second @, with ./", "./a@b.md"),
		Entry("a colon", "maintainer:matrix.org"), Entry("a colon, in a document's name", "a:b.md"), Entry("a colon, with ./", "./a:b.md"),
		Entry("a line number", "gone.md:12"),
		Entry("a call cut off at a space", "CsvFileSource(users.csv, orders.csv)"), Entry("a call, with a document", "Use(rules.md, more)"),
		Entry("an opening bracket, with ./", "./a(b.md"), Entry("an opening bracket after a closing one", "a)b(c.md"),
		Entry("a second @ before a backslash", `a@b\c.md`), Entry("a colon before a backslash", `team:a\c.md`), Entry("an opening bracket before a backslash", `a(b\c.md`),
		Entry("an extension Claude Code does not load", "sam.lee"), Entry("a folder and no extension", "src/gone"),
	)

	DescribeTable("is no matter once a file has it: Claude Code loads the file", func(name string) {
		report := runOnce(noshow.Input{FS: claudeTree("Use @"+name+" here\n", fstest.MapFS{name: file("@gone.md\n")})})

		Expect(subjectsOf(report, malformedImport)).To(Equal([]string{"gone.md"}))
	},
		Entry(nil, "mock.patch"), Entry(nil, "a@b.md"), Entry(nil, "a:b.md"), Entry(nil, "a(b.md"), Entry(nil, "org/chart.js"),
	)

	It("may be a package when its first name is there and is no folder", func() {
		tree := fstest.MapFS{"pipe": {Mode: fs.ModeNamedPipe}}

		Expect(verdictOf(onlyFinding("See @pipe/gone.ts\n", tree))).To(Equal(mayBeAnother))
	})

	It("blocks for a path too long to look up, when its first folder is there", func() {
		Expect(verdictOf(onlyFinding("See @src/"+strings.Repeat("a", 5000)+".ts\n", withFolder))).To(Equal(blocks))
	})

	It("keeps a closing bracket that has an opening one from hiding a document", func() {
		Expect(verdictOf(onlyFinding("See @a(b).md\n", nil))).To(Equal(blocks))
	})

	DescribeTable("with a backslash is one path to the end of the word, without the marks after it", func(written, name string) {
		finding := onlyFinding("See "+written+"\n", fstest.MapFS{"docs/config.json": file(""), "src/app.ts": file("")})

		Expect(verdictOf(finding)).To(Equal(blocks))
		Expect(finding.Problem).To(ContainSubstring("backslash"))
		Expect(finding.Subject.Text).To(Equal(name))
	},
		Entry("before a comma", `@docs\config.json, now`, `docs\config.json`), Entry("before a full stop", `@src\app.ts.`, `src\app.ts`),
		Entry("before two marks", `@docs\config.json?!`, `docs\config.json`), Entry("a document, before a comma", `@docs\a.md, now`, `docs\a.md`),
		Entry("before a bracket that nothing opens", `@docs\config.json) now`, `docs\config.json`),
	)

	It("is only missing when the backslash ends the line, where it breaks it", func() {
		for _, end := range []string{"\\\nmore\n", "\\\n", "\\"} {
			finding := onlyFinding("@./docs/gone.md"+end, nil)

			Expect(verdictOf(finding)).To(Equal(blocks))
			Expect(finding.Problem).To(ContainSubstring("does not exist"))
			Expect(finding.Subject.Text).To(Equal("./docs/gone.md"))
		}
	})

	It("does not take a drive letter for that colon, so a Windows path keeps its finding", func() {
		finding := onlyFinding(`See @C:\notes.md now`+"\n", nil)

		Expect(verdictOf(finding)).To(Equal(blocks))
		Expect(finding.Problem).To(ContainSubstring("backslash"))
	})

	Describe("with ./ or ../ and an extension Claude Code does not load", func() {
		It("gives a finding that does not block, and says that a file there would load nothing either", func() {
			report := runOnce(noshow.Input{FS: claudeTree("See @./logo.png now\n", nil)})

			Expect(report.Findings).To(HaveLen(1))
			Expect(verdictOf(report.Findings[0])).To(Equal(neverText))
			Expect(report.Findings[0].Problem).To(ContainSubstring("extension"))
			Expect(edgeStatuses(report)).To(Equal([][2]string{{"./logo.png", statusNotText}}))
			Expect(report.Facts.Edges[0].To).To(BeEmpty())
		})
	})

	Describe("before a mark that Claude Code reads as part of the name (Q2)", func() {
		DescribeTable("goes by the name without the mark", func(name string, more fstest.MapFS, want verdict) {
			Expect(verdictOf(onlyFinding("See @"+name+" now\n", more))).To(Equal(want))
		},
			Entry("a configuration file that is there", "package.json,", fstest.MapFS{"package.json": file("")}, blocks),
			Entry("a document that is there", "notes.txt,", fstest.MapFS{"notes.txt": file("")}, blocks),
			Entry("code that is there", "foo.ts,", fstest.MapFS{"foo.ts": file("")}, mayBeAnother),
			Entry("code that is there, in a folder", "src/foo.ts,", fstest.MapFS{"src/foo.ts": file("")}, blocks),
			Entry("a configuration file that is not", "package.json,", nil, blocks),
			Entry("a configuration file that is not, before a colon", "package.json:", nil, blocks),
			Entry("a package's configuration file", "acme/tsconfig.json,", nil, mayBeAnother),
			Entry("a configuration file that is not, in a folder that is there", "src/gone.json,", withFolder, blocks),
			Entry("a document in a package's folder that is not there", "acme/setup.txt,", nil, blocks),
			Entry("code that is not", "foo.ts,", nil, mayBeAnother),
		)

		It("does not block for a name that reads as something else, though a file has it (consensus panel round 34, Q1)", func() {
			finding := onlyFinding("Use @mock.patch, or not\n", fstest.MapFS{"mock.patch": file("")})

			Expect(verdictOf(finding)).To(Equal(mayBeAnother))
		})
	})

	Describe("a folder with a slash at its end (Q5)", func() {
		It("is reported when it is there, and does not block", func() {
			finding := onlyFinding("The rules are in @src/ here\n", withFolder)

			Expect(verdictOf(finding)).To(Equal(neverText))
			Expect(finding.Problem).To(ContainSubstring("directory"))
		})

		DescribeTable("gives nothing", func(name string) {
			report := runOnce(noshow.Input{FS: claudeTree("Install @"+name+" here\n", withFolder)})

			expectNoFindings(report)
			Expect(report.Facts.Edges).To(BeEmpty())
		},
			Entry("when it is not there", "types/"), Entry("without the slash", "src"),
		)
	})

	Describe("past the fourth level", func() {
		DescribeTable("is too deep when it would block anywhere else, and keeps its own finding or none otherwise",
			func(name string, want verdict) {
				report := runOnce(noshow.Input{FS: importChain("See @" + name + " here\n")})

				Expect(report.Findings).To(HaveLen(1))
				Expect(verdictOf(report.Findings[0])).To(Equal(want))
			},
			Entry(nil, "gone.md", verdict{tooDeepImport, noshow.SeverityHigh, true, noshow.ConfidenceHigh, noshow.BasisDeterministic}),
			Entry(nil, "org/chart.js", mayBeAnother), Entry(nil, "foo.ts,", mayBeAnother), Entry(nil, "./logo.png", neverText),
			Entry(nil, "acme/tsconfig.json", mayBeAnother),
			Entry("backslashes", `docs\gone.md`, verdict{tooDeepImport, noshow.SeverityHigh, true, noshow.ConfidenceHigh, noshow.BasisDeterministic}),
		)

		It("gives nothing for one that reads as something else", func() {
			expectNoFindings(runOnce(noshow.Input{FS: importChain("Use @mock.patch and @a@b.md here\n")}))
		})
	})
})
