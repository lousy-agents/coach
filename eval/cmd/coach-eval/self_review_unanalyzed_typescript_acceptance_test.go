package main_test

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

type hookRun struct {
	stdout, stderr string
	exitCode       int
}

type hookReport struct {
	modified, added, deleted, untracked int
	filesAnalyzed                       int
	excluded                            []map[string]any
}

func (r hookReport) json() string {
	report := map[string]any{
		"scope": map[string]any{
			"policy": nil,
			"worktree": map[string]any{
				"revision": "e2d7f21fc7112785117335df70f30839432b2168",
				"modified": r.modified, "added": r.added, "deleted": r.deleted, "untracked": r.untracked,
				"config_files": []string{},
			},
		},
		"summary":     map[string]any{"files_analyzed": r.filesAnalyzed, "introduced_signals": 0},
		"coverage":    map[string]any{"files_analyzed": r.filesAnalyzed, "excluded": append([]map[string]any{}, r.excluded...)},
		"signals":     []any{},
		"diagnostics": []any{},
	}
	raw, err := json.MarshalIndent(report, "", "  ")
	Expect(err).NotTo(HaveOccurred())
	return string(raw)
}

func excludedGroup(language, reason string) map[string]any {
	return map[string]any{"reason": reason, "language": language, "count": 1}
}

// docsSelfReviewScript is the script in docs/cli-codesignal.md "### The check".
func docsSelfReviewScript() string {
	docs, err := os.ReadFile(filepath.Join(repositoryRoot(), "docs", "cli-codesignal.md"))
	Expect(err).NotTo(HaveOccurred())
	_, afterHeading, found := strings.Cut(string(docs), "### The check\n")
	Expect(found).To(BeTrue())
	_, afterFence, found := strings.Cut(afterHeading, "```sh\n")
	Expect(found).To(BeTrue())
	script, _, found := strings.Cut(afterFence, "```\n")
	Expect(found).To(BeTrue())
	return script
}

// selfReviewCopies are the two copies of the hook that must behave alike: the one the eval generator embeds and the one
// documented in docs/cli-codesignal.md.
var selfReviewCopies = map[string]func() string{
	"scripts/coach-self-review.sh as generated": func() string {
		return filepath.Join(repositoryRoot(), "eval", "internal", "evalgen", "coach-self-review.sh")
	},
	"the script in docs/cli-codesignal.md": func() string { return writeScript("coach-self-review.sh", docsSelfReviewScript()) },
}

func writeScript(name, content string) string {
	path := filepath.Join(GinkgoT().TempDir(), name)
	Expect(os.WriteFile(path, []byte(content), 0o755)).To(Succeed())
	return path
}

// runSelfReview runs a copy of coach-self-review.sh against a coach that prints the given report and exits with
// status, with PATH holding only the tools the script uses (and jq when withJQ).
func runSelfReview(script, report string, status int, withJQ bool, args ...string) hookRun {
	bin := GinkgoT().TempDir()
	tools := []string{"sh", "cat", "tr", "sed", "head", "tail", "grep"}
	if withJQ {
		tools = append(tools, "jq")
	}
	for _, tool := range tools {
		found, err := exec.LookPath(tool)
		Expect(err).NotTo(HaveOccurred())
		Expect(os.Symlink(found, filepath.Join(bin, tool))).To(Succeed())
	}
	coach := "#!/bin/sh\ncat <<'REPORT'\n" + report + "\nREPORT\nexit " + strconv.Itoa(status) + "\n"
	Expect(os.WriteFile(filepath.Join(bin, "coach"), []byte(coach), 0o755)).To(Succeed())
	return runHookScript(script, bin, args...)
}

func runHookScript(script, bin string, args ...string) hookRun {
	cmd := exec.Command(filepath.Join(bin, "sh"), append([]string{script}, args...)...)
	cmd.Env = []string{"PATH=" + bin, "CLAUDE_PROJECT_DIR=" + GinkgoT().TempDir()}
	cmd.Stdin = strings.NewReader("{}")
	var stdout, stderr strings.Builder
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	run := hookRun{stdout: stdout.String(), stderr: stderr.String()}
	if exitErr, ok := err.(*exec.ExitError); ok {
		run.exitCode = exitErr.ExitCode()
	} else {
		Expect(err).NotTo(HaveOccurred())
	}
	return run
}

