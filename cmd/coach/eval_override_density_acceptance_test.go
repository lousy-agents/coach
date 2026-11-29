package main

import (
	"encoding/json"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/pkg/codesignal"
)

var _ = Describe("The eval override build reports the threshold a density rule used (#261)", Ordered, func() {
	var overrideCoach string

	BeforeAll(func() {
		overrideCoach = buildCoachWithTags(evalOverrideBuildTag)
	})

	DescribeTable("in machine_evidence",
		func(ruleID string) {
			repo := repoWithFiles(map[string]string{"nested.go": nestedGoBelowEveryDefaultThreshold})
			override := `{"thresholds":{"` + ruleID + `":1}}`

			stdout, _, exitCode := baselineScanWithOverride(overrideCoach, repo, override)

			Expect(exitCode).To(Equal(0))
			var report codesignal.Report
			Expect(json.Unmarshal(stdout, &report)).To(Succeed())
			var found []codesignal.Signal
			for _, signal := range report.Signals {
				if signal.RuleID == ruleID {
					found = append(found, signal)
				}
			}
			Expect(found).To(HaveLen(1))
			Expect(found[0].MachineEvidence).To(Equal(map[string]string{"count": "1", "threshold": "1"}))
		},
		Entry("structure.constructor_density", "structure.constructor_density"),
		Entry("structure.pointer_return_density", "structure.pointer_return_density"),
	)
})
