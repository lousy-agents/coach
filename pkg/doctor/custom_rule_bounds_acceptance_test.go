package doctor_test

import (
	"fmt"
	"math"
	"strings"
	"testing/fstest"
	"unicode/utf8"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Bounds on what a custom rule returns (consensus panel round 15, Q5)", func() {
	runFindings := func(limits doctor.Limits, findings ...doctor.Finding) doctor.Report {
		return runOnce(doctor.Input{FS: fstest.MapFS{}, Limits: limits, Rules: []doctor.Rule{fakeRule{id: "acme/check", findings: findings}}})
	}

	When("a finding's problem or remediation holds invalid UTF-8", func() {
		It("replaces each invalid byte with U+FFFD, so the Go report equals its JSON (DR-10)", func() {
			finding := customFinding("a.md")
			finding.Problem, finding.Remediation = "bad \xff problem", "bad \xfe fix"

			report := runFindings(doctor.Limits{}, finding)

			Expect(report.Findings[0].Problem).To(Equal("bad \uFFFD problem"))
			Expect(report.Findings[0].Remediation).To(Equal("bad \uFFFD fix"))
		})
	})

	When("a finding's problem or remediation is longer than 4 KiB", func() {
		It("cuts each at a character boundary and ends it with \"…\", so the whole fits in 4,096 bytes (consensus panel round 16, Q5)", func() {
			finding := customFinding("a.md")
			finding.Problem = strings.Repeat("p", 5000)
			finding.Remediation = strings.Repeat("a", 4092) + "é" + "zzz"

			report := runFindings(doctor.Limits{}, finding)

			Expect(report.Findings[0].Problem).To(Equal(strings.Repeat("p", 4093) + "…"))
			Expect(report.Findings[0].Remediation).To(Equal(strings.Repeat("a", 4092) + "…"))
			Expect(len(report.Findings[0].Remediation)).To(BeNumerically("<=", 4096))
			Expect(utf8.ValidString(report.Findings[0].Remediation)).To(BeTrue())
		})

		It("cuts a problem of 4,097 bytes, the first length over the bound", func() {
			finding := customFinding("a.md")
			finding.Problem = strings.Repeat("p", 4097)

			report := runFindings(doctor.Limits{}, finding)

			Expect(report.Findings[0].Problem).To(Equal(strings.Repeat("p", 4093) + "…"))
		})

		It("repairs invalid UTF-8 before it cuts, so the repaired text stays within the bound", func() {
			finding := customFinding("a.md")
			finding.Problem = strings.Repeat("\xff", 2000)

			report := runFindings(doctor.Limits{}, finding)

			Expect(len(report.Findings[0].Problem)).To(BeNumerically("<=", 4096))
			Expect(report.Findings[0].Problem).To(HaveSuffix("…"))
			Expect(utf8.ValidString(report.Findings[0].Problem)).To(BeTrue())
		})

		It("keeps a problem of exactly 4,096 bytes whole", func() {
			finding := customFinding("a.md")
			finding.Problem = strings.Repeat("p", 4096)

			report := runFindings(doctor.Limits{}, finding)

			Expect(report.Findings[0].Problem).To(Equal(strings.Repeat("p", 4096)))
		})
	})

	When("a finding lists more related locations than max_related_locations", func() {
		It("keeps the first ones and counts the rest in related_locations_left_out, as for a built-in finding", func() {
			finding := customFinding("a.md")
			for i := range 5 {
				finding.RelatedLocations = append(finding.RelatedLocations, doctor.Location{Path: fmt.Sprintf("r%d.md", i)})
			}
			finding.RelatedLocationsLeftOut = 2

			report := runFindings(doctor.Limits{MaxRelatedLocations: 3}, finding)

			Expect(report.Findings[0].RelatedLocations).To(Equal([]doctor.Location{{Path: "r0.md"}, {Path: "r1.md"}, {Path: "r2.md"}}))
			Expect(report.Findings[0].RelatedLocationsLeftOut).To(Equal(4))
			Expect(report.Complete).To(BeTrue())
		})
	})

	When("a finding's related_locations_left_out is so large that adding the cut locations would pass the largest int (review round 2, L1)", func() {
		It("stops at the largest int rather than wrapping to a negative count the contract forbids", func() {
			finding := customFinding("a.md")
			for i := range 20 {
				finding.RelatedLocations = append(finding.RelatedLocations, doctor.Location{Path: fmt.Sprintf("r%d.md", i)})
			}
			finding.RelatedLocationsLeftOut = math.MaxInt

			report := runFindings(doctor.Limits{}, finding)

			Expect(report.Findings[0].RelatedLocations).To(HaveLen(16))
			Expect(report.Findings[0].RelatedLocationsLeftOut).To(Equal(math.MaxInt))
		})
	})

	When("a rule returns more findings than max_findings_per_rule", func() {
		It("keeps the first ones in the report's order, gives one limit-reached notice naming the rule and the count left out, and marks the run incomplete", func() {
			findings := []doctor.Finding{}
			for _, path := range []string{"e.md", "a.md", "d.md", "b.md", "c.md"} {
				findings = append(findings, customFinding(path))
			}

			report := runFindings(doctor.Limits{MaxFindingsPerRule: 3}, findings...)

			Expect(pathsOf(report)).To(Equal([]string{"a.md", "b.md", "c.md"}))
			Expect(report.Notices).To(Equal([]doctor.Notice{{
				Code: doctor.NoticeLimitReached, Path: ".", Incomplete: true,
				Detail: doctor.NoticeDetail{Limit: "max_findings_per_rule", Value: 3, RuleID: "acme/check", Count: 2},
			}}))
			Expect(report.Complete).To(BeFalse())
		})

		It("keeps every finding of a rule exactly at the limit, with no notice", func() {
			report := runFindings(doctor.Limits{MaxFindingsPerRule: 2}, customFinding("a.md"), customFinding("b.md"))

			Expect(report.Findings).To(HaveLen(2))
			Expect(report.Notices).To(BeEmpty())
		})

		It("defaults to 1,000 findings, as inputs.limits states", func() {
			findings := make([]doctor.Finding, 1001)
			for i := range findings {
				findings[i] = customFinding(fmt.Sprintf("f%04d.md", i))
			}

			report := runFindings(doctor.Limits{}, findings...)

			Expect(report.Inputs.Limits.MaxFindingsPerRule).To(Equal(1000))
			Expect(report.Findings).To(HaveLen(1000))
			Expect(report.Notices).To(HaveLen(1))
			Expect(report.Notices[0].Detail.Count).To(Equal(1))
		})

		It("counts only the findings that meet the contract against the limit", func() {
			broken := customFinding("z.md")
			broken.Problem = ""

			report := runFindings(doctor.Limits{MaxFindingsPerRule: 2}, broken, customFinding("a.md"), customFinding("b.md"))

			Expect(report.Findings).To(HaveLen(2))
			Expect(report.Notices).To(HaveLen(1))
			Expect(report.Notices[0].Detail.Reason).To(Equal(doctor.ReasonInvalidFinding))
		})
	})

	When("max_findings_per_rule is negative", func() {
		It("returns an invalid-input error and no report", func() {
			expectInvalidInput(doctor.Input{FS: fstest.MapFS{}, Limits: doctor.Limits{MaxFindingsPerRule: -1}})
		})
	})
})

func pathsOf(report doctor.Report) []string {
	paths := []string{}
	for _, finding := range report.Findings {
		paths = append(paths, finding.Path)
	}
	return paths
}
