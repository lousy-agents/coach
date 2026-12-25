package doctor_test

import (
	"strings"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Broken references: the finding (AC-10.1)", func() {
	It("places a Markdown link's target, quotes the link and says that the fix cannot be determined", func() {
		report := runOnce(doctor.Input{FS: agentsTree("# Rules\n\nRead [the guide](docs/gone.md#setup) first.\n", nil)})

		Expect(report.Findings).To(HaveLen(1))
		finding := report.Findings[0]
		Expect(finding.Fingerprint).To(MatchRegexp(fingerprintPattern.String()))
		finding.Fingerprint = ""
		Expect(finding).To(Equal(doctor.Finding{
			RuleID: brokenReference, RuleVersion: 1, ID: brokenReference + ":AGENTS.md:3:18",
			Severity: doctor.SeverityMedium, Blocking: false, Confidence: doctor.ConfidenceMedium,
			Basis: doctor.BasisHeuristic, Path: "AGENTS.md",
			Range:       &doctor.Range{StartLine: 3, EndLine: 3, StartColumn: 18, EndColumn: 36},
			Subject:     doctor.RepositoryText{Text: "docs/gone.md#setup"},
			Evidence:    doctor.RepositoryText{Text: "[the guide](docs/gone.md#setup)"},
			Problem:     "This link names a path that does not exist in the repository, so an agent that follows it finds nothing.",
			Remediation: "Doctor cannot tell whether the target moved, was never added or is only an example. If it moved, correct the path, which is read from the folder of the file that holds the link; if it was never added, create it; if it is gone, remove the link; if it is an example, put it in a code span.",
		}))
	})

	It("places a frontmatter value and says what to do about it", func() {
		report := runOnce(doctor.Input{FS: agentsTree("---\nsee: \"docs/gone.md\"\n---\n", nil)})

		Expect(report.Findings).To(HaveLen(1))
		finding := report.Findings[0]
		Expect(finding.RuleID).To(Equal(brokenReference))
		Expect(finding.Range).To(Equal(&doctor.Range{StartLine: 2, EndLine: 2, StartColumn: 6, EndColumn: 20}))
		Expect(finding.Subject.Text).To(Equal("docs/gone.md"))
		Expect(finding.Evidence.Text).To(Equal("docs/gone.md"))
		Expect(finding.Problem).To(Equal("This frontmatter value names a path that does not exist in the repository, so an agent that follows it finds nothing."))
		Expect(finding.Remediation).To(Equal("Doctor cannot tell whether the target moved, was never added or is only an example. If it moved, correct the path, which is read from the folder of the file that holds the value; if it was never added, create it; if it is gone or only an example, remove the value."))
	})

	DescribeTable("tells a target that holds a backslash to use /, since a backslash is part of a name (AC-5.2)",
		func(content string, says bool) {
			found := findingsOf(runOnce(doctor.Input{FS: agentsTree(content, fstest.MapFS{"docs/a.md": file("")})}), brokenReference)

			Expect(found).To(HaveLen(1))
			Expect(strings.HasSuffix(found[0].Remediation, " A backslash in a target is part of a name, not a separator: write / between folders.")).To(Equal(says))
		},
		Entry("in a link", `[a](docs\a.md)`, true),
		Entry("in a frontmatter value", "---\nsee: docs\\a.md\n---\n", true),
		Entry("not one that only escapes the next character", `[a](docs/a\_b.md)`, false),
	)

	It("does not say so where the finding is at the file itself, though a link leads to it too", func() {
		tree := fstest.MapFS{"AGENTS.md": file("[a](gone.md)\n"), "CLAUDE.md": link("AGENTS.md")}

		found := findingsOf(runOnce(doctor.Input{FS: tree}), brokenReference)

		Expect(found).To(HaveLen(1))
		Expect(found[0].Path).To(Equal("AGENTS.md"))
		Expect(found[0].Remediation).NotTo(ContainSubstring("symbolic link"))
	})

	It("says that a file reached through a link has its targets read from where the link leads", func() {
		const clause = " This instruction file is reached through a symbolic link, so a relative path in it is read from the folder of the file the link leads to."
		tree := fstest.MapFS{"CLAUDE.md": link("docs/memory.md"), "docs/memory.md": file("[a](gone.md)\n"), "pkg/AGENTS.md": file("[a](gone.md)\n")}

		found := findingsOf(runOnce(doctor.Input{FS: tree}), brokenReference)

		Expect(found).To(HaveLen(2))
		Expect(found[0].Path).To(Equal("CLAUDE.md"))
		Expect(found[0].Remediation).To(HaveSuffix(clause))
		Expect(found[1].Remediation).NotTo(ContainSubstring("symbolic link"))
		Expect(found[0].Remediation).NotTo(ContainSubstring("memory.md"), "the real path is never emitted")
	})

	DescribeTable("each frontmatter key that names files, as a string and as a list",
		func(content string, subjects ...string) {
			Expect(brokenIn(agentsTree(content, fstest.MapFS{"docs/a.md": file("")}))).To(Equal(subjects))
		},
		Entry("see", "---\nsee: gone.md\n---\n", "gone.md"),
		Entry("references, a flow list", "---\nreferences: [docs/a.md, 'gone.md', docs/lost.md]\n---\n", "gone.md", "docs/lost.md"),
		Entry("requires, a block list", "---\nrequires:\n  - docs/a.md\n  - gone.md # why\n---\n", "gone.md"),
	)

	DescribeTable("a frontmatter value that reads as a path (panel round 18, Q2)",
		func(value string) {
			Expect(brokenIn(agentsTree("---\nrequires: '"+value+"'\n---\n", nil))).To(Equal([]string{value}))
		},
		Entry("with a slash and no extension", "docs/guide"),
		Entry("with an extension and no slash", "gone.md"),
		Entry("with a 10-character extension", "gone.properties"),
		Entry("with a digit in its extension", "gone.mp3"),
		Entry("a dot file", ".env"),
		Entry("with a letter only at the end of its extension", "gone.7z"),
		Entry("with a letter only at the start of its extension", "gone.m4"),
		Entry("a version below a folder", "docs/1.2"),
		Entry("an @ inside it", "docs/@acme.md"),
		Entry("an = in it", "a=b.md"),
		Entry("a name outside ASCII", "café.md"),
	)

	DescribeTable("a frontmatter value that does not, which may name a tool or a list",
		func(value string) {
			expectNoFindings(runOnce(doctor.Input{FS: agentsTree("---\nrequires: '"+value+"'\n---\n", nil)}))
		},
		Entry("a word", "bash"),
		Entry("a word that ends in a dot", "bash."),
		Entry("an extension longer than 10 characters", "gone.abcdefghijk"),
		Entry("an extension with a character that is no letter or digit", "gone.m-d"),
		Entry("a *", "docs/*.md"),
		Entry("a ?", "docs/a?.md"),
		Entry("a [", "docs/[ab].md"),
		Entry("a {", "docs/{a}.md"),
		Entry("a list in one string", "docs/a.md, docs/b.md"),
		Entry("a list with no space", "docs/a.md,docs/b.md"),
		Entry("a list split by spaces", "docs/a.md docs/b.md"),
		Entry("a tab", "docs/a.md\tdocs/b.md"),
		Entry("a no-break space", "docs/a.md\u00a0docs/b.md"),
		Entry("a tool with its version, whose extension holds no letter (panel round 19, Q9)", "python3.11"),
		Entry("a tool with the least version it needs", "node>=18.0"),
		Entry("a version", "v1.2.3"),
		Entry("a scoped package", "@acme/skill"),
		Entry("a scoped package's file", "@acme/skill.md"),
	)

	It("reads a link in the same forms, since a link's target is always a path", func() {
		Expect(brokenIn(agentsTree("[a](LICENSE) [b](docs/*.md)", nil))).To(Equal([]string{"LICENSE", "docs/*.md"}))
	})

	It("reads no see value of a file whose frontmatter does not parse, and still reads its links", func() {
		Expect(brokenIn(agentsTree("---\nsee: gone.md\napplyTo: *x\n---\n[a](lost.md)\n", nil))).To(Equal([]string{"lost.md"}))
	})

	DescribeTable("places a frontmatter value's end, quotes included",
		func(line string, column, end int) {
			found := findingsOf(runOnce(doctor.Input{FS: agentsTree("---\n"+line+"\n---\n", nil)}), brokenReference)

			Expect(found).To(HaveLen(1))
			Expect(found[0].Range).To(Equal(&doctor.Range{StartLine: 2, EndLine: 2, StartColumn: column, EndColumn: end}))
		},
		Entry("plain, before spaces", "see: gone.md  ", 6, 13),
		Entry("plain, before a comment", "see: gone.md # x", 6, 13),
		Entry("single-quoted, with a quote in it", "see: 'go''ne.md' # x", 6, 17),
		Entry("double-quoted, with an escape in it", `see: "gone\x2emd"`, 6, 18),
		Entry("a flow list's plain item", "see: [ gone.md , docs ]", 8, 15),
		Entry("a flow list's quoted item", `see: ["gone.md"]`, 7, 16),
	)

	It("leaves applyTo, whose values are globs, and every other key alone", func() {
		Expect(brokenIn(agentsTree("---\napplyTo: gone.md\ndescription: gone.md\n---\n", nil))).To(BeEmpty())
	})

	It("resolves a target from the folder of the file that holds it, not from the root", func() {
		tree := fstest.MapFS{
			"pkg/AGENTS.md": file("[a](docs/a.md) [b](../docs/a.md) [c](./x.md)\n"),
			"docs/a.md":     file(""), "pkg/x.md": file(""),
		}

		Expect(brokenIn(tree)).To(Equal([]string{"docs/a.md"}))
	})

	DescribeTable("a target that exists, whatever it is, gives no finding",
		func(content string, more fstest.MapFS) {
			report := runOnce(doctor.Input{FS: agentsTree(content, more)})

			expectNoFindings(report)
			Expect(report.Notices).To(Equal([]doctor.Notice{checkFailed("AGENTS.md")}))
		},
		Entry("a file", "[a](docs/a.md)", fstest.MapFS{"docs/a.md": file("")}),
		Entry("a folder", "[a](docs)", fstest.MapFS{"docs/a.md": file("")}),
		Entry("a folder written with a slash", "[a](docs/)", fstest.MapFS{"docs/a.md": file("")}),
		Entry("the file's own folder", "[a](.)", nil),
		Entry("a file through a link", "[a](latest/a.md)", fstest.MapFS{"latest": link("docs"), "docs/a.md": file("")}),
		Entry("a file in a folder the walk skips", "[a](testdata/a.md)", fstest.MapFS{"testdata/a.md": file("")}),
	)

	It("finds a link to a symbolic link that leads nowhere", func() {
		Expect(brokenIn(agentsTree("[a](a.md)", fstest.MapFS{"a.md": link("gone.md")}))).To(Equal([]string{"a.md"}))
	})

	It("places a link in frontmatter that comes before a value of a key it reads", func() {
		found := findingsOf(runOnce(doctor.Input{FS: agentsTree("---\nname: \"[a](gone.md)\"\nsee: lost.md\n---\n", nil)}), brokenReference)

		Expect(found).To(HaveLen(2))
		Expect(found[0].Range).To(Equal(&doctor.Range{StartLine: 2, EndLine: 2, StartColumn: 12, EndColumn: 19}))
		Expect(found[1].Range).To(Equal(&doctor.Range{StartLine: 3, EndLine: 3, StartColumn: 6, EndColumn: 13}))
	})

	It("gives two links to one missing file a finding each, with different ids and fingerprints (AC-2.1, AC-2.4)", func() {
		found := findingsOf(runOnce(doctor.Input{FS: agentsTree("[a](gone.md)\n[a](gone.md)\n", nil)}), brokenReference)

		Expect(found).To(HaveLen(2))
		Expect(found[0].ID).NotTo(Equal(found[1].ID))
		Expect(found[0].Fingerprint).NotTo(Equal(found[1].Fingerprint))
	})

	It("keeps a finding's fingerprint when its line moves (AC-2.4)", func() {
		before := findingsOf(runOnce(doctor.Input{FS: agentsTree("[a](gone.md)\n", nil)}), brokenReference)
		after := findingsOf(runOnce(doctor.Input{FS: agentsTree("New line\n\n[a](gone.md)\n", nil)}), brokenReference)

		Expect(before).To(HaveLen(1))
		Expect(after).To(HaveLen(1))
		Expect(after[0].Fingerprint).To(Equal(before[0].Fingerprint))
	})
})
