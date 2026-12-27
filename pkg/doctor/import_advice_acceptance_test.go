package doctor_test

import (
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// The panel's own wording (consensus panel rounds 23, Q7, and 24, Q1).
const (
	notAnImport = " If this is not meant as an import, such as a package, decorator, path alias, email address or example, put it in a code span whose backticks touch it, as in `@scope/name.js`; Claude Code reads no import there."

	missingProblem = "This @import names a file that does not exist in the repository, so Claude Code loads nothing for it."
	missingAdvice  = "If it is meant to load instructions, change it to name the file that holds them; a relative path is read from the folder of the file that holds the import. Do not create a file only to clear this finding."

	marksProblem = "The file is there, but Claude Code reads the punctuation right after this @import as part of the file's name, so it loads nothing. Claude Code drops trailing punctuation only after a name that ends in .md, and letters such as 's and marks such as 。 break the name even then."
	marksAdvice  = "To load it, put the import on its own line, or put a space right after the path."

	missingMarkAdvice = " Put a space right after the path too, before any mark or other text."

	backslashProblem = "Claude Code ends an @import's path at a backslash, so it loads nothing for this one."
	backslashAdvice  = "Write / between folders, on Windows too; a backslash belongs only before a space in a name. If the file's own name holds a backslash, rename it."

	noTextProblem = "This @import names a file whose extension Claude Code does not load as text, and no file has that name, so it loads nothing for it."
	noTextAdvice  = "If it is meant to load instructions, change it to name a text file that holds them, such as a Markdown file. Do not create a file only to clear this finding."

	tooDeepProblem = "Claude Code expands imports only four hops deep, so it does not load this file."
	tooDeepAdvice  = "Import it from a file fewer hops from the CLAUDE.md that loads it, or move its text into the file that imports it."

	absoluteProblem = "This @import names an absolute path, outside the repository: Claude Code loads it only after a one-time approval in an interactive session, and another clone or machine may not have it."
	absoluteAdvice  = "Move the file into the repository and import it by a relative path. If this is a path alias, such as @/ in a web project, or not an import, put it in a code span whose backticks touch it. To load a repository file, use a relative path."
	homeAdvice      = "Move the file into the repository and import it by a relative path, or keep the import if every user is meant to supply their own copy."

	moveNearer = "Move the file into the repository and import it by a relative path, from a file fewer hops from the CLAUDE.md that loads it."

	outsideMarkProblem = "This @import names a file outside the repository, and Claude Code reads the punctuation right after it as part of the file's name, so it loads nothing."

	folderProblem = "This @import names a directory or a special file, which Claude Code does not load as instructions."
	folderAdvice  = "Import a file instead, such as one inside the directory."

	cannotTell = "Doctor cannot tell whether this is an import or prose that starts with @. "
)

var _ = Describe("What a finding says is wrong with an @import, and what to do about it (consensus panel rounds 23, Q7, and 24, Q1)", func() {
	present := fstest.MapFS{"package.json": file(""), "foo.ts": file(""), `docs/a.md`: file("")}

	DescribeTable("gives why in the problem and only what to do in the remediation, and says how to write what is no import",
		func(content, problem, remediation string) {
			finding := onlyFinding(content, present)

			Expect(finding.Problem).To(Equal(problem))
			Expect(finding.Remediation).To(Equal(remediation))
		},
		Entry("a missing file", "@gone.md\n", missingProblem, missingAdvice+notAnImport),
		Entry("a missing file that may be something else", "@org/chart.js\n", missingProblem, cannotTell+missingAdvice+notAnImport),
		Entry("a missing configuration file that may be a package's", "@org/package.json\n", missingProblem, cannotTell+missingAdvice+notAnImport),
		Entry("a mark after a file that is there", "See @package.json, now\n", marksProblem, marksAdvice+notAnImport),
		Entry("a mark after code that is there", "See @foo.ts, now\n", marksProblem, cannotTell+marksAdvice+notAnImport),
		Entry("a mark after a missing file", "See @gone.json, now\n", missingProblem, missingAdvice+missingMarkAdvice+notAnImport),
		Entry("a missing file that would load nothing", "See @./gone.png now\n", noTextProblem, noTextAdvice+notAnImport),
		Entry("backslashes", `@docs\a.md`, backslashProblem, backslashAdvice+notAnImport),
		Entry("an escaped _", `@docs/my\_file.md`, backslashProblem, backslashAdvice+notAnImport),
		Entry("a folder", "The rules are in @docs/ here\n", folderProblem, folderAdvice+notAnImport),
		Entry("a mark after an absolute path", "See @/etc/notes.txt, now\n", outsideMarkProblem, absoluteAdvice+missingMarkAdvice),
		Entry("a mark after a path in the home folder", "See @~/notes.txt, now\n", outsideMarkProblem, homeAdvice+missingMarkAdvice),
	)

	It("says of an absolute path how to load the file, and what to do with a path alias", func() {
		finding := onlyOutsideFinding("@/components/ui/button.tsx\n")

		Expect([]string{finding.Problem, finding.Remediation}).To(Equal([]string{absoluteProblem, absoluteAdvice}))
	})

	DescribeTable("says of an import past the fourth level what else keeps it from loading, so one fix is enough",
		func(last string, more fstest.MapFS, problem, remediation string) {
			tree := importChain(last)
			for name, there := range more {
				tree[name] = there
			}

			report := runOnce(doctor.Input{FS: tree})

			Expect(report.Findings).To(HaveLen(1))
			Expect(report.Findings[0].RuleID).To(Equal(tooDeepImport))
			Expect(report.Findings[0].Problem).To(Equal(tooDeepProblem + problem))
			Expect(report.Findings[0].Remediation).To(Equal(tooDeepAdvice + remediation + notAnImport))
		},
		Entry("nothing", "@5.md\n", fstest.MapFS{"5.md": file("")}, "", ""),
		Entry("the file is missing", "@5.md\n", nil, " "+missingProblem, " "+missingAdvice),
		Entry("a mark follows the path", "See @5.json, now\n", fstest.MapFS{"5.json": file("")}, " "+marksProblem, " "+marksAdvice),
		Entry("both", "See @5.json, now\n", nil, " "+missingProblem, " "+missingAdvice+missingMarkAdvice),
		Entry("backslashes", `See @docs\5.md now`, fstest.MapFS{"docs/5.md": file("")}, " "+backslashProblem, " "+backslashAdvice),
	)

	DescribeTable("says of an import past the fourth level that leads out of the repository that Claude Code loads nothing for it, approved or not",
		func(last string, more fstest.MapFS, problem, advice string) {
			tree := importChain(last)
			for name, there := range more {
				tree[name] = there
			}

			report := runOnce(doctor.Input{FS: tree})

			Expect(report.Findings).To(HaveLen(1))
			Expect(report.Findings[0].RuleID).To(Equal("doctor/external-claude-import"))
			Expect(report.Findings[0].Severity).To(Equal(doctor.SeverityMedium))
			Expect(report.Findings[0].Blocking).To(BeFalse())
			Expect(report.Findings[0].Problem).To(Equal(problem + " Claude Code expands imports only four hops deep, so it loads nothing for this one, approved or not."))
			Expect(report.Findings[0].Remediation).To(Equal(advice))
		},
		Entry("the home folder", "@~/notes.md\n", nil, "This @import names a file in the home folder, outside the repository.",
			moveNearer+" If every user is meant to supply their own copy, keep the path and only import it from such a file."),
		Entry("an absolute path", "@/etc/notes.md\n", nil, "This @import names an absolute path, outside the repository.",
			moveNearer+" If this is a path alias, such as @/ in a web project, or not an import, put it in a code span whose backticks touch it."),
		Entry("above the root", "@../notes.md\n", nil, "This @import's .. segments rise above the repository's root.", moveNearer),
		Entry("a link out", "@out.md\n", fstest.MapFS{"out.md": link("../notes.md")}, "This @import reaches a file outside the repository through a symbolic link.",
			moveNearer+" If the shared file outside it is intended, keep the link and only import it from such a file."),
	)

	It("says of one with punctuation after it that the hops stop it too", func() {
		finding := runOnce(doctor.Input{FS: importChain("See @/etc/notes.json, now\n")}).Findings[0]

		Expect(finding.Problem).To(Equal("This @import names an absolute path, outside the repository. Claude Code expands imports only four hops deep, so it loads nothing for this one, approved or not. It also reads the punctuation right after the path as part of the file's name."))
		Expect(finding.Remediation).To(HaveSuffix(missingMarkAdvice))
	})

	It("says of an import at the fourth level that leads out of the repository what it says anywhere", func() {
		tree := importChain("Text.\n")
		tree["3.md"] = file("@/etc/notes.txt\n")

		Expect(findingsOf(runOnce(doctor.Input{FS: tree}), "doctor/external-claude-import")[0].Problem).To(Equal(absoluteProblem))
	})

	It("never tells anyone to create a file", func() {
		tree := claudeTree("@gone.md @org/chart.js @a.json, @./b.png @c\\d.md\n", nil)

		for _, finding := range runOnce(doctor.Input{FS: tree}).Findings {
			Expect(finding.Remediation).NotTo(ContainSubstring("Create"))
		}
	})
})
