package doctor_test

import (
	"context"
	"encoding/json"
	"io/fs"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// expectNoCanaryIn runs fsys whole, limited to its files, and below pending edits, and checks that neither a report's JSON
// nor the text of Run's error holds the canary.
func expectNoCanaryIn(fsys fs.FS, limits doctor.Limits) {
	GinkgoHelper()
	files := append([]string{"CLAUDE.md", "deep/gone.md"}, runForCanary(doctor.Input{FS: fsys, ListFiles: true, Limits: limits}).Facts.Files...)
	runForCanary(doctor.Input{FS: fsys, ListFiles: true, Limits: limits, Paths: files})
	pending := overlay(fsys, map[string][]byte{"deep/new.md": []byte("@../CLAUDE.md\n")}, []string{"AGENTS.md"})
	runForCanary(doctor.Input{FS: pending, ListFiles: true, Limits: limits})
	runForCanary(doctor.Input{FS: pending, ListFiles: true, Limits: limits, Paths: files})
}

func runForCanary(in doctor.Input) doctor.Report {
	GinkgoHelper()
	report, err := doctor.Run(context.Background(), in)

	body, marshalErr := json.Marshal(report)
	Expect(marshalErr).NotTo(HaveOccurred())
	Expect(string(body)).NotTo(ContainSubstring(canary))
	if err != nil {
		Expect(err.Error()).NotTo(ContainSubstring(canary))
	}
	return report
}

// expectNoCanary runs tree through the canary FS, failing the listing of the folders failing names, and checks that
// nothing the FS handed out reaches the report or Run's error.
func expectNoCanary(tree fstest.MapFS, failing map[string]bool, limits doctor.Limits) {
	expectNoCanaryIn(canaryFS{base: tree, failing: failing}, limits)
}

var _ = Describe("No host data an FS hands out reaches a report or Run's error (consensus panel Q18b)", func() {
	DescribeTable("over a tree whose errors, file information and link texts all hold a canary",
		func(base func() fs.ReadLinkFS) {
			fsys := canaryFS{base: base(), failing: canaryFailing}

			report, err := doctor.Run(context.Background(), doctor.Input{FS: fsys, ListFiles: true})

			Expect(err).NotTo(HaveOccurred())
			Expect(report.Facts.AgentFiles).To(ContainElement("CLAUDE.md"))
			expectNoCanaryIn(fsys, doctor.Limits{})
		},
		Entry("a MapFS", func() fs.ReadLinkFS { return canaryTree() }),
		Entry("an os.DirFS", func() fs.ReadLinkFS { return canaryOnDisk(canaryTree()) }),
	)

	DescribeTable("over agent files that exercise the text and frontmatter checks, with read errors that hold the canary (Task 6)",
		func(base func() fs.ReadLinkFS) {
			fsys := canaryFS{base: base(), failing: map[string]bool{"read:GEMINI.md": true}}

			report, err := doctor.Run(context.Background(), doctor.Input{FS: fsys, ListFiles: true, Limits: doctor.Limits{MaxFileBytes: 256}})

			Expect(err).NotTo(HaveOccurred())
			Expect(report.Facts.ApplyTo).To(HaveLen(2))
			Expect(report.Notices).To(ContainElements(
				HaveField("Code", doctor.NoticeInvalidUTF8), HaveField("Code", doctor.NoticeFrontmatterUnparsed),
				HaveField("Code", doctor.NoticeUnreadableFile), HaveField("Code", doctor.NoticeLimitReached)))
			expectNoCanaryIn(fsys, doctor.Limits{MaxFileBytes: 256})
		},
		Entry("a MapFS", func() fs.ReadLinkFS { return canaryTextTree() }),
		Entry("an os.DirFS", func() fs.ReadLinkFS { return canaryOnDisk(canaryTextTree()) }),
	)

	DescribeTable("over Claude imports whose targets fail, dangle or leave the root through link texts and errors that hold the canary (Task 7)",
		func(base func() fs.ReadLinkFS) {
			fsys := canaryFS{base: base(), failing: map[string]bool{"open:locked.md": true, "lstat:deep": true}}

			report, err := doctor.Run(context.Background(), doctor.Input{FS: fsys, ListFiles: true, Limits: doctor.Limits{MaxFileBytes: 256}})

			Expect(err).NotTo(HaveOccurred())
			Expect(report.Findings).To(ContainElements(
				HaveField("RuleID", "doctor/external-claude-import"), HaveField("RuleID", "doctor/malformed-claude-import"),
				HaveField("RuleID", "doctor/unread-claude-import"), HaveField("RuleID", "doctor/too-deep-claude-import")))
			expectNoCanaryIn(fsys, doctor.Limits{MaxFileBytes: 256})
		},
		Entry("a MapFS", func() fs.ReadLinkFS { return canaryImportTree() }),
		Entry("an os.DirFS", func() fs.ReadLinkFS { return canaryOnDisk(canaryImportTree()) }),
	)

	DescribeTable("over links whose targets, .gitmodules and .gitignore files fail through link texts and errors that hold the canary (Task 10)",
		func(base func() fs.ReadLinkFS) {
			fsys := canaryFS{base: base(), failing: map[string]bool{"lstat:docs/locked.md": true, "open:other/.gitignore": true}}

			report, err := doctor.Run(context.Background(), doctor.Input{FS: fsys, ListFiles: true})

			Expect(err).NotTo(HaveOccurred())
			Expect(subjectsOf(report, brokenReference)).To(Equal([]string{"gone.md", "dangling.md", "lost.md"}))
			Expect(report.Notices).To(ContainElements(HaveField("Path", "docs/locked.md"), HaveField("Path", "other/.gitignore")))
			expectNoCanaryIn(fsys, doctor.Limits{})
			fsys.failing["open:.gitmodules"] = true
			expectNoCanaryIn(fsys, doctor.Limits{})
		},
		Entry("a MapFS", func() fs.ReadLinkFS { return canaryReferenceTree() }),
		Entry("an os.DirFS", func() fs.ReadLinkFS { return canaryOnDisk(canaryReferenceTree()) }),
	)

	When("a listing entry later answers a name that holds the canary (review round 7, R7-M1)", func() {
		It("keeps the name it checked", func() {
			fsys := flippingNameFS{
				ReadLinkFS: canaryFS{base: canaryTree(), failing: canaryFailing},
				at:         "target.md", later: "../../home/" + canary + "/AGENTS.md",
			}

			expectNoCanaryIn(fsys, doctor.Limits{})
		})
	})

	When("the caller's ignore matcher panics with a value that holds the canary", func() {
		It("returns ErrInvalidInput with a constant reason and no panic value", func() {
			_, err := doctor.Run(context.Background(), doctor.Input{FS: canaryTree(), Ignore: doctor.IgnoreInput{Matcher: panickingMatcher{}}})

			Expect(err).To(MatchError(doctor.ErrInvalidInput))
			Expect(err.Error()).NotTo(ContainSubstring(canary))
		})
	})

	When("the FS panics with a value that holds the canary", func() {
		It("returns ErrInvalidInput with a constant reason and no panic value", func() {
			_, err := doctor.Run(context.Background(), doctor.Input{FS: panickingCanaryFS{ReadLinkFS: canaryTree()}})

			Expect(err).To(MatchError(doctor.ErrInvalidInput))
			Expect(err.Error()).To(Equal("doctor: invalid input: FS panicked"))
		})
	})
})
