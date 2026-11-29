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

var _ = Describe("the self-review hook does not pass silently when no changed TypeScript file was analyzed (#944)", func() {
	scripts := map[string]func() string{
		"scripts/coach-self-review.sh as generated": func() string {
			return filepath.Join(repositoryRoot(), "eval", "internal", "evalgen", "coach-self-review.sh")
		},
		"the script in docs/cli-codesignal.md": func() string { return writeScript("coach-self-review.sh", docsSelfReviewScript()) },
	}
	modes := map[string]bool{"with jq": true, "without jq": false}
	typeScriptTestOnly := []map[string]any{excludedGroup("typescript", "test_only")}

	for scriptName, scriptPath := range scripts {
		for modeName, withJQ := range modes {
			Describe(scriptName+", "+modeName, func() {
				blocks := func(report hookReport) {
					run := runSelfReview(scriptPath(), report.json(), 0, withJQ)

					Expect(run.exitCode).To(Equal(2), "stderr: %s", run.stderr)
					Expect(run.stderr).To(ContainSubstring("no changed TypeScript file was analyzed"))
					Expect(run.stderr).To(ContainSubstring("tsconfig"))
					Expect(run.stderr).To(ContainSubstring("coach codesignal --worktree --scope all"))
				}
				staysSilent := func(report hookReport) {
					run := runSelfReview(scriptPath(), report.json(), 0, withJQ)

					Expect(run.exitCode).To(Equal(0), "stderr: %s", run.stderr)
					Expect(run.stderr).To(BeEmpty())
					Expect(run.stdout).To(BeEmpty())
				}

				When("changed files exist, none was analyzed, and a TypeScript group was excluded (AC-1)", func() {
					It("reports the #944 repro: one modified file, excluded as test_only", func() {
						blocks(hookReport{modified: 1, excluded: typeScriptTestOnly})
					})
					It("reports a tsx group", func() {
						blocks(hookReport{modified: 1, excluded: []map[string]any{excludedGroup("tsx", "test_only")}})
					})
					It("reports a TypeScript group excluded for any reason", func() {
						blocks(hookReport{modified: 1, excluded: []map[string]any{excludedGroup("typescript", "outside_include")}})
					})
					It("finds the TypeScript group among others", func() {
						blocks(hookReport{modified: 1, excluded: []map[string]any{excludedGroup("go", "test_only"), excludedGroup("typescript", "test_only")}})
					})
					DescribeTable("counts every kind of change",
						func(report hookReport) { blocks(report) },
						Entry("added only", hookReport{added: 1, excluded: typeScriptTestOnly}),
						Entry("deleted only", hookReport{deleted: 1, excluded: typeScriptTestOnly}),
						Entry("untracked only", hookReport{untracked: 1, excluded: typeScriptTestOnly}),
					)
				})

				When("one of the three conditions is false (AC-2)", func() {
					It("passes when nothing changed", func() {
						staysSilent(hookReport{excluded: typeScriptTestOnly})
					})
					It("passes when a changed file was analyzed", func() {
						staysSilent(hookReport{modified: 1, filesAnalyzed: 1, excluded: typeScriptTestOnly})
					})
					It("passes when only a Go group was excluded, as for a change to _test.go files alone", func() {
						staysSilent(hookReport{modified: 1, excluded: []map[string]any{excludedGroup("go", "test_only")}})
					})
					It("passes when nothing was excluded", func() {
						staysSilent(hookReport{modified: 1})
					})
					It("passes when only a JavaScript group was excluded", func() {
						staysSilent(hookReport{modified: 1, excluded: []map[string]any{excludedGroup("javascript", "test_only")}})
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
						run := runSelfReview(scriptPath(), hookReport{modified: 1, excluded: typeScriptTestOnly}.json(), 3, withJQ)

						Expect(run.exitCode).To(Equal(2))
						Expect(run.stderr).To(ContainSubstring("the review is incomplete"))
						Expect(run.stderr).NotTo(ContainSubstring("no changed TypeScript file was analyzed"))
					})
				})
			})
		}
	}

	When("the agent expects the json form", func() {
		It("blocks with the reason in the decision", func() {
			run := runSelfReview(scripts["scripts/coach-self-review.sh as generated"](), hookReport{modified: 1, excluded: typeScriptTestOnly}.json(), 0, true, "json")

			Expect(run.exitCode).To(Equal(0))
			Expect(run.stdout).To(ContainSubstring(`"decision":"block"`))
			Expect(run.stdout).To(ContainSubstring("no changed TypeScript file was analyzed"))
		})
	})

	When("a Go change touches only _test.go files, reviewed by the real coach", func() {
		It("stays silent, because that file is correctly excluded", func() {
			repo := GinkgoT().TempDir()
			for name, content := range map[string]string{
				"go.mod": "module example.com/a\n\ngo 1.25\n", "a.go": "package a\n\nfunc F() {}\n", "a_test.go": "package a\n",
			} {
				Expect(os.WriteFile(filepath.Join(repo, name), []byte(content), 0o644)).To(Succeed())
			}
			for _, args := range [][]string{{"init", "-q"}, {"add", "-A"}, {"-c", "user.name=t", "-c", "user.email=t@t", "commit", "-qm", "init"}} {
				git := exec.Command("git", args...)
				git.Dir = repo
				output, err := git.CombinedOutput()
				Expect(err).NotTo(HaveOccurred(), string(output))
			}
			Expect(os.WriteFile(filepath.Join(repo, "a_test.go"), []byte("package a\n\nimport \"testing\"\n\nfunc TestF(t *testing.T) { F() }\n"), 0o644)).To(Succeed())

			bin := GinkgoT().TempDir()
			for _, tool := range []string{"sh", "cat", "tr", "sed", "head", "tail", "grep", "jq", "git"} {
				found, err := exec.LookPath(tool)
				Expect(err).NotTo(HaveOccurred())
				Expect(os.Symlink(found, filepath.Join(bin, tool))).To(Succeed())
			}
			Expect(os.Symlink(builtCoach(), filepath.Join(bin, "coach"))).To(Succeed())
			cmd := exec.Command(filepath.Join(bin, "sh"), filepath.Join(repositoryRoot(), "eval", "internal", "evalgen", "coach-self-review.sh"))
			cmd.Env = []string{"PATH=" + bin, "CLAUDE_PROJECT_DIR=" + repo, "HOME=" + GinkgoT().TempDir()}
			cmd.Stdin = strings.NewReader("{}")
			var stderr strings.Builder
			cmd.Stderr = &stderr

			Expect(cmd.Run()).To(Succeed(), "stderr: %s", stderr.String())
			Expect(stderr.String()).To(BeEmpty())
		})
	})
})
