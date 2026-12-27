package doctor_test

import (
	"strings"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// problemsOf returns what the findings in the rules say is wrong, each once and without what follows for the rule.
func problemsOf(rules []observedRule) map[string]bool {
	seen := map[string]bool{}
	for _, row := range rules {
		for _, finding := range runOnce(doctor.Input{FS: ruleTree(row.Text)}).Findings {
			problem, _, _ := strings.Cut(finding.Problem, ", so ")
			seen[problem] = true
		}
	}
	return seen
}

// expectNoFindingIsWrong checks what the report says of the rule against what Claude Code did with it.
func expectNoFindingIsWrong(report doctor.Report, row observedRule) {
	GinkgoHelper()
	if len(findingsOf(report, unreadRulePaths)) > 0 {
		Expect(row.Always).To(BeTrue(), "loaded for every file")
	}
	for _, finding := range findingsOf(report, unmatchableRulePaths) {
		if strings.HasSuffix(finding.Problem, neverLoads) {
			Expect(row.Always).To(BeFalse())
			Expect(row.Matched).To(BeEmpty())
		}
	}
}
