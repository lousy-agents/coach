package main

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
	return runDocsHookWithExit(report, withJQ, mode, 3)
}

// runDocsHookWithExit runs the documented hook against a coach that prints the report and exits with exitCode.
func runDocsHookWithExit(report string, withJQ bool, mode string, exitCode int) hookOutcome {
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
	stub := "#!/bin/sh\ncat <<'REPORT'\n" + report + "\nREPORT\nexit " + strconv.Itoa(exitCode) + "\n"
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

const hookUnreadHandlerCause = "ts_reachability_unresolved_handler_gap: route handler did not resolve to a locally declared named function, so it cannot be statically added as a reachability source (at src/routes.ts:7)"

const (
	hookNoRouteSourcesCause  = "ts_reachability_no_route_sources: the scan entered no route handler, so the layer-bypass search had nothing to search"
	hookStandardLibraryCause = "ts_reachability_standard_library_gap: route handler forms were not judged because the standard library declarations were not available"
	hookFrameworkTypesCause  = "ts_reachability_framework_types_unavailable: types for express were not available to the scan (imported by src/routes.ts); routes registered on it were not searched"
)

// hookStrictExemptReport is what coach prints with --fail-on-incomplete-coverage, exiting 0, when the only incompleteness is a
// cause the strict flag does not fail on in this release (#1265): the bypass phase is incomplete and marked exempt.
func hookStrictExemptReport(exempt bool) string {
	head := map[string]any{"model": "complete", "bypass": "complete", "reachability": "complete"}
	report := map[string]any{
		"scope":              map[string]any{"policy": nil},
		"summary":            map[string]any{"files_analyzed": 1, "introduced_signals": 0},
		"coverage":           map[string]any{"files_analyzed": 1, "excluded": []any{}},
		"signals":            []any{},
		"diagnostics":        []any{},
		"project_provenance": map[string]any{"language": "typescript", "head": map[string]any{"coverage": head}},
	}
	if exempt {
		head["bypass"] = "incomplete"
		head["bypass_strict_exempt"] = true
		report["incomplete_causes"] = []string{hookUnreadHandlerCause}
	}
	raw, err := json.MarshalIndent(report, "", "  ")
	Expect(err).NotTo(HaveOccurred())
	return string(raw)
}

func hookStrictExemptReportWithCauses(causes ...string) string {
	var report map[string]any
	Expect(json.Unmarshal([]byte(hookStrictExemptReport(true)), &report)).To(Succeed())
	report["incomplete_causes"] = causes
	raw, err := json.MarshalIndent(report, "", "  ")
	Expect(err).NotTo(HaveOccurred())
	return string(raw)
}

// hookReportQuoting is a clean report with one finding, not introduced, whose evidence is text taken from a repository file.
func hookReportQuoting(evidence string) string {
	var report map[string]any
	Expect(json.Unmarshal([]byte(hookStrictExemptReport(false)), &report)).To(Succeed())
	report["signals"] = []any{map[string]any{"rule_id": "state.hidden_input_mutation", "lifecycle": "existing", "evidence": evidence}}
	raw, err := json.MarshalIndent(report, "", "  ")
	Expect(err).NotTo(HaveOccurred())
	return string(raw)
}

func hookStrictExemptReasonFor(cause string) string {
	return "coach self-review is not clean: the review is incomplete: " + cause +
		" (exit 0: the strict flag did not fail on unread route handlers in this release; this is a limit of Coach's search, so do not change code only to clear it). Tell the user."
}

// Exit 0 from --fail-on-incomplete-coverage no longer means every input was read: the strict flag lets unread route handlers
// through in this release (#1265), and the report marks it with bypass_strict_exempt. The hook reads the mark and does not
// call that review clean.
var _ = Describe("the documented self-review hook does not call a review clean when the strict flag let an incomplete bypass search through", func() {
	for modeName, withJQ := range map[string]bool{"with jq": true, "without jq": false} {
		for _, mode := range []string{"exit2", "json"} {
			Describe(modeName+", "+mode, func() {
				It("names the cause and says the strict flag did not fail on it, though coach exited 0", func() {
					got := hookReason(runDocsHookWithExit(hookStrictExemptReport(true), withJQ, mode, 0), mode)

					Expect(got).To(Equal(hookStrictExemptReasonFor(hookUnreadHandlerCause)))
				})

				It("counts the other causes of a review that exited 0", func() {
					report := hookStrictExemptReportWithCauses(hookUnreadHandlerCause, hookBudgetCause)

					got := hookReason(runDocsHookWithExit(report, withJQ, mode, 0), mode)

					Expect(got).To(Equal(hookStrictExemptReasonFor(hookUnreadHandlerCause + " (+1 more: run coach codesignal --worktree to read them)")))
				})

				DescribeTable("names the cause the strict flag let through, though coach lists another first",
					func(exempt, want string) {
						report := hookStrictExemptReportWithCauses(hookNoRouteSourcesCause, exempt)

						got := hookReason(runDocsHookWithExit(report, withJQ, mode, 0), mode)

						Expect(got).To(Equal(want))
					},
					Entry("an unread handler", hookUnreadHandlerCause,
						hookStrictExemptReasonFor(hookUnreadHandlerCause+" (+1 more: run coach codesignal --worktree to read them)")),
					Entry("handler forms not judged", hookStandardLibraryCause,
						hookStrictExemptReasonFor(hookStandardLibraryCause+" (+1 more: run coach codesignal --worktree to read them)")),
					Entry("a route framework's types are not committed", hookFrameworkTypesCause,
						hookStrictExemptReasonFor(hookFrameworkTypesCause+" (+1 more: run coach codesignal --worktree to read them)")),
				)

				It("names the first cause when coach exited 3, whatever the mark says", func() {
					report := hookStrictExemptReportWithCauses(hookBudgetCause, hookUnreadHandlerCause)

					got := hookReason(runDocsHook(report, withJQ, mode), mode)

					Expect(got).To(Equal(hookReasonFor(hookBudgetCause + " (+1 more: run coach codesignal --worktree to read them)")))
				})

				It("states the policy difference ahead of the mark", func() {
					report := strings.Replace(hookStrictExemptReport(true), `"policy": null`, `"policy": {"matches_head": false}`, 1)

					got := hookReason(runDocsHookWithExit(report, withJQ, mode, 0), mode)

					Expect(got).To(Equal("coach self-review is not clean: the project policy on disk differs from HEAD. Tell the user."))
				})

				It("does not read the mark from evidence that quotes it (the control)", func() {
					report := hookReportQuoting(`"bypass_strict_exempt":true`)

					outcome := runDocsHookWithExit(report, withJQ, mode, 0)

					Expect(outcome.exitCode).To(Equal(0), "stderr: %s", outcome.stderr)
					Expect(outcome.stdout).To(BeEmpty())
					Expect(outcome.stderr).To(BeEmpty())
				})

				It("passes silently when coach exited 0 and nothing is marked exempt (the control)", func() {
					outcome := runDocsHookWithExit(hookStrictExemptReport(false), withJQ, mode, 0)

					Expect(outcome.exitCode).To(Equal(0), "stderr: %s", outcome.stderr)
					Expect(outcome.stdout).To(BeEmpty())
					Expect(outcome.stderr).To(BeEmpty())
				})
			})
		}
	}
})
