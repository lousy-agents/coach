package doctor_test

import (
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const (
	loadedByImportProblem = "This @import loads nothing, since Claude Code reads the text right after its path as part of the file's name. " +
		"What it names is loaded all the same: the first of the related locations is an import that loads it."
	loadedByItselfProblem = "This @import loads nothing, since Claude Code reads the text right after its path as part of the file's name. " +
		"What it names is loaded all the same: Claude Code loads it by itself, as it does a CLAUDE.md or a rule."
	loadedAnywayAdvice = "If the text only names the file, leave out the @, or put the path in a code span. If it is meant to load the file, put it on a line of its own, with white space right after the path, so that the file stays loaded when nothing else loads it."

	bothLoadedProblem = "Claude Code reads the @paths that touch here as one name, so it loads nothing for any of them. The files they name are loaded all the same: " +
		"each of the related locations is an import that loads one of them, and Claude Code loads any other by itself, as it does a CLAUDE.md or a rule."
	bothLoadedAdvice = "If the text only names the files, leave out each @, or put each path in a code span. If it is meant to load them, put each @import on its own line, so that the files stay loaded when nothing else loads them."

	eachPathProblem        = "Claude Code reads this @path and the one that touches it as one name, so it loads nothing for either. A path ends only at white space."
	eachPathAdvice         = "To load both files, put each @import on its own line, or put a space before each @ and one after each path. Leave out one whose file is not there."
	eachPathFromRootAdvice = "Write each path from this file's folder, with one `../` for each folder between this file and the root, and put each @import on its own line, or put a space before each @ and one after each path. Leave out one only when neither folder has its file."
	eachPathSpaceAdvice    = " Put a space before the @ and one after the path too, since Claude Code reads the paths that touch here as one name."
)

// warnsLoaded is the verdict on text that loads nothing and names a file that something else loads.
var warnsLoaded = verdict{malformedImport, doctor.SeverityMedium, false, doctor.ConfidenceHigh, doctor.BasisDeterministic}

var _ = Describe("An @path that loads nothing because of the text it touches, when something else loads the file (council round 37)", func() {
	present := fstest.MapFS{
		"docs/x.md": file(""), "docs/y.md": file(""), "package.json": file("{}"), "Makefile": file(""), "main.ts": file(""), "src/app.ts": file(""),
	}

	DescribeTable("warns, and gives the import that loads it", func(content, subject string) {
		finding := onlyFinding(content, present)

		Expect(verdictOf(finding)).To(Equal(warnsLoaded))
		Expect(finding.Subject.Text).To(Equal(subject))
		Expect([]string{finding.Problem, finding.Remediation}).To(Equal([]string{loadedByImportProblem, loadedAnywayAdvice}))
		Expect(finding.RelatedLocations[0].Path).To(Equal("CLAUDE.md"))
		Expect(finding.RelatedLocations[0].Range.StartLine).To(Equal(1))
	},
		Entry("the letters after an apostrophe", "Follow @docs/x.md now.\n\nWhen @docs/x.md's rules conflict, ask.\n", "docs/x.md's"),
		Entry("a curly apostrophe", "@docs/x.md\n\n@docs/x.md’s rules\n", "docs/x.md’s"),
		Entry("a footnote's mark", "@docs/x.md\n\nSee @docs/x.md[^1].\n\n[^1]: A note.\n", "docs/x.md[^1]."),
		Entry("a comma after a configuration file", "@package.json\n\nIn @package.json, look.\n", "package.json,"),
		Entry("a path and what is no path", "@docs/x.md\n\n@docs/x.md@main\n", "docs/x.md@main"),
	)

	It("gives the import of each of two paths, and says how to load both", func() {
		finding := onlyFinding("@docs/y.md\n\n@docs/x.md\n\n@docs/x.md+@docs/y.md\n", present)

		Expect(verdictOf(finding)).To(Equal(warnsLoaded))
		Expect(finding.Subject.Text).To(Equal("docs/x.md+@docs/y.md"))
		Expect([]string{finding.Problem, finding.Remediation}).To(Equal([]string{bothLoadedProblem, bothLoadedAdvice}))
		Expect(finding.RelatedLocations).To(HaveLen(2))
		Expect([]int{finding.RelatedLocations[0].Range.StartLine, finding.RelatedLocations[1].Range.StartLine}).To(Equal([]int{3, 1}))
	})

	It("gives the import of one that a line number follows too", func() {
		finding := onlyFinding("@docs/x.md\n\n@docs/y.md\n\n@docs/x.md,@docs/y.md:12\n", present)

		Expect(finding.Problem).To(Equal(bothLoadedProblem))
		Expect(finding.RelatedLocations).To(HaveLen(2))
	})

	It("gives the import of the fewest hops, of two that lead to the file", func() {
		tree := claudeTree("@docs/y.md\n@docs/x.md\n\n@docs/x.md's rules\n", present)
		tree["docs/y.md"] = file("@x.md\n")

		Expect(onlyFindingIn(tree).RelatedLocations[0].Path).To(Equal("CLAUDE.md"))
	})

	It("says nothing of a missing file at a footnote's mark on a name with no extension", func() {
		finding := onlyFinding("@Makefile\n\n@./Makefile[^1]\n", present)

		Expect(finding.Blocking).To(BeFalse())
		Expect(finding.Problem).To(Equal(loadedByImportProblem))
	})

	It("finds the import below the text, and in another file", func() {
		tree := claudeTree("@docs/x.md's rules\n\n@docs/y.md\n", present)
		tree["docs/y.md"] = file("@x.md\n")

		report := runOnce(doctor.Input{FS: tree})

		Expect(report.Findings).To(HaveLen(1))
		Expect(verdictOf(report.Findings[0])).To(Equal(warnsLoaded))
		Expect(report.Findings[0].RelatedLocations[0]).To(Equal(doctor.Location{Path: "docs/y.md", Range: &doctor.Range{StartLine: 1, EndLine: 1, StartColumn: 1, EndColumn: 6}}))
	})

	It("gives no import that claudeMdExcludes keeps from loading, though it leads to the same file", func() {
		tree := claudeTree("@link.md\n@docs/x.md\n\n@docs/x.md's rules\n", present)
		tree["link.md"], tree[".claude/settings.json"] = link("docs/x.md"), file(`{"claudeMdExcludes": ["**/link.md"]}`)

		Expect(onlyFindingIn(tree).RelatedLocations[0].Range.StartLine).To(Equal(2))
	})

	It("says of a file that Claude Code loads by itself that it does", func() {
		tree := claudeTree("@.claude/rules/a.md's rules\n", fstest.MapFS{".claude/rules/a.md": file("")})

		finding := onlyFindingIn(tree)

		Expect(verdictOf(finding)).To(Equal(warnsLoaded))
		Expect([]string{finding.Problem, finding.Remediation}).To(Equal([]string{loadedByItselfProblem, loadedAnywayAdvice}))
		Expect(finding.RelatedLocations).To(BeEmpty())
	})

	It("says of a path from the root in a rule how to write it", func() {
		tree := claudeTree("@docs/x.md\n", present)
		tree[".claude/rules/a.md"] = file("@docs/x.md's rules\n")

		finding := onlyFindingIn(tree)

		Expect(verdictOf(finding)).To(Equal(warnsLoaded))
		Expect(finding.Remediation).To(Equal(loadedAnywayAdvice + fromRootToo))
	})

	It("lists no more related locations than the limit, and counts the rest", func() {
		tree := claudeTree("@docs/x.md\n\n@docs/x.md's rules\n", present)
		tree["CLAUDE.local.md"] = link("CLAUDE.md")

		finding := runOnce(doctor.Input{FS: tree, Limits: doctor.Limits{MaxRelatedLocations: 1}}).Findings[0]

		Expect(finding.RelatedLocations).To(HaveLen(1))
		Expect(finding.RelatedLocations[0].Range.StartLine).To(Equal(1))
		Expect(finding.RelatedLocationsLeftOut).To(Equal(1))
	})

	It("blocks on a path from the root that nothing touches", func() {
		tree := claudeTree("@docs/x.md\n", present)
		tree[".claude/rules/a.md"] = file("@docs/x.md\n")

		Expect(verdictOf(onlyFindingIn(tree))).To(Equal(blocks))
	})

	It("stays low where the name may be no file", func() {
		finding := onlyFinding("@Makefile\n\n@Makefile's targets\n", present)

		Expect(verdictOf(finding)).To(Equal(mayBeAnother))
		Expect(finding.Problem).To(Equal(loadedByImportProblem))
	})

	It("blocks when the only other import is too deep to load it", func() {
		tree := importChain("@5.md\n")
		tree["5.md"], tree["CLAUDE.md"] = file(""), file("@1.md\n\n@5.md's rules\n")

		Expect(runOnce(doctor.Input{FS: tree}).Findings).To(ContainElement(HaveField("Subject.Text", "5.md's")))
		for _, finding := range runOnce(doctor.Input{FS: tree}).Findings {
			Expect(finding.Blocking).To(BeTrue())
		}
	})

	It("says nothing more of one past the fourth level", func() {
		tree := importChain("@5.md's rules\n")
		tree["5.md"] = file("")
		tree["CLAUDE.md"] = file("@1.md\n\n@5.md\n")

		expectNoFindings(runOnce(doctor.Input{FS: tree}))
	})

	Describe("of two paths that touch, one loaded elsewhere", func() {
		DescribeTable("gives the other what it would get by itself, and names only that", func(content, subject string, column int, want verdict, problem, remediation string) {
			finding := onlyFinding(content, present)

			Expect(verdictOf(finding)).To(Equal(want))
			Expect(finding.Subject.Text).To(Equal(subject))
			Expect(finding.Evidence.Text).To(Equal("@" + subject))
			Expect(finding.Range.StartColumn).To(Equal(column))
			Expect(finding.Range.EndColumn).To(Equal(column + 1 + len(subject)))
			Expect([]string{finding.Problem, finding.Remediation}).To(Equal([]string{problem, remediation}))
		},
			Entry("the second is there", "@docs/x.md\n\nSee @docs/x.md+@docs/y.md\n", "docs/y.md", 16, blocks, eachPathProblem, eachPathAdvice+notAnImport),
			Entry("the first is there", "@docs/y.md\n\nSee @docs/x.md+@docs/y.md\n", "docs/x.md", 5, blocks, eachPathProblem, eachPathAdvice+notAnImport),
			Entry("a footnote's mark and a comma between them", "@docs/x.md\n\nSee @docs/x.md[^1],@docs/y.md now.\n", "docs/y.md", 20, blocks, eachPathProblem, eachPathAdvice+notAnImport),
			Entry("the letters after an apostrophe between them", "@docs/x.md\n\n@docs/x.md's+@docs/y.md\n", "docs/y.md", 14, blocks, eachPathProblem, eachPathAdvice+notAnImport),
			Entry("two commas between them", "@docs/x.md\n\n@docs/x.md,,@docs/y.md\n", "docs/y.md", 13, blocks, eachPathProblem, eachPathAdvice+notAnImport),
			Entry("a bracket on both sides of a comma between them", "@docs/x.md\n\n(see @docs/x.md),(@docs/y.md in it)\n", "docs/y.md", 19, blocks, eachPathProblem, eachPathAdvice+notAnImport),
			Entry("brackets and a plus", "@docs/x.md\n\n@docs/x.md)+(@docs/y.md\n", "docs/y.md", 14, blocks, eachPathProblem, eachPathAdvice+notAnImport),
			Entry("the first with a footnote's mark", "@docs/y.md\n\n@docs/x.md[^1],@docs/y.md\n", "docs/x.md[^1]", 1, blocks, eachPathProblem, eachPathAdvice+notAnImport),
			Entry("a third between them that is no file", "@docs/x.md\n\n@docs/x.md,@alice,@docs/y.md\n", "docs/y.md", 19, blocks, eachPathProblem, eachPathAdvice+notAnImport),
			Entry("a third between them that is loaded too", "@docs/x.md @Makefile\n\n@docs/x.md+@Makefile+@docs/y.md\n", "docs/y.md", 22, blocks, eachPathProblem, eachPathAdvice+notAnImport),
			Entry("a colon and a quote between them", "@docs/x.md\n\n@docs/x.md:\"@docs/y.md\n", "docs/y.md", 13, blocks, eachPathProblem, eachPathAdvice+notAnImport),
			Entry("the second is missing after two marks", "@docs/x.md\n\n@docs/x.md[^1],@docs/gone.md\n", "docs/gone.md", 16, blocks, missingProblem, missingAdvice+eachPathSpaceAdvice+notAnImport),
			Entry("a line number and a comma between them", "@docs/x.md\n\n@docs/x.md:12,@docs/y.md\n", "docs/y.md", 15, blocks, eachPathProblem, eachPathAdvice+notAnImport),
			Entry("a number in brackets between them", "@docs/x.md\n\n@docs/x.md[1],@docs/y.md\n", "docs/y.md", 15, blocks, eachPathProblem, eachPathAdvice+notAnImport),
			Entry("the second is missing", "@docs/x.md\n\n@docs/x.md@docs/gone.md\n", "docs/gone.md", 11, blocks, missingProblem, missingAdvice+eachPathSpaceAdvice+notAnImport),
			Entry("the second may be no file", "@docs/x.md\n\n@docs/x.md+@main.ts\n", "main.ts", 12, mayBeAnother, eachPathProblem, cannotTell+eachPathAdvice+notAnImport),
		)

		It("counts no name that is no file toward the four paths it tells apart", func() {
			finding := onlyFinding("@docs/x.md\n\n@docs/x.md,@ann,@bob,@cho,@dan\n", present)

			Expect(verdictOf(finding)).To(Equal(warnsLoaded))
		})

		It("names all of the text when two others are left", func() {
			finding := onlyFinding("@docs/x.md\n\n@docs/x.md+@docs/y.md+@src/app.ts\n", present)

			Expect(verdictOf(finding)).To(Equal(blocks))
			Expect(finding.Subject.Text).To(Equal("docs/x.md+@docs/y.md+@src/app.ts"))
		})

		It("tells four apart", func() {
			finding := onlyFinding("@docs/x.md @docs/y.md @src/app.ts\n\n@docs/x.md+@docs/y.md+@src/app.ts+@package.json\n", present)

			Expect(finding.Subject.Text).To(Equal("package.json"))
		})

		It("names all of the text of more than four, since it does not tell those apart", func() {
			finding := onlyFinding("@docs/x.md @docs/y.md @src/app.ts\n\n@docs/x.md+@docs/y.md+@src/app.ts+@docs/x.md+@docs/gone.md\n", present)

			Expect(verdictOf(finding)).To(Equal(blocks))
			Expect(finding.Subject.Text).To(Equal("docs/x.md+@docs/y.md+@src/app.ts+@docs/x.md+@docs/gone.md"))
			Expect(finding.Problem).To(Equal(eachPathProblem))
		})

		It("says of one outside the repository what it does when it stands alone", func() {
			const external = "doctor/external-claude-import"
			alone := findingsOf(runOnce(doctor.Input{FS: claudeTree("@~/y.md\n", present)}), external)[0]
			touched := findingsOf(runOnce(doctor.Input{FS: claudeTree("@docs/x.md\n\n@docs/x.md+@~/y.md\n", present)}), external)[0]

			Expect([]string{touched.Subject.Text, touched.Problem, touched.Remediation}).To(Equal([]string{alone.Subject.Text, alone.Problem, alone.Remediation}))
		})
	})
})

var _ = Describe("What touches a path in a rule or a subfolder, for a file at the root (council round 37)", func() {
	present := fstest.MapFS{
		"Makefile": file(""), "LICENSE": file(""), "Cargo.lock": file(""), "app.ts": file(""), "test": file(""), "docs/x.md": file(""), "docs/y.md": file(""), "package.json": file("{}"),
	}
	inRule := func(content string) doctor.Finding {
		tree := fstest.MapFS{".claude/rules/a.md": file(content)}
		for name, there := range present {
			tree[name] = there
		}
		return onlyFindingIn(tree)
	}

	DescribeTable("does not block after a name that may be no file, and gives both fixes", func(content, subject string) {
		finding := inRule(content)

		Expect(verdictOf(finding)).To(Equal(mayBeAnother))
		Expect(finding.Subject.Text).To(Equal(subject))
		Expect([]string{finding.Problem, finding.Remediation}).To(Equal([]string{fromRootProblem, cannotTell + fromRootAdvice + missingMarkAdvice + notAnImport}))
	},
		Entry("no extension", "@Makefile's targets\n", "Makefile's"), Entry("a name in capitals", "@LICENSE's text\n", "LICENSE's"),
		Entry("a word", "Use @test's helpers.\n", "test's"), Entry("a lock file", "@Cargo.lock's pins\n", "Cargo.lock's"),
		Entry("code", "@app.ts's exports\n", "app.ts's"), Entry("a mark of Chinese", "见 @Makefile。\n", "Makefile。"),
	)

	DescribeTable("blocks all the same", func(content string) {
		Expect(verdictOf(inRule(content))).To(Equal(blocks))
	},
		Entry("on the name alone", "@Makefile\n"), Entry("on the name and a comma", "@Makefile, then\n"),
		Entry("after a document", "@docs/x.md's rules\n"), Entry("after a configuration file", "@package.json's fields\n"),
	)

	DescribeTable("says of two paths how to write each when only one is from the root (review of PR 1504, M13)", func(content string) {
		tree := fstest.MapFS{"pkg/CLAUDE.md": file(content), "pkg/README.md": file(""), "docs/x.md": file(""), "z.md": file("")}

		finding := onlyFindingIn(tree)

		Expect(verdictOf(finding)).To(Equal(blocks))
		Expect([]string{finding.Problem, finding.Remediation}).To(Equal([]string{fromRootProblem + " It also reads the path that touches this one as part of the name.", eachPathFromRootAdvice + notAnImport}))
	},
		Entry("the second", "@README.md,@docs/x.md\n"), Entry("the first", "@docs/x.md,@README.md\n"),
		Entry("the one after a third that is loaded", "@README.md\n\n@README.md,@../z.md,@docs/x.md\n"),
	)

	It("says of two paths how to write each", func() {
		finding := inRule("@docs/x.md+@docs/y.md\n")

		Expect(verdictOf(finding)).To(Equal(blocks))
		Expect([]string{finding.Problem, finding.Remediation}).To(Equal([]string{fromRootProblem + " It also reads the path that touches this one as part of the name.", eachPathFromRootAdvice + notAnImport}))
	})
})
