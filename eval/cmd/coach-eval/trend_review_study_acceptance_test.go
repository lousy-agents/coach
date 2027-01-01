package main_test

import (
	"path/filepath"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// reviewStudyRunRecord is a pilot review_study run, the smallest one the ledger accepts.
func reviewStudyRunRecord(runID string) record {
	sha := strings.Repeat("a", 64)
	return record{
		"schema_version": "1", "run_id": runID, "experiment": "A1", "phase": "pilot", "state": "complete",
		"protocol":  record{"id": "coach-vs-blind-review", "sha256": sha},
		"coach":     record{"version": "v0.18.0", "commit": strings.Repeat("9", 40), "binary_sha256": sha},
		"solver":    record{"name": "claude-code", "version": "2.1.332", "model": "model-x", "effort": "high"},
		"isolation": "docker_sandbox",
		"records":   record{"path": "eval/records/" + runID, "sha256": sha, "count": 0, "held_back": 0},
		"blocks":    record{"planned": 12, "finished": 12},
		"arms":      []any{},
		"claims":    nil,
	}
}

var _ = Describe("eval-compare trend mode on a ledger with a review_study line", func() {
	DescribeTable("prints exactly what it printed without the line (R18)", func(format string) {
		root := GinkgoT().TempDir()
		oldLedger, newLedger := filepath.Join(root, "old.jsonl"), filepath.Join(root, "new.jsonl")
		first := ledgerLine("pre_run", "2026-11-01", "cell-a", trendRecord("run-1", 0.5))
		second := ledgerLine("study", "2026-11-03", "cell-a", trendRecord("run-2", 0.75))
		writeLedger(oldLedger, first, second)
		writeLedger(newLedger, first, ledgerLine("review_study", "2026-11-02", "cell-a", reviewStudyRunRecord("review-1")), second)

		before := runTrend(root, root, "--cell", "cell-a", "--format", format, "--ledger", oldLedger)
		after := runTrend(root, root, "--cell", "cell-a", "--format", format, "--ledger", newLedger)

		Expect(before.exitCode).To(Equal(0), before.stderr)
		Expect(after).To(Equal(before))
	}, Entry("as text", "text"), Entry("as JSON", "json"))

	It("still finds no cell when only the review study has it (R18)", func() {
		root := GinkgoT().TempDir()
		ledger := filepath.Join(root, "runs.jsonl")
		writeLedger(ledger, ledgerLine("review_study", "2026-11-02", "review_study:A1", reviewStudyRunRecord("review-1")))

		outcome := runTrend(root, root, "--cell", "review_study:A1", "--ledger", ledger)

		Expect(outcome.exitCode).To(Equal(2))
		Expect(outcome.stderr).To(ContainSubstring("is not in the ledger"))
	})
})
