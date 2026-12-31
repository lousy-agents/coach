package evalharness_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/eval/internal/evalharness"
)

// reviewStudyLine is a finished confirmatory line of experiment A1.
func reviewStudyLine() map[string]any {
	sha := strings.Repeat("a", 64)
	claim := func(verdict string) map[string]any {
		return map[string]any{"verdict": verdict, "label": nil, "estimate": 0.6, "low": 0.5, "high": 0.7, "withheld_by": []any{}}
	}
	refuted := claim("refuted")
	refuted["label"] = "no_better"
	return map[string]any{
		"schema_version": "1", "kind": "review_study", "recorded": "2027-03-01", "cell": "review_study:A1",
		"run": map[string]any{
			"schema_version": "1", "run_id": "review-1", "experiment": "A1", "phase": "confirmatory", "state": "complete",
			"protocol":  map[string]any{"id": "coach-vs-blind-review", "sha256": sha},
			"coach":     map[string]any{"version": "v0.18.0", "commit": strings.Repeat("9", 40), "binary_sha256": sha},
			"solver":    map[string]any{"name": "claude-code", "version": "2.1.332", "model": "model-x", "effort": "high"},
			"isolation": "docker_sandbox",
			"records":   map[string]any{"path": "eval/records/review-1", "sha256": sha, "count": 9, "held_back": 0},
			"blocks":    map[string]any{"planned": 1, "finished": 1},
			"arms": []any{map[string]any{
				"arm": "blind", "trials": 1, "excluded": map[string]any{"usage_limit": 1}, "added_ms": 1000,
				"tokens": map[string]any{"uncached_input": 1, "cache_write": 2, "cache_read": 3, "output": map[string]any{"unknown": "killed"}},
			}},
			"claims": map[string]any{
				"speed": claim("supported"), "tokens": claim("inconclusive"), "quality_all": refuted, "quality_inside": claim("supported"),
			},
		},
	}
}

func loadLedgerText(lines ...string) ([]evalharness.LedgerLine, error) {
	path := filepath.Join(GinkgoT().TempDir(), "runs.jsonl")
	Expect(os.WriteFile(path, []byte(strings.Join(lines, "\n")+"\n"), 0o600)).To(Succeed())
	return evalharness.LoadLedger(path)
}

func ledgerText(line map[string]any) string {
	data, err := json.Marshal(line)
	Expect(err).NotTo(HaveOccurred())
	return string(data)
}

var _ = Describe("a review_study ledger line", func() {
	It("validates after the committed ledger's older lines (R16)", func() {
		committed, err := os.ReadFile("../../ledger/runs.jsonl")
		Expect(err).NotTo(HaveOccurred())
		older, err := loadLedgerText(string(committed))
		Expect(err).NotTo(HaveOccurred())

		lines, err := loadLedgerText(strings.TrimSpace(string(committed)), ledgerText(reviewStudyLine()))

		Expect(err).NotTo(HaveOccurred())
		Expect(lines).To(HaveLen(len(older) + 1))
		Expect(lines[len(older)].Kind).To(Equal("review_study"))
	})

	It("validates for a pilot, which makes no claim (R16)", func() {
		line := reviewStudyLine()
		run := line["run"].(map[string]any)
		run["phase"], run["claims"] = "pilot", nil

		_, err := loadLedgerText(ledgerText(line))

		Expect(err).NotTo(HaveOccurred())
	})

	DescribeTable("is refused when it breaks its schema (R16)", func(edit func(run map[string]any), place string) {
		line := reviewStudyLine()
		edit(line["run"].(map[string]any))

		_, err := loadLedgerText(ledgerText(line))

		Expect(err).To(MatchError(ContainSubstring(place)))
	},
		Entry("cached reads left out", func(run map[string]any) {
			delete(run["arms"].([]any)[0].(map[string]any)["tokens"].(map[string]any), "cache_read")
		}, "cache_read"),
		Entry("a null measurement", func(run map[string]any) {
			run["arms"].([]any)[0].(map[string]any)["added_ms"] = nil
		}, "added_ms"),
		Entry("an experiment the study does not have", func(run map[string]any) { run["experiment"] = "C1" }, "experiment"),
		Entry("a claim made from the pilot", func(run map[string]any) { run["phase"] = "pilot" }, "claims"),
		Entry("a claim made from an unfinished run", func(run map[string]any) { run["state"] = "incomplete" }, "claims"),
		Entry("a refutation without its label", func(run map[string]any) {
			run["claims"].(map[string]any)["quality_all"].(map[string]any)["label"] = nil
		}, "label"),
		Entry("a claim left out", func(run map[string]any) { delete(run["claims"].(map[string]any), "quality_inside") }, "quality_inside"),
	)

	It("does not take the shape of an older study run (R16)", func() {
		line := reviewStudyLine()
		line["kind"] = "study"

		_, err := loadLedgerText(ledgerText(line))

		Expect(err).To(HaveOccurred())
	})
})
