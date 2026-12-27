package conformance

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func expectCaseRejected(caseDir, reason string) {
	result := runCase(caseDir, plantedOptions())

	Expect(result.failures).To(ContainElement(ContainSubstring(reason)))
}

func expectCasePasses(caseDir string, stages ...string) {
	result := runCase(caseDir, plantedOptions())

	Expect(result.failures).To(BeEmpty())
	Expect(result.stagesRun).To(Equal(stages))
}

var _ = Describe("the conformance runner", func() {
	var casesRoot string

	BeforeEach(func() {
		casesRoot = GinkgoT().TempDir()
	})

	When("a case's expected.json matches the report byte for byte", func() {
		It("passes the case in the fstest.MapFS stage", func() {
			caseDir := plantCase(casesRoot, "one-file", map[string]string{
				"case.json": oneFileCaseJSON, "repo/CLAUDE.md": "# Rules\n", "expected.json": memoryTreeReport,
			})

			expectCasePasses(caseDir, stageNameMapFS)
		})

		It("passes an empty-tree case, which has no repo/ because git keeps no empty folder", func() {
			caseDir := plantCase(casesRoot, "empty", map[string]string{
				"case.json": emptyTreeCaseJSON, "expected.json": emptyTreeReport,
			})

			expectCasePasses(caseDir, stageNameMapFS)
		})
	})

	When("a case's expected.json is deliberately wrong", func() {
		It("fails, naming the case and each differing location as an RFC 6901 pointer", func() {
			wrong := strings.Replace(memoryTreeReport, `"complete": true`, `"complete": false`, 1)
			wrong = strings.Replace(wrong, `"max_depth": 10`, `"max_depth": 11`, 1)
			caseDir := plantCase(casesRoot, "wrong-expected", map[string]string{
				"case.json": oneFileCaseJSON, "repo/CLAUDE.md": "# Rules\n", "expected.json": wrong,
			})

			result := runCase(caseDir, plantedOptions())

			Expect(result.failures).To(HaveLen(1))
			Expect(result.failures[0]).To(HavePrefix(`case "wrong-expected" (fstest.MapFS): the report differs from expected.json`))
			Expect(result.failures[0]).To(ContainSubstring(`at "/inputs/limits/max_depth": expected 11, got 10`))
			Expect(result.failures[0]).To(ContainSubstring(`at "/complete": expected false, got true`))
		})

		It("names a member expected.json has and the report lacks, and one the report has and expected.json lacks", func() {
			wrong := strings.Replace(memoryTreeReport, `"overlay": false`, `"overlay": false,
    "extra/field~x": 1`, 1)
			wrong = strings.Replace(wrong, `"findings": [],`, ``, 1)
			caseDir := plantCase(casesRoot, "member-diff", map[string]string{
				"case.json": oneFileCaseJSON, "repo/CLAUDE.md": "# Rules\n", "expected.json": wrong,
			})

			result := runCase(caseDir, plantedOptions())

			Expect(result.failures).To(HaveLen(1))
			Expect(result.failures[0]).To(ContainSubstring(`at "/findings": expected nothing, got []`))
			Expect(result.failures[0]).To(ContainSubstring(`at "/inputs/extra~1field~0x": expected 1, got nothing`))
		})

		It("names an array element one side has and the other lacks", func() {
			wrong := strings.Replace(memoryTreeReport, `"findings": [],`, `"findings": [
    null
  ],`, 1)
			caseDir := plantCase(casesRoot, "array-diff", map[string]string{
				"case.json": oneFileCaseJSON, "repo/CLAUDE.md": "# Rules\n", "expected.json": wrong,
			})

			result := runCase(caseDir, plantedOptions())

			Expect(result.failures).To(ConsistOf(ContainSubstring(`at "/findings/0": expected null, got nothing`)))
		})

		It("fails when only the bytes differ, because nothing is normalized", func() {
			caseDir := plantCase(casesRoot, "formatting", map[string]string{
				"case.json": oneFileCaseJSON, "repo/CLAUDE.md": "# Rules\n",
				"expected.json": strings.TrimSuffix(memoryTreeReport, "\n"),
			})

			result := runCase(caseDir, plantedOptions())

			Expect(result.failures).To(ConsistOf(ContainSubstring(`at "": the same JSON value, written with different bytes`)))
		})

		It("fails when expected.json is not JSON", func() {
			caseDir := plantCase(casesRoot, "not-json", map[string]string{
				"case.json": oneFileCaseJSON, "repo/CLAUDE.md": "# Rules\n", "expected.json": "{",
			})

			expectCaseRejected(caseDir, "expected.json is not valid JSON")
		})
	})

	When("a case has no expected.json", func() {
		It("fails, because only a reviewed expected report can pass a case", func() {
			caseDir := plantCase(casesRoot, "no-expected", map[string]string{
				"case.json": oneFileCaseJSON, "repo/CLAUDE.md": "# Rules\n",
			})

			expectCaseRejected(caseDir, `case "no-expected" has no expected.json`)
		})
	})

	When("case.json is malformed", func() {
		DescribeTable("rejects the case, naming what is wrong",
			func(caseJSON, reason string) {
				caseDir := plantCase(casesRoot, "bad-case", map[string]string{
					"case.json": caseJSON, "repo/CLAUDE.md": "# Rules\n", "expected.json": memoryTreeReport,
				})

				expectCaseRejected(caseDir, reason)
			},
			Entry("an unknown field", `{"description": "x", "min_spec_version": "0.1.0", "overlay": {}}`, `unknown field "overlay"`),
			Entry("an unknown field inside the limits", `{"description": "x", "min_spec_version": "0.1.0", "input": {"limits": {"depth": 1}}}`, `unknown field "depth"`),
			Entry("trailing data", `{"description": "x", "min_spec_version": "0.1.0"} {}`, "case.json holds more than one JSON value"),
			Entry("no description", `{"min_spec_version": "0.1.0"}`, "case.json has no description"),
			Entry("bytes that are not UTF-8", "{\"description\": \"x\xff\", \"min_spec_version\": \"0.1.0\"}", "case.json is not valid UTF-8; declare bytes that are not UTF-8 with content_base64"),
			Entry("an escape that is half of a surrogate pair", `{"description": "x\udc80", "min_spec_version": "0.1.0"}`, `case.json holds a \u escape that is not a whole character`),
			Entry("such an escape beside an escaped backslash that only reads like the replacement character", `{"description": "see \\ufffd", "min_spec_version": "0.1.0", "files": [{"path": "a.md", "content": "\udc80"}]}`, `case.json holds a \u escape that is not a whole character`),
			Entry("a high surrogate escape followed by something other than a low one", `{"description": "x\ud83dx", "min_spec_version": "0.1.0"}`, `case.json holds a \u escape that is not a whole character`),
			Entry("a high surrogate escape followed by an escape above the surrogates", `{"description": "x\ud83d\ue000", "min_spec_version": "0.1.0"}`, `case.json holds a \u escape that is not a whole character`),
			Entry("two high surrogate escapes in a row", `{"description": "x\ud83d\ud83d", "min_spec_version": "0.1.0"}`, `case.json holds a \u escape that is not a whole character`),
			Entry("such an escape in a declared file's content", `{"description": "x", "min_spec_version": "0.1.0", "files": [{"path": "a.md", "content": "\ud800"}]}`, `case.json holds a \u escape that is not a whole character`),
			Entry("no min_spec_version", `{"description": "x"}`, `case.json's min_spec_version "" is not a version`),
			Entry("a min_spec_version that is not MAJOR.MINOR.PATCH", `{"description": "x", "min_spec_version": "v0.1"}`, `case.json's min_spec_version "v0.1" is not a version`),
			Entry("an unknown capability", `{"description": "x", "min_spec_version": "0.1.0", "requires": ["case_insensitive"]}`, `requires unknown capability "case_insensitive"`),
			Entry("a capability listed twice", `{"description": "x", "min_spec_version": "0.1.0", "requires": ["symlinks", "symlinks"], "links": [{"path": "A.md", "target": "CLAUDE.md"}]}`, `requires "symlinks" twice`),
			Entry("links without the symlinks capability", `{"description": "x", "min_spec_version": "0.1.0", "links": [{"path": "A.md", "target": "CLAUDE.md"}]}`, `declares links but does not require "symlinks"`),
			Entry("the symlinks capability without links", `{"description": "x", "min_spec_version": "0.1.0", "requires": ["symlinks"]}`, `requires "symlinks" but declares no links`),
			Entry("empty_tree with a repo/", `{"description": "x", "min_spec_version": "0.1.0", "empty_tree": true}`, "sets empty_tree but has a repo/ folder"),
		)
	})

	When("case.json holds whole characters written as escapes", func() {
		It("accepts a surrogate pair and an escaped backslash before text that reads like an escape", func() {
			caseDir := plantCase(casesRoot, "escapes", map[string]string{
				"case.json":      `{"description": "\ud83d\ude00 and \\udc80", "min_spec_version": "0.1.0"}`,
				"repo/CLAUDE.md": "# Rules\n", "expected.json": memoryTreeReport,
			})

			expectCasePasses(caseDir, stageNameMapFS)
		})
	})

	When("case.json holds the replacement character itself", func() {
		It("accepts it, because the author wrote that character", func() {
			caseDir := plantCase(casesRoot, "replacement", map[string]string{
				"case.json":      `{"description": "x \ufffd and ` + "\uFFFD" + `", "min_spec_version": "0.1.0"}`,
				"repo/CLAUDE.md": "# Rules\n", "expected.json": memoryTreeReport,
			})

			expectCasePasses(caseDir, stageNameMapFS)
		})
	})

	When("the library's spec_version is older than the case's min_spec_version", func() {
		It("fails, naming both versions, rather than reporting a diff", func() {
			caseDir := plantCase(casesRoot, "future", map[string]string{
				"case.json":      `{"description": "x", "min_spec_version": "0.19.0"}`,
				"repo/CLAUDE.md": "# Rules\n", "expected.json": memoryTreeReport,
			})

			expectCaseRejected(caseDir, `case "future" needs spec_version 0.19.0 or later, and the library reports 0.18.0`)
		})
	})

	DescribeTable("fails a case whose paths or edits the library refuses, rather than run it without them",
		func(input, reason string) {
			caseDir := plantCase(casesRoot, "refused", map[string]string{
				"case.json":      `{"description": "x", "min_spec_version": "0.1.0", "input": ` + input + `}`,
				"repo/CLAUDE.md": "# Rules\n", "expected.json": memoryTreeReport,
			})

			expectCaseRejected(caseDir, reason)
		},
		Entry("no path at all", `{"paths": []}`, "doctor.Run failed: doctor: invalid input"),
		Entry("an edit outside the tree", `{"overlay": {"deleted": ["../x"]}}`, "doctor.Overlay failed: doctor: invalid input"),
		Entry("a misspelt edit", `{"overlay": {"delete": ["x"]}}`, `unknown field "delete"`),
	)

	When("the library refuses the case's input", func() {
		It("fails, naming the stage and the error", func() {
			caseDir := plantCase(casesRoot, "negative-limit", map[string]string{
				"case.json":      `{"description": "x", "min_spec_version": "0.1.0", "input": {"limits": {"max_depth": -1}}}`,
				"repo/CLAUDE.md": "# Rules\n", "expected.json": memoryTreeReport,
			})

			expectCaseRejected(caseDir, `case "negative-limit" (fstest.MapFS): doctor.Run failed: doctor: invalid input: a limit is negative`)
		})
	})

	When("a case passes limits in its input", func() {
		It("passes them to the run", func() {
			caseDir := plantCase(casesRoot, "limits", map[string]string{
				"case.json":      `{"description": "x", "min_spec_version": "0.1.0", "input": {"limits": {"max_edges": 3}}}`,
				"repo/CLAUDE.md": "# Rules\n",
				"expected.json":  strings.Replace(memoryTreeReport, `"max_edges": 1000`, `"max_edges": 3`, 1),
			})

			expectCasePasses(caseDir, stageNameMapFS)
		})
	})

	When("a case asks for the list of files", func() {
		It("passes list_files to the run, so the report lists every admitted file", func() {
			caseDir := plantCase(casesRoot, "listed", map[string]string{
				"case.json":      `{"description": "x", "min_spec_version": "0.4.0", "input": {"list_files": true}}`,
				"repo/CLAUDE.md": "# Rules\n",
				"expected.json": strings.Replace(memoryTreeReport, `"file_count": 1`, `"file_count": 1,
    "files": [
      "CLAUDE.md"
    ]`, 1),
			})

			expectCasePasses(caseDir, stageNameMapFS)
		})
	})

	When("a case hides link facts", func() {
		It("hands each stage an FS without fs.ReadLinkFS, as a file system without symbolic links is (AC-3.4)", func() {
			caseDir := plantCase(casesRoot, "linkless", map[string]string{
				"case.json":      `{"description": "x", "min_spec_version": "0.4.0", "hide_link_facts": true}`,
				"repo/CLAUDE.md": "# Rules\n",
				"expected.json":  strings.Replace(memoryTreeReport, `"link_facts": true`, `"link_facts": false`, 1),
			})

			expectCasePasses(caseDir, stageNameMapFS)
		})

		It("still checks every declared link in a stage before hiding its link facts", func() {
			caseDir := plantCase(casesRoot, "linkless-links", map[string]string{
				"case.json": `{"description": "x", "min_spec_version": "0.4.0", "hide_link_facts": true,
  "requires": ["symlinks"], "links": [{"path": "AGENTS.md", "target": "CLAUDE.md"}]}`,
				"repo/CLAUDE.md": "# Rules\n",
				"expected.json": strings.Replace(walkedTreeReport([]string{"CLAUDE.md"}, doctor.Notice{
					Code: doctor.NoticeSymlinkUnresolved, Path: "AGENTS.md", Incomplete: true,
					Detail: doctor.NoticeDetail{Reason: doctor.ReasonNoLinkFacts},
				}), `"link_facts": true`, `"link_facts": false`, 1),
			})

			expectCasePasses(caseDir, stageNameMapFS, stageNameOSFS)
		})
	})

	When("a case's folder or tree is not what the layout allows", func() {
		It("rejects a case folder name outside lower-case letters, digits and hyphens", func() {
			caseDir := plantCase(casesRoot, "Bad_Name", map[string]string{
				"case.json": oneFileCaseJSON, "repo/CLAUDE.md": "# Rules\n", "expected.json": memoryTreeReport,
			})

			expectCaseRejected(caseDir, `case folder "Bad_Name" must be named with lower-case letters, digits and hyphens`)
		})

		It("rejects a stray file in the case folder, so a proposed report can never sit beside expected.json", func() {
			caseDir := plantCase(casesRoot, "stray", map[string]string{
				"case.json": oneFileCaseJSON, "repo/CLAUDE.md": "# Rules\n", "expected.json": memoryTreeReport,
				"report.json": memoryTreeReport,
			})

			expectCaseRejected(caseDir, `case "stray" holds report.json, which is not part of a case`)
		})

		It("rejects a case with neither repo/ nor empty_tree", func() {
			caseDir := plantCase(casesRoot, "no-repo", map[string]string{
				"case.json": oneFileCaseJSON, "expected.json": memoryTreeReport,
			})

			expectCaseRejected(caseDir, `case "no-repo" has no repo/ folder; set empty_tree for an empty tree`)
		})

		It("rejects a committed symbolic link, which Go module zips and npm pack drop", func() {
			caseDir := plantCase(casesRoot, "committed-link", map[string]string{
				"case.json": oneFileCaseJSON, "repo/CLAUDE.md": "# Rules\n", "expected.json": memoryTreeReport,
			})
			Expect(os.Symlink("CLAUDE.md", filepath.Join(caseDir, "repo", "AGENTS.md"))).To(Succeed())

			expectCaseRejected(caseDir, "repo/AGENTS.md is a symbolic link; declare it in case.json's links instead")
		})

		It("rejects an empty folder, which git would not keep", func() {
			caseDir := plantCase(casesRoot, "empty-folder", map[string]string{
				"case.json": oneFileCaseJSON, "repo/CLAUDE.md": "# Rules\n", "expected.json": memoryTreeReport,
			})
			Expect(os.Mkdir(filepath.Join(caseDir, "repo", "docs"), 0o755)).To(Succeed())

			expectCaseRejected(caseDir, "repo/docs is an empty folder, which git does not keep")
		})
	})

	When("a case declares links", func() {
		It("runs it in both stages, fstest.MapFS and a real folder opened with osfs", func() {
			caseDir := plantCase(casesRoot, "linked", map[string]string{
				"case.json":      linkCaseJSON(`[{"path": "AGENTS.md", "target": "CLAUDE.md"}]`),
				"repo/CLAUDE.md": "# Rules\n", "expected.json": linkedTreeReport,
			})

			expectCasePasses(caseDir, stageNameMapFS, stageNameOSFS)
		})

		DescribeTable("rejects a link it cannot stage safely",
			func(links, reason string) {
				caseDir := plantCase(casesRoot, "bad-link", map[string]string{
					"case.json": linkCaseJSON(links), "repo/CLAUDE.md": "# Rules\n", "repo/docs/a.md": "a\n",
					"expected.json": memoryTreeReport,
				})

				expectCaseRejected(caseDir, reason)
			},
			Entry("a target outside repo/", `[{"path": "A.md", "target": "../secret.md"}]`, `link "A.md" leads to "../secret.md", outside repo/`),
			Entry("a target outside the case", `[{"path": "docs/B.md", "target": "../../../x"}]`, `link "docs/B.md" leads to "../../../x", outside repo/`),
			Entry("a target into outside/ in a case that is not an outside-root case", `[{"path": "A.md", "target": "../outside/shared.md"}]`, `link "A.md" leads to "../outside/shared.md", outside repo/`),
			Entry("an absolute target", `[{"path": "A.md", "target": "/etc/passwd"}]`, `link "A.md" has an absolute target, which differs on every machine`),
			Entry("an empty target", `[{"path": "A.md", "target": ""}]`, `link "A.md" has an empty target`),
			Entry("a target that passes through another link", `[{"path": "L", "target": "."}, {"path": "M", "target": "L/.."}]`, `link "M" leads through link "L"`),
			Entry("a path that is not a valid fs.FS name", `[{"path": "./A.md", "target": "CLAUDE.md"}]`, `link path "./A.md" is not a valid repo-relative path`),
			Entry("the root as its path", `[{"path": ".", "target": "CLAUDE.md"}]`, `link path "." is not a valid repo-relative path`),
			Entry("a path a file already has", `[{"path": "CLAUDE.md", "target": "docs/a.md"}]`, `link "CLAUDE.md" collides with a file or folder in repo/`),
			Entry("a path a folder already has", `[{"path": "docs", "target": "CLAUDE.md"}]`, `link "docs" collides with a file or folder in repo/`),
			Entry("a path below a file", `[{"path": "CLAUDE.md/x", "target": "docs/a.md"}]`, `link "CLAUDE.md/x" is below a file or another link`),
			Entry("a path below another link", `[{"path": "L", "target": "docs"}, {"path": "L/x", "target": "../CLAUDE.md"}]`, `link "L/x" is below a file or another link`),
			Entry("a target that leaves repo/ and comes back by its folder name", `[{"path": "A.md", "target": "../repo/CLAUDE.md"}]`, `link "A.md" leads to "../repo/CLAUDE.md", outside repo/`),
			Entry("a target that is repo/ reached from outside it", `[{"path": "A.md", "target": "../repo"}]`, `link "A.md" leads to "../repo", outside repo/`),
			Entry("a target that leaves repo/ from a folder below it and comes back", `[{"path": "docs/B.md", "target": "../../repo/CLAUDE.md"}]`, `link "docs/B.md" leads to "../../repo/CLAUDE.md", outside repo/`),
			Entry("a target that steps back out of a folder the case does not have", `[{"path": "A.md", "target": "x/../CLAUDE.md"}]`, `link "A.md" steps back out of "x", which is not a folder in the case`),
			Entry("a target that steps back out of a file", `[{"path": "A.md", "target": "CLAUDE.md/../docs/a.md"}]`, `link "A.md" steps back out of "CLAUDE.md", which is not a folder in the case`),
			Entry("a target with an empty segment", `[{"path": "A.md", "target": "docs//a.md"}]`, `link "A.md" has an empty segment in its target`),
			Entry("a path declared twice", `[{"path": "A.md", "target": "CLAUDE.md"}, {"path": "A.md", "target": "docs/a.md"}]`, `link "A.md" is declared twice`),
		)
	})

	When("a declared link's target stays inside repo/", func() {
		DescribeTable("accepts it and runs the case in both stages",
			func(links, expected string) {
				caseDir := plantCase(casesRoot, "good-link", map[string]string{
					"case.json": linkCaseJSON(links), "repo/CLAUDE.md": "# Rules\n", "repo/docs/a.md": "a\n",
					"expected.json": expected,
				})

				expectCasePasses(caseDir, stageNameMapFS, stageNameOSFS)
			},
			Entry("one that steps out of a folder the case has", `[{"path": "A.md", "target": "docs/../CLAUDE.md"}]`,
				walkedTreeReport([]string{"A.md", "CLAUDE.md", "docs/a.md"})),
			Entry("one from a folder only the link's own path makes", `[{"path": "new/A.md", "target": "../CLAUDE.md"}]`,
				walkedTreeReport([]string{"CLAUDE.md", "docs/a.md", "new/A.md"})),
			Entry("one that names a folder", `[{"path": "A", "target": "docs"}]`,
				walkedTreeReport([]string{"A/a.md", "CLAUDE.md", "docs/a.md"})),
			Entry("one to a missing file, which a case may test", `[{"path": "A.md", "target": "missing.md"}]`,
				walkedTreeReport([]string{"CLAUDE.md", "docs/a.md"}, doctor.Notice{
					Code: doctor.NoticeSymlinkDangling, Path: "A.md",
					Detail: doctor.NoticeDetail{Reason: doctor.ReasonNotExist},
				})),
		)
	})

	When("a case is an outside-root case", func() {
		It("stages outside/ as a sibling of the scan root and passes", func() {
			caseDir := plantCase(casesRoot, "outside", map[string]string{
				"case.json":         outsideRootCaseJSON(`[{"path": "shared.md", "target": "../outside/shared.md"}]`),
				"repo/CLAUDE.md":    "# Rules\n",
				"outside/shared.md": "shared\n",
				"expected.json":     walkedTreeReport([]string{"CLAUDE.md"}, outsideAt("shared.md")),
			})

			expectCasePasses(caseDir, stageNameMapFS, stageNameOSFS)
		})

		It("rejects a target that leaves outside/ as well as repo/", func() {
			caseDir := plantCase(casesRoot, "outside-escape", map[string]string{
				"case.json":         outsideRootCaseJSON(`[{"path": "shared.md", "target": "../elsewhere.md"}]`),
				"repo/CLAUDE.md":    "# Rules\n",
				"outside/shared.md": "shared\n",
				"expected.json":     memoryTreeReport,
			})

			expectCaseRejected(caseDir, `link "shared.md" leads to "../elsewhere.md", outside repo/ and outside/`)
		})

		DescribeTable("rejects a target that leaves outside/ again",
			func(target string) {
				caseDir := plantCase(casesRoot, "outside-leave", map[string]string{
					"case.json":         outsideRootCaseJSON(`[{"path": "shared.md", "target": "../outside/shared.md"}, {"path": "B.md", "target": "` + target + `"}]`),
					"repo/CLAUDE.md":    "# Rules\n",
					"outside/shared.md": "shared\n",
					"expected.json":     memoryTreeReport,
				})

				expectCaseRejected(caseDir, `link "B.md" leads to "`+target+`", outside repo/ and outside/`)
			},
			Entry("back into repo/ by its folder name", "../outside/../repo/CLAUDE.md"),
			Entry("into a sibling whose name only starts like outside", "../outside2/x"),
			Entry("above the case", "../outside/../../x"),
			Entry("out of outside/ and back in by its folder name", "../outside/../outside/shared.md"),
		)

		It("accepts a target in outside/ whose name only folds like a path in repo/, since the two never meet", func() {
			caseDir := plantCase(casesRoot, "outside-fold", map[string]string{
				"case.json":         outsideRootCaseJSON(`[{"path": "x.md", "target": "../outside/claude.md"}]`),
				"repo/CLAUDE.md":    "# Rules\n",
				"outside/claude.md": "shared\n",
				"expected.json":     walkedTreeReport([]string{"CLAUDE.md"}, outsideAt("x.md")),
			})

			expectCasePasses(caseDir, stageNameMapFS, stageNameOSFS)
		})

		It("rejects outside_root without an outside/ folder", func() {
			caseDir := plantCase(casesRoot, "outside-missing", map[string]string{
				"case.json":      outsideRootCaseJSON(`[{"path": "shared.md", "target": "../outside/shared.md"}]`),
				"repo/CLAUDE.md": "# Rules\n",
				"expected.json":  memoryTreeReport,
			})

			expectCaseRejected(caseDir, `case "outside-missing" sets outside_root but has no outside/ folder`)
		})

		It("rejects outside_root when no link leads into outside/", func() {
			caseDir := plantCase(casesRoot, "outside-unused", map[string]string{
				"case.json":         outsideRootCaseJSON(`[{"path": "A.md", "target": "CLAUDE.md"}]`),
				"repo/CLAUDE.md":    "# Rules\n",
				"outside/shared.md": "shared\n",
				"expected.json":     memoryTreeReport,
			})

			expectCaseRejected(caseDir, `case "outside-unused" sets outside_root but no link leads into outside/`)
		})

		It("rejects an outside/ folder in a case that is not an outside-root case", func() {
			caseDir := plantCase(casesRoot, "outside-unflagged", map[string]string{
				"case.json":         oneFileCaseJSON,
				"repo/CLAUDE.md":    "# Rules\n",
				"outside/shared.md": "shared\n",
				"expected.json":     memoryTreeReport,
			})

			expectCaseRejected(caseDir, `case "outside-unflagged" has an outside/ folder but does not set outside_root`)
		})
	})

	When("the two stages report differently", func() {
		var caseDir string

		BeforeEach(func() {
			caseDir = plantCase(casesRoot, "linked", map[string]string{
				"case.json":      linkCaseJSON(`[{"path": "AGENTS.md", "target": "CLAUDE.md"}]`),
				"repo/CLAUDE.md": "# Rules\n", "expected.json": linkedTreeReport,
			})
		})

		It("fails the case on the osfs stage's report alone, naming that stage", func() {
			options := plantedOptions()
			options.stageOpeners = map[string]stageOpener{stageNameOSFS: openUnlistableTree}

			result := runCase(caseDir, options)

			Expect(result.failures).To(HaveLen(1))
			Expect(result.failures[0]).To(HavePrefix(`case "linked" (osfs): the report differs from expected.json`))
			Expect(result.failures[0]).To(ContainSubstring(`at "/complete": expected true, got false`))
		})

		It("reports both stages' failures when each fails its own way", func() {
			options := plantedOptions()
			options.stageOpeners = map[string]stageOpener{stageNameMapFS: openFailingStage, stageNameOSFS: openUnlistableTree}

			result := runCase(caseDir, options)

			Expect(result.failures).To(ConsistOf(
				HavePrefix(`case "linked" (fstest.MapFS): staging failed: the stage could not be built`),
				HavePrefix(`case "linked" (osfs): the report differs from expected.json`),
			))
		})
	})

	When("a stage loses a declared link", func() {
		DescribeTable("fails the case in that stage, so a link case never passes without its link",
			func(stage string) {
				caseDir := plantCase(casesRoot, "linked", map[string]string{
					"case.json":      linkCaseJSON(`[{"path": "AGENTS.md", "target": "CLAUDE.md"}]`),
					"repo/CLAUDE.md": "# Rules\n", "expected.json": linkedTreeReport,
				})
				options := plantedOptions()
				options.stageOpeners = map[string]stageOpener{stage: openWithoutLinks}

				result := runCase(caseDir, options)

				Expect(result.failures).To(ConsistOf(HavePrefix(`case "linked" (` + stage + `): link "AGENTS.md" was not staged`)))
			},
			Entry(nil, stageNameMapFS),
			Entry(nil, stageNameOSFS),
		)
	})

	When("the platform cannot create symbolic links", func() {
		It("still runs the fstest.MapFS stage, skips the osfs stage and names the case as not conformant", func() {
			caseDir := plantCase(casesRoot, "linked", map[string]string{
				"case.json":      linkCaseJSON(`[{"path": "AGENTS.md", "target": "CLAUDE.md"}]`),
				"repo/CLAUDE.md": "# Rules\n", "expected.json": linkedTreeReport,
			})
			options := runnerOptions{linksSupported: false, tempDir: GinkgoT().TempDir}

			result := runCase(caseDir, options)

			Expect(result.failures).To(BeEmpty())
			Expect(result.stagesRun).To(Equal([]string{stageNameMapFS}))
			Expect(result.stagesSkipped).To(Equal([]string{stageNameOSFS}))
			Expect(nonConformance(casesRoot, false)).To(ConsistOf(
				`case "linked" skipped its osfs stage: this platform cannot create symbolic links, so the run is not conformant`,
			))
		})

		It("names nothing as not conformant when the platform can create links", func() {
			plantCase(casesRoot, "linked", map[string]string{
				"case.json":      linkCaseJSON(`[{"path": "AGENTS.md", "target": "CLAUDE.md"}]`),
				"repo/CLAUDE.md": "# Rules\n", "expected.json": linkedTreeReport,
			})

			Expect(nonConformance(casesRoot, true)).To(BeEmpty())
		})
	})
})