var _ = Describe("the self-review hook blocks a review that analyzed no changed TypeScript file only for a reason other than test_only (#944, #969)", func() {
	scripts := selfReviewCopies
	modes := map[string]bool{"with jq": true, "without jq": false}
	typeScriptTestOnly := []map[string]any{excludedGroup("typescript", "test_only")}
	typeScriptOutsideInclude := []map[string]any{excludedGroup("typescript", "outside_include")}

	for scriptName, scriptPath := range scripts {
		for modeName, withJQ := range modes {
			Describe(scriptName+", "+modeName, func() {
				blocks := func(report hookReport, reason string) {
					run := runSelfReview(scriptPath(), report.json(), 0, withJQ)

					Expect(run.exitCode).To(Equal(2), "stderr: %s", run.stderr)
					Expect(run.stderr).To(ContainSubstring("no changed TypeScript file was analyzed"))
					Expect(run.stderr).To(ContainSubstring(`excluded for reason "` + reason + `"`))
					Expect(run.stderr).NotTo(ContainSubstring("tsconfig"))
					Expect(run.stderr).To(ContainSubstring("coach codesignal --worktree --scope all"))
				}
				staysSilent := func(report hookReport) {
					run := runSelfReview(scriptPath(), report.json(), 0, withJQ)

					Expect(run.exitCode).To(Equal(0), "stderr: %s", run.stderr)
					Expect(run.stderr).To(BeEmpty())
					Expect(run.stdout).To(BeEmpty())
				}

				When("every excluded TypeScript group is test_only, a test file named by pattern", func() {
					DescribeTable("passes silently whatever kind of change it is",
						func(report hookReport) { staysSilent(report) },
						Entry("one modified file", hookReport{modified: 1, excluded: typeScriptTestOnly}),
						Entry("one added file", hookReport{added: 1, excluded: typeScriptTestOnly}),
						Entry("one deleted file", hookReport{deleted: 1, excluded: typeScriptTestOnly}),
						Entry("one untracked file", hookReport{untracked: 1, excluded: typeScriptTestOnly}),
						Entry("a tsx group", hookReport{modified: 1, excluded: []map[string]any{excludedGroup("tsx", "test_only")}}),
						Entry("a TypeScript and a tsx group", hookReport{modified: 1, excluded: []map[string]any{excludedGroup("typescript", "test_only"), excludedGroup("tsx", "test_only")}}),
						Entry("a Go group beside a TypeScript group", hookReport{modified: 1, excluded: []map[string]any{excludedGroup("go", "test_only"), excludedGroup("typescript", "test_only")}}),
					)
					It("passes when only a Go group was excluded, as for a change to _test.go files alone", func() {
						staysSilent(hookReport{modified: 1, excluded: []map[string]any{excludedGroup("go", "test_only")}})
					})
				})

				When("every excluded TypeScript group is vendored, a file under node_modules", func() {
					DescribeTable("passes silently, as for test_only",
						func(report hookReport) { staysSilent(report) },
						Entry("a TypeScript group", hookReport{modified: 1, excluded: []map[string]any{excludedGroup("typescript", "vendored")}}),
						Entry("a tsx group", hookReport{modified: 1, excluded: []map[string]any{excludedGroup("tsx", "vendored")}}),
					)
					It("still blocks on a non-test, non-vendored group beside a vendored one", func() {
						blocks(hookReport{modified: 1, excluded: []map[string]any{excludedGroup("typescript", "vendored"), excludedGroup("typescript", "outside_include")}}, "outside_include")
					})
				})

				When("a TypeScript or tsx group is excluded for a reason other than test_only, and no changed file was analyzed", func() {
					It("blocks and names that reason", func() {
						blocks(hookReport{modified: 1, excluded: typeScriptOutsideInclude}, "outside_include")
					})
					It("blocks for a tsx group", func() {
						blocks(hookReport{modified: 1, excluded: []map[string]any{excludedGroup("tsx", "outside_include")}}, "outside_include")
					})
					It("blocks on the non-test group when a test_only TypeScript group sits beside it, and names that reason", func() {
						blocks(hookReport{modified: 1, excluded: []map[string]any{excludedGroup("typescript", "test_only"), excludedGroup("typescript", "outside_include")}}, "outside_include")
					})
					It("names the first non-test group's reason when two TypeScript groups carry different non-test reasons", func() {
						blocks(hookReport{modified: 1, excluded: []map[string]any{excludedGroup("typescript", "outside_include"), excludedGroup("typescript", "not_in_build")}}, "outside_include")
					})
					It("blocks and says no reason was given for a TypeScript group that carries none", func() {
						blocks(hookReport{modified: 1, excluded: []map[string]any{{"language": "typescript", "count": 1}}}, "no reason given")
					})
					DescribeTable("keeps only letters, digits, dot, underscore, hyphen and space in the reason",
						func(reason, shown string) {
							blocks(hookReport{modified: 1, excluded: []map[string]any{excludedGroup("typescript", reason)}}, shown)
						},
						Entry("a shell substitution", "outside$(echo)include", "outsideechoinclude"),
						Entry("a semicolon and a slash", "outside;rm/include", "outsiderminclude"),
					)
					DescribeTable("counts every kind of change",
						func(report hookReport) { blocks(report, "outside_include") },
						Entry("added only", hookReport{added: 1, excluded: typeScriptOutsideInclude}),
						Entry("deleted only", hookReport{deleted: 1, excluded: typeScriptOutsideInclude}),
						Entry("untracked only", hookReport{untracked: 1, excluded: typeScriptOutsideInclude}),
					)
				})

				When("one of the three conditions is false", func() {
					It("passes when nothing changed", func() {
						staysSilent(hookReport{excluded: typeScriptOutsideInclude})
					})
					It("passes when a changed file was analyzed", func() {
						staysSilent(hookReport{modified: 1, filesAnalyzed: 1, excluded: typeScriptOutsideInclude})
					})
					It("passes when nothing was excluded", func() {
						staysSilent(hookReport{modified: 1})
					})
					It("passes when only a JavaScript group was excluded", func() {
						staysSilent(hookReport{modified: 1, excluded: []map[string]any{excludedGroup("javascript", "outside_include")}})
					})
				})

				// Pins: these hold at origin/main as well; each guards the choice that a report missing a field the
				// check reads keeps today's silent pass, in both the jq and the text-matching path.
				DescribeTable("keeps today's silent pass when the report lacks a field the check reads",
					func(report string) {
						run := runSelfReview(scriptPath(), report, 0, withJQ)

						Expect(run.exitCode).To(Equal(0), "stderr: %s", run.stderr)
						Expect(run.stderr).To(BeEmpty())
					},
					Entry("no summary", `{"scope":{"policy":null,"worktree":{"modified":1}},"coverage":{"excluded":[{"language":"typescript"}]},"signals":[]}`),
					Entry("no worktree", `{"scope":{"policy":null},"summary":{"files_analyzed":0},"coverage":{"excluded":[{"language":"typescript"}]},"signals":[]}`),
					Entry("a worktree that is not an object", `{"scope":{"policy":null,"worktree":"modified"},"summary":{"files_analyzed":0},"coverage":{"excluded":[{"language":"typescript"}]},"signals":[]}`),
					Entry("no coverage", `{"scope":{"policy":null,"worktree":{"modified":1}},"summary":{"files_analyzed":0},"signals":[]}`),
				)

				When("the review itself did not complete", func() {
					It("names that problem, not the unanalyzed TypeScript, so one reason is reported", func() {
						run := runSelfReview(scriptPath(), hookReport{modified: 1, excluded: typeScriptOutsideInclude}.json(), 3, withJQ)

						Expect(run.exitCode).To(Equal(2))
						Expect(run.stderr).To(ContainSubstring("the review is incomplete"))
						Expect(run.stderr).NotTo(ContainSubstring("no changed TypeScript file was analyzed"))
					})
				})
			})
		}
	}

	for scriptName, scriptPath := range scripts {
		// POSIX does not define \n in a sed replacement (GNU sed does), so the text path splits lines with tr.
		It(scriptName+" reads no sed expression with a \\n", func() {
			script, err := os.ReadFile(scriptPath())
			Expect(err).NotTo(HaveOccurred())
			Expect(string(script)).NotTo(MatchRegexp(`sed (-n )?'[^']*\\n`))
		})
	}

	When("the agent expects the json form", func() {
		It("blocks with the reason in the decision", func() {
			run := runSelfReview(scripts["scripts/coach-self-review.sh as generated"](), hookReport{modified: 1, excluded: typeScriptOutsideInclude}.json(), 0, true, "json")

			Expect(run.exitCode).To(Equal(0))
			Expect(run.stdout).To(ContainSubstring(`"decision":"block"`))
			Expect(run.stdout).To(ContainSubstring("no changed TypeScript file was analyzed"))
			Expect(run.stdout).To(ContainSubstring(`excluded for reason \"outside_include\"`))
		})
	})
})
