package doctor_test

import (
	"slices"
	"strings"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// expectRulePathsAsObserved checks which files the report says the rule is for.
func expectRulePathsAsObserved(report doctor.Report, row observedRule) {
	GinkgoHelper()
	if row.Always {
		for _, paths := range report.Facts.RulePaths {
			Expect(paths.Values).To(ContainElement(HaveField("Text", BeElementOf("**", "[**"))), "a pattern for every file")
		}
		return
	}
	if !report.Complete {
		Expect(report.IncompleteCauses).To(ContainElement(HaveField("Code", doctor.NoticeFrontmatterUnparsed)), "doctor says that it cannot tell")
		Expect(report.Facts.RulePaths).To(BeEmpty())
		return
	}
	Expect(report.Facts.RulePaths).To(HaveLen(1))
	if slices.ContainsFunc(report.Findings, func(finding doctor.Finding) bool { return strings.HasSuffix(finding.Problem, neverLoads) }) {
		return
	}
	if first := report.Facts.RulePaths[0].Values[0]; strings.Contains(row.Text, "paths: [") && strings.Count(first.Text, "[") > strings.Count(first.Text, "]") {
		expectReachOfOpenBracket(report, first, row)
		return
	}
	Expect(matchedBy(report.Facts.RulePaths[0].Values, row.Files)).To(Equal(row.Matched))
}

// expectReachOfOpenBracket checks that a rule whose first pattern has a bracket that nothing closes, and no finding, loads for
// some file. Git reads such a bracket otherwise than Claude Code does, so matchedBy cannot stand in for it.
func expectReachOfOpenBracket(report doctor.Report, first doctor.RepositoryText, row observedRule) {
	GinkgoHelper()
	for _, finding := range report.Findings {
		if finding.Subject == first {
			return
		}
	}
	Expect(row.Matched).NotTo(BeEmpty())
}
