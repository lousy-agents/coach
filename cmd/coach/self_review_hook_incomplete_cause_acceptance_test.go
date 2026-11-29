package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const (
	hookDiskFullCause = "project_callgraph_build_failed: packages.Load failed for root .: write /root/.cache/go-build/ab/ab12cd34-d: no space left on device"
	hookBudgetCause   = "project_layer_bypass_budget_exceeded: the layer-bypass search ran past its 60 s analysis budget, so its result is incomplete"
	hookCompilerCause = "project_backend_unavailable: the TypeScript compiler is not installed: run mise run js-install, or pass --prepare-compiler"
	hookGenericReason = "coach self-review is not clean: the review is incomplete: a project or working-tree input was not analyzed (exit 3). Tell the user."
)

// docsHookScript is the self-review hook documented in docs/cli-codesignal.md "### The check", which a user copies.
func docsHookScript() string {
	docs, err := os.ReadFile(filepath.Join("..", "..", "docs", "cli-codesignal.md"))
	Expect(err).NotTo(HaveOccurred())
	_, afterHeading, found := strings.Cut(string(docs), "### The check\n")
	Expect(found).To(BeTrue(), "the docs have no ### The check")
	_, afterFence, found := strings.Cut(afterHeading, "```sh\n")
	Expect(found).To(BeTrue())
	script, _, found := strings.Cut(afterFence, "```\n")
	Expect(found).To(BeTrue())
	return script
}

// hookIncompleteReport is what coach prints with --fail-on-incomplete-coverage for a scan that left something unread.
func hookIncompleteReport(causes []string) string { return hookIncompleteReportWithNew(causes, 0) }

// hookIncompleteReportWithNew is the same report for a scan that also introduced findings.
func hookIncompleteReportWithNew(causes []string, introduced int) string {
	signals := []any{}
	for i := 0; i < introduced; i++ {
		signals = append(signals, map[string]any{"rule_id": "state.hidden_input_mutation", "severity": "advisory", "path": "a.go", "lifecycle": "introduced", "evidence": "x", "recommendation": "y", "location": map[string]any{}})
	}
	report := map[string]any{
		"scope":       map[string]any{"policy": nil},
		"summary":     map[string]any{"files_analyzed": 1, "introduced_signals": introduced},
		"coverage":    map[string]any{"files_analyzed": 1, "excluded": []any{}},
		"signals":     signals,
		"diagnostics": []any{},
	}
	if causes != nil {
		report["incomplete_causes"] = causes
	}
	raw, err := json.MarshalIndent(report, "", "  ")
	Expect(err).NotTo(HaveOccurred())
	return string(raw)
}

type hookOutcome struct {
	stdout, stderr string
	exitCode       int
}

// runDocsHook runs the documented hook against a coach that prints the report and exits 3, with PATH holding only the
// tools the script uses, and jq only when withJQ.
func runDocsHook(report string, withJQ bool, mode string) hookOutcome {
	bin := GinkgoT().TempDir()
	tools := []string{"sh", "cat", "tr", "sed", "head", "tail", "grep"}
	if withJQ {
		tools = append(tools, "jq")
	}
	for _, tool := range tools {
		found, err := exec.LookPath(tool)
		Expect(err).NotTo(HaveOccurred(), "the hook needs %s", tool)
		Expect(os.Symlink(found, filepath.Join(bin, tool))).To(Succeed())
	}
	stub := "#!/bin/sh\ncat <<'REPORT'\n" + report + "\nREPORT\nexit " + strconv.Itoa(3) + "\n"
	Expect(os.WriteFile(filepath.Join(bin, "coach"), []byte(stub), 0o755)).To(Succeed())
	script := filepath.Join(GinkgoT().TempDir(), "coach-self-review.sh")
	Expect(os.WriteFile(script, []byte(docsHookScript()), 0o755)).To(Succeed())

	command := exec.Command(filepath.Join(bin, "sh"), script, mode)
	command.Env = []string{"PATH=" + bin, "CLAUDE_PROJECT_DIR=" + GinkgoT().TempDir()}
	command.Stdin = strings.NewReader("{}")
	var stdout, stderr strings.Builder
	command.Stdout, command.Stderr = &stdout, &stderr
	outcome := hookOutcome{}
	if err := command.Run(); err != nil {
		exitErr, isExit := err.(*exec.ExitError)
		Expect(isExit).To(BeTrue(), "the hook did not run: %v", err)
		outcome.exitCode = exitErr.ExitCode()
	}
	outcome.stdout, outcome.stderr = stdout.String(), stderr.String()
	return outcome
}

