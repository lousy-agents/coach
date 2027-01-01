package main_test

import (
	"encoding/json"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// repositoryMeasures returns the measures of the first repository in a JSON
// object holding a "repositories" array, or nil when it has none.
func repositoryMeasures(object map[string]any, index int) map[string]any {
	repository := object["repositories"].([]any)[index].(map[string]any)
	measures, _ := repository["measures"].(map[string]any)
	return measures
}

var _ = Describe("the report measures coach-eval census records", func() {
	It("records the same measures in the printed summary and the ledger line, and none for a failed scan", func() {
		busyPath, busySHA := censusRepo(goRepoFiles(complexFunctions(2)))
		brokenPath, brokenSHA := censusRepo(goRepoFiles(complexFunctions(1)))
		corpus := writeCorpus(
			corpusRepo{ID: "busy", Path: busyPath, SHA: busySHA, Language: "go"},
			corpusRepo{ID: "broken", Path: brokenPath, SHA: brokenSHA, Language: "go", ProjectConfig: ".lousy-agents/missing.json"},
		)

		outcome, _, outputs := runCensusInto(GinkgoT().TempDir(), corpus, coachBinary())
		Expect(outcome.exitCode).To(Equal(3), outcome.stderr)

		var printed map[string]any
		Expect(json.Unmarshal([]byte(outcome.stdout), &printed)).To(Succeed())
		ledgerRun := jsonLines(outputs.ledger)[0]["run"].(map[string]any)
		for _, run := range []map[string]any{printed, ledgerRun} {
			measures := repositoryMeasures(run, 0)
			Expect(measures).NotTo(BeNil())
			Expect(measures["findings"].(float64)).To(BeNumerically(">=", 2))
			Expect(measures["outside_vendor"]).To(Equal(measures["findings"]))
			Expect(measures["outside_vendor_share"]).To(BeEquivalentTo(1))
			Expect(measures["naming_subject_share"]).To(BeNumerically(">", 0))
			Expect(repositoryMeasures(run, 1)).To(BeNil())
		}
	})
})
