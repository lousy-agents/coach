package main_test

import (
	"encoding/json"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const (
	diskFullCause = "project_callgraph_build_failed: packages.Load failed for root .: write /root/.cache/go-build/ab/ab12cd34-d: no space left on device"
	budgetCause   = "project_layer_bypass_budget_exceeded: the layer-bypass search ran past its 60 s analysis budget, so its result is incomplete"
	compilerCause = "project_backend_unavailable: the TypeScript compiler is not installed: run mise run js-install, or pass --prepare-compiler"
	genericReason = "coach self-review is not clean: the review is incomplete: a project or working-tree input was not analyzed (exit 3). Tell the user."
	moreHint      = "run coach codesignal --worktree to read them"
)

// incompleteReport is what coach prints, with --fail-on-incomplete-coverage, for a scan that left something unread: the
// causes it names are the text report's cause lines (GitHub issue #999).
func incompleteReport(causes []string, introduced int) string {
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

func reasonOf(run hookRun, mode string) string {
	GinkgoHelper()
	if mode == "json" {
		var decision struct{ Decision, Reason string }
		Expect(json.Unmarshal([]byte(run.stdout), &decision)).To(Succeed(), "stdout: %s", run.stdout)
		Expect(decision.Decision).To(Equal("block"))
		return decision.Reason
	}
	Expect(run.exitCode).To(Equal(2), "stderr: %s", run.stderr)
	return strings.TrimSuffix(run.stderr, "\n")
}

func reasonFor(reason string) string {
	return "coach self-review is not clean: the review is incomplete: " + reason + " (exit 3). Tell the user."
}

var _ = Describe("the self-review hook names the cause when it blocks on incomplete coverage (GitHub issue #999)", func() {
	for scriptName, scriptPath := range selfReviewCopies {
		for modeName, withJQ := range map[string]bool{"with jq": true, "without jq": false} {
			for _, mode := range []string{"exit2", "json"} {
				Describe(scriptName+", "+modeName+", "+mode, func() {
					reason := func(causes []string, introduced int) string {
						return reasonOf(runSelfReview(scriptPath(), incompleteReport(causes, introduced), 3, withJQ, mode), mode)
					}

					DescribeTable("says the first cause, as the text report words it",
						func(cause string) {
							Expect(reason([]string{cause}, 0)).To(Equal(reasonFor(cause)))
						},
						Entry("the disk is full", diskFullCause),
						Entry("the analysis budget ran out", budgetCause),
						Entry("the compiler is missing", compilerCause),
					)

					It("says how many other causes there are, and how to read them", func() {
						Expect(reason([]string{budgetCause, diskFullCause, compilerCause}, 0)).
							To(Equal(reasonFor(budgetCause + " (+2 more: " + moreHint + ")")))
					})

					It("says a cause that only the base side has, with the side as the report shows it", func() {
						baseCause := "base 583ca7721e1b: project_callgraph_build_failed: go.mod requires Go 1.99 or later; Coach does not download a toolchain"

						Expect(reason([]string{baseCause}, 0)).To(Equal(reasonFor(baseCause)))
					})

					It("does not count when there is one cause, and counts one other", func() {
						Expect(reason([]string{diskFullCause, compilerCause}, 0)).To(Equal(reasonFor(diskFullCause + " (+1 more: " + moreHint + ")")))
					})

					It("says a cause with <, > and & as they are, though the report holds them as \\u003c, \\u003e and \\u0026", func() {
						cause := "project_callgraph_build_failed: cannot use a<b> && c & d (type map[string]<int>)"

						Expect(reason([]string{cause}, 0)).To(Equal(reasonFor(cause)))
					})

					DescribeTable("says a cause with quotes and backslashes as they are, though the report holds them as escapes",
						func(cause string) {
							Expect(reason([]string{cause}, 0)).To(Equal(reasonFor(cause)))
						},
						Entry("a quoted name", `project_layer_bypass_required_layer: required_layer "usecases" matched no package`),
						Entry("a Windows path", `project_callgraph_build_failed: cannot read C:\work\src\a.go`),
						Entry("a backslash before an n and a t, which are not a line break and a tab", `project_callgraph_build_failed: C:\new\table.go`),
						Entry("a backslash before a quote", `project_callgraph_build_failed: unexpected \"quoted\" text`),
					)

					It("keeps the reason on one line when a cause has continuation lines or control characters", func() {
						got := reason([]string{"project_layer_bypass_source_load_failed: go.mod requires Go 1.99\ninstall Go 1.99\u0007 or later"}, 0)

						Expect(got).To(Equal(reasonFor("project_layer_bypass_source_load_failed: go.mod requires Go 1.99 install Go 1.99 or later")))
					})

					It("cuts a cause of a thousand characters to 300 and marks the cut", func() {
						got := reason([]string{strings.Repeat("x", 1000)}, 0)

						Expect(got).To(Equal(reasonFor(strings.Repeat("x", 300) + "...")))
					})

					It("keeps a cause of exactly 300 characters whole", func() {
						Expect(reason([]string{strings.Repeat("x", 300)}, 0)).To(Equal(reasonFor(strings.Repeat("x", 300))))
					})

					DescribeTable("says what it said before when the report names no cause",
						func(causes []string) {
							Expect(reason(causes, 0)).To(Equal(genericReason))
						},
						Entry("the report has no incomplete_causes", nil),
						Entry("the list is empty", []string{}),
					)

					It("gives the advice about new findings after the cause", func() {
						got := reason([]string{diskFullCause}, 1)

						Expect(got).To(HavePrefix(reasonFor(diskFullCause)))
						Expect(got).To(ContainSubstring("coach found 1 new finding(s)"))
					})
				})
			}
		}
	}

	It("cuts a cause by characters and not bytes when jq reads the report", func() {
		cause := strings.Repeat("é", 400)
		for scriptName, scriptPath := range selfReviewCopies {
			run := runSelfReview(scriptPath(), incompleteReport([]string{cause}, 0), 3, true, "exit2")

			Expect(strings.TrimSuffix(run.stderr, "\n")).To(Equal(reasonFor(strings.Repeat("é", 300)+"...")), scriptName)
		}
	})
})