func hookReason(outcome hookOutcome, mode string) string {
	GinkgoHelper()
	if mode == "json" {
		var decision struct{ Decision, Reason string }
		Expect(json.Unmarshal([]byte(outcome.stdout), &decision)).To(Succeed(), "stdout: %s", outcome.stdout)
		Expect(decision.Decision).To(Equal("block"))
		return decision.Reason
	}
	Expect(outcome.exitCode).To(Equal(2), "stderr: %s", outcome.stderr)
	return strings.TrimSuffix(outcome.stderr, "\n")
}

func hookReasonFor(cause string) string {
	return "coach self-review is not clean: the review is incomplete: " + cause + " (exit 3). Tell the user."
}

// The scenarios are the ones GitHub issue #999 names (AC-1 to AC-3), run against the script a user copies from the docs, in
// the root module, so that CI runs them.
var _ = Describe("the documented self-review hook names the cause when it blocks on incomplete coverage (GitHub issue #999)", func() {
	for modeName, withJQ := range map[string]bool{"with jq": true, "without jq": false} {
		for _, mode := range []string{"exit2", "json"} {
			Describe(modeName+", "+mode, func() {
				reason := func(causes []string) string {
					return hookReason(runDocsHook(hookIncompleteReport(causes), withJQ, mode), mode)
				}

				DescribeTable("says the first cause, as the text report words it (AC-1, AC-3)",
					func(cause string) {
						Expect(reason([]string{cause})).To(Equal(hookReasonFor(cause)))
					},
					Entry("the disk is full", hookDiskFullCause),
					Entry("the analysis budget ran out", hookBudgetCause),
					Entry("the compiler is missing", hookCompilerCause),
				)

				It("names the first cause and counts the others (AC-2)", func() {
					Expect(reason([]string{hookBudgetCause, hookDiskFullCause, hookCompilerCause})).
						To(Equal(hookReasonFor(hookBudgetCause + " (+2 more: run coach codesignal --worktree to read them)")))
				})

				It("says a cause with <, > and & as they are, though the JSON encoder writes them as escapes", func() {
					cause := "project_callgraph_build_failed: cannot use a<b> && c & d (type map[string]<int>)"

					Expect(reason([]string{cause})).To(Equal(hookReasonFor(cause)))
				})

				DescribeTable("says a cause with quotes and backslashes as they are, though the report holds them as escapes",
					func(cause string) {
						Expect(reason([]string{cause})).To(Equal(hookReasonFor(cause)))
					},
					Entry("a quoted name", `project_layer_bypass_required_layer: required_layer "usecases" matched no package`),
					Entry("a Windows path", `project_callgraph_build_failed: cannot read C:\work\src\a.go`),
					Entry("a backslash before an n and a t, which are not a line break and a tab", `project_callgraph_build_failed: C:\new\table.go`),
					Entry("a backslash before a quote", `project_callgraph_build_failed: unexpected \"quoted\" text`),
					Entry("a trailing backslash", `project_callgraph_build_failed: ends with a backslash \`),
					Entry("a slash", "project_callgraph_build_failed: read /tmp/x/a.go"),
				)

				It("cuts a cause of a thousand characters to 300 and marks the cut", func() {
					Expect(reason([]string{strings.Repeat("x", 1000)})).To(Equal(hookReasonFor(strings.Repeat("x", 300) + "...")))
				})

				It("keeps a character outside ASCII with jq, and drops it without, so that a cut never splits one", func() {
					cause := "project_callgraph_build_failed: cannot read caf\u00e9.go"
					want := cause
					if !withJQ {
						want = "project_callgraph_build_failed: cannot read caf.go"
					}

					Expect(reason([]string{cause})).To(Equal(hookReasonFor(want)))
				})

				It("cuts a cause of 301 characters, one more than it keeps", func() {
					Expect(reason([]string{strings.Repeat("x", 301)})).To(Equal(hookReasonFor(strings.Repeat("x", 300) + "...")))
				})

				It("keeps a cause of exactly 300 characters whole", func() {
					Expect(reason([]string{strings.Repeat("x", 300)})).To(Equal(hookReasonFor(strings.Repeat("x", 300))))
				})

				It("keeps the reason on one line when a cause has a line break, a tab or a control character", func() {
					got := reason([]string{"project_layer_bypass_source_load_failed: go.mod requires Go 1.99\ninstall\tGo 1.99\x07 or later"})

					Expect(got).To(Equal(hookReasonFor("project_layer_bypass_source_load_failed: go.mod requires Go 1.99 install Go 1.99 or later")))
				})

				It("keeps the decision one valid line in json mode when the advice about new findings follows the cause", func() {
					got := hookReason(runDocsHook(hookIncompleteReportWithNew([]string{`required_layer "usecases" matched no package`}, 1), withJQ, mode), mode)

					Expect(got).To(HavePrefix(hookReasonFor(`required_layer "usecases" matched no package`)))
					Expect(got).To(ContainSubstring("coach found 1 new finding(s)"))
				})

				DescribeTable("says what it said before when the report names no cause",
					func(causes []string) {
						Expect(reason(causes)).To(Equal(hookGenericReason))
					},
					Entry("the report has no incomplete_causes", nil),
					Entry("the list is empty", []string{}),
				)
			})
		}
	}
})

// The hook is copied onto macOS, whose sed is BSD's, and onto busybox: a sed or grep form that only GNU defines (GitHub
// issue #973) works in CI and fails there.
var _ = Describe("the documented self-review hook uses only the sed and grep forms POSIX defines (GitHub issue #999)", func() {
	scriptLines := func() []string {
		GinkgoHelper()
		var lines []string
		for _, line := range strings.Split(docsHookScript(), "\n") {
			if trimmed := strings.TrimSpace(line); !strings.HasPrefix(trimmed, "#") && (strings.Contains(line, "sed ") || strings.Contains(line, "grep ")) {
				lines = append(lines, line)
			}
		}
		Expect(lines).NotTo(BeEmpty())
		return lines
	}

	It("writes no sed expression across lines, because a backslash-newline in a pattern is not defined", func() {
		for _, line := range scriptLines() {
			Expect(strings.Count(line, "'")%2).To(Equal(0), "a quoted expression is left open at the end of the line: %s", line)
		}
	})

	It("uses no \\|, \\+ or \\? in an expression, which are GNU's alternation and repetition", func() {
		extension := regexp.MustCompile(`(^|[^\\])(\\\\)*\\[|+?]`)
		for _, line := range scriptLines() {
			Expect(extension.MatchString(line)).To(BeFalse(), "a GNU-only form: %s", line)
		}
	})

	It("puts no \\n or \\t in a bracket expression, which POSIX reads as a backslash and a letter", func() {
		escapeInBracket := regexp.MustCompile(`\[[^\]]*\\[nt][^\]]*\]`)
		for _, line := range scriptLines() {
			Expect(escapeInBracket.MatchString(line)).To(BeFalse(), "an escape in a bracket: %s", line)
		}
	})
})
