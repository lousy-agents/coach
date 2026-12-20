package conformance

import (
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// namedPipeInfo describes a named pipe, which git cannot hold and no case may contain.
type namedPipeInfo struct{}

func (namedPipeInfo) Name() string       { return "pipe" }
func (namedPipeInfo) Size() int64        { return 0 }
func (namedPipeInfo) Mode() fs.FileMode  { return fs.ModeNamedPipe | 0o644 }
func (namedPipeInfo) ModTime() time.Time { return time.Time{} }
func (namedPipeInfo) IsDir() bool        { return false }
func (namedPipeInfo) Sys() any           { return nil }

var _ = Describe("the conformance runner's edges", func() {
	var casesRoot string

	BeforeEach(func() {
		casesRoot = GinkgoT().TempDir()
	})

	When("a case folder entry has the right name but the wrong kind", func() {
		It("rejects repo as a file", func() {
			caseDir := plantCase(casesRoot, "repo-file", map[string]string{
				"case.json": oneFileCaseJSON, "repo": "not a folder\n", "expected.json": uncheckedTreeReport,
			})

			expectCaseRejected(caseDir, `case "repo-file" holds repo, which is not part of a case`)
		})

		It("rejects case.json as a symbolic link, which git would store as a link", func() {
			caseDir := plantCase(casesRoot, "spec-link", map[string]string{
				"repo/CLAUDE.md": "# Rules\n", "expected.json": uncheckedTreeReport,
			})
			elsewhere := filepath.Join(GinkgoT().TempDir(), "case.json")
			Expect(os.WriteFile(elsewhere, []byte(oneFileCaseJSON), 0o644)).To(Succeed())
			Expect(os.Symlink(elsewhere, filepath.Join(caseDir, "case.json"))).To(Succeed())

			expectCaseRejected(caseDir, `case "spec-link" holds case.json, which is not part of a case`)
		})

		It("rejects a case with no case.json", func() {
			caseDir := plantCase(casesRoot, "no-spec", map[string]string{
				"repo/CLAUDE.md": "# Rules\n", "expected.json": uncheckedTreeReport,
			})

			expectCaseRejected(caseDir, `case "no-spec" has no case.json`)
		})
	})

	When("a case's tree is not what git would hold", func() {
		It("rejects an empty repo/, naming empty_tree as the way to write an empty tree", func() {
			caseDir := plantCase(casesRoot, "empty-repo", map[string]string{
				"case.json": oneFileCaseJSON, "expected.json": uncheckedTreeReport,
			})
			Expect(os.Mkdir(filepath.Join(caseDir, "repo"), 0o755)).To(Succeed())

			expectCaseRejected(caseDir, "repo/ is an empty folder, which git does not keep")
		})

		It("rejects an entry that is neither a regular file, a folder nor a link", func() {
			tree := caseTree{files: map[string][]byte{}, folders: map[string]bool{}}

			err := tree.add("unused", "pipe", repoFolder, fs.FileInfoToDirEntry(namedPipeInfo{}))

			Expect(err).To(MatchError("repo/pipe is not a regular file"))
		})

		It("rejects empty_tree together with links", func() {
			caseDir := plantCase(casesRoot, "empty-with-links", map[string]string{
				"case.json":     `{"description": "x", "min_spec_version": "0.1.0", "empty_tree": true, "requires": ["symlinks"], "links": [{"path": "A.md", "target": "B.md"}]}`,
				"expected.json": emptyTreeReport,
			})

			expectCaseRejected(caseDir, `case "empty-with-links" sets empty_tree but declares links`)
		})
	})

	When("the cases folder holds something other than case folders", func() {
		It("refuses to list it, so a stray file is noticed rather than skipped", func() {
			plantCase(casesRoot, "one-file", map[string]string{"case.json": oneFileCaseJSON})
			Expect(os.WriteFile(filepath.Join(casesRoot, "notes.md"), []byte("x\n"), 0o644)).To(Succeed())

			_, err := caseNames(casesRoot)

			Expect(err).To(MatchError(ContainSubstring("holds notes.md, which is not a case folder")))
		})

		It("reports the run not conformant when the cases folder cannot be listed", func() {
			Expect(nonConformance(filepath.Join(casesRoot, "missing"), false)).To(ConsistOf(ContainSubstring("missing")))
		})
	})

	When("a case's osfs stage cannot be staged", func() {
		It("fails the case, naming the stage", func() {
			caseDir := plantCase(casesRoot, "linked", map[string]string{
				"case.json":      linkCaseJSON(`[{"path": "AGENTS.md", "target": "CLAUDE.md"}]`),
				"repo/CLAUDE.md": "# Rules\n", "expected.json": uncheckedTreeReport,
			})
			notAFolder := filepath.Join(GinkgoT().TempDir(), "file")
			Expect(os.WriteFile(notAFolder, nil, 0o644)).To(Succeed())
			options := runnerOptions{linksSupported: true, tempDir: func() string { return notAFolder }}

			result := runCase(caseDir, options)

			Expect(result.failures).To(ConsistOf(HavePrefix(`case "linked" (osfs): staging failed:`)))
			Expect(result.stagesRun).To(Equal([]string{stageNameMapFS, stageNameOSFS}))
		})
	})

	When("it compares the library's spec_version with a case's minimum", func() {
		DescribeTable("passes a library at or after the minimum and fails one before it",
			func(minimumText, reported, wantError string) {
				minimum, err := parseSpecVersion(minimumText)
				Expect(err).NotTo(HaveOccurred())
				loaded := loadedCase{name: "versioned", minSpecVersion: minimum}
				loaded.spec.MinSpecVersion = minimumText

				err = checkSpecVersion(loaded, reported)

				if wantError == "" {
					Expect(err).NotTo(HaveOccurred())
				} else {
					Expect(err).To(MatchError(wantError))
				}
			},
			Entry("the same version", "0.2.0", "0.2.0", ""),
			Entry("a later patch", "0.2.0", "0.2.1", ""),
			Entry("a later major", "0.2.0", "1.0.0", ""),
			Entry("an earlier patch only", "0.2.1", "0.2.0", `case "versioned" needs spec_version 0.2.1 or later, and the library reports 0.2.0`),
			Entry("an earlier minor", "0.2.0", "0.1.9", `case "versioned" needs spec_version 0.2.0 or later, and the library reports 0.1.9`),
			Entry("an earlier major", "1.0.0", "0.9.9", `case "versioned" needs spec_version 1.0.0 or later, and the library reports 0.9.9`),
			Entry("a version that only sorts before as text", "0.2.0", "0.10.0", ""),
			Entry("a reported version that is not a version", "0.2.0", "0.2", `case "versioned": the library reports spec_version "0.2", which is not a version`),
		)
	})

	When("it encodes a report", func() {
		It("writes <, > and & as they are, so repository text in expected.json reads as written", func() {
			report := doctor.Report{Notices: []doctor.Notice{{Path: "a<b>&c.md"}}}

			encoded, err := encodeReport(report)

			Expect(err).NotTo(HaveOccurred())
			Expect(string(encoded)).To(ContainSubstring(`"path": "a<b>&c.md"`))
			Expect(string(encoded)).To(HaveSuffix("}\n"))
		})
	})

	When("it writes a proposal", func() {
		It("writes the osfs stage's report beside report.json only when it differs", func() {
			scratch := GinkgoT().TempDir()
			root, err := os.OpenRoot(scratch)
			Expect(err).NotTo(HaveOccurred())
			DeferCleanup(root.Close)

			Expect(writeProposal(root, "differing", map[string][]byte{stageNameMapFS: []byte("a\n"), stageNameOSFS: []byte("b\n")})).To(Succeed())
			Expect(writeProposal(root, "same", map[string][]byte{stageNameMapFS: []byte("a\n"), stageNameOSFS: []byte("a\n")})).To(Succeed())

			Expect(os.ReadFile(filepath.Join(scratch, "differing", "report.json"))).To(Equal([]byte("a\n")))
			Expect(os.ReadFile(filepath.Join(scratch, "differing", "report-osfs.json"))).To(Equal([]byte("b\n")))
			Expect(filepath.Join(scratch, "same", "report-osfs.json")).NotTo(BeAnExistingFile())
		})
	})
})
