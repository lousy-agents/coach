package reviewgrade_test

import (
	"encoding/json"
	"os"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/eval/internal/evalgrade/findingmatch"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewgrade"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewtasks"
)

var _ = Describe("the matcher's error", func() {
	samples := func() []reviewtasks.Task {
		return []reviewtasks.Task{sampleTask("go-sample"), sampleTask("ts-sample")}
	}
	about := func(problem string, line int, category string) reviewgrade.ConstructedFinding {
		made := reviewgrade.ConstructedFinding{Task: "go-sample", Finding: findingmatch.Finding{File: "internal/service/rate.go", Line: line, Category: category, Sentence: "A sentence."}}
		if problem != "" {
			made.About = &problem
		}
		return made
	}

	DescribeTable("counts each kind of wrong decision (R20)",
		func(finding reviewgrade.ConstructedFinding, place, placeAndCategory reviewgrade.MatcherCount) {
			got, err := reviewgrade.MeasureMatcher(studyRules(), samples(), []reviewgrade.ConstructedFinding{finding})

			Expect(err).NotTo(HaveOccurred())
			Expect(got.Place).To(Equal(place))
			Expect(got.PlaceAndCategory).To(Equal(placeAndCategory))
		},
		Entry("a right match is no error", about("p2", 5, "complexity"), reviewgrade.MatcherCount{}, reviewgrade.MatcherCount{}),
		Entry("a finding about nothing planted, at the place of a problem", about("", 5, "other"), reviewgrade.MatcherCount{False: 1}, reviewgrade.MatcherCount{}),
		Entry("a finding about the problem, in another category", about("p2", 5, "other"), reviewgrade.MatcherCount{}, reviewgrade.MatcherCount{Missed: 1}),
		Entry("a finding about the problem, at another place", about("p2", 90, "complexity"), reviewgrade.MatcherCount{Missed: 1}, reviewgrade.MatcherCount{Missed: 1}),
		Entry("a finding about another problem", about("p3", 5, "complexity"), reviewgrade.MatcherCount{False: 1, Missed: 1}, reviewgrade.MatcherCount{False: 1, Missed: 1}),
	)

	It("refuses a finding for a task that it was not given (R20)", func() {
		_, err := reviewgrade.MeasureMatcher(studyRules(), nil, []reviewgrade.ConstructedFinding{about("", 5, "other")})

		Expect(err).To(MatchError(ContainSubstring("go-sample")))
	})

	It("is measured on the 50 constructed findings, 25 in each language (R20)", func() {
		data, err := os.ReadFile("testdata/constructed-findings.json")
		Expect(err).NotTo(HaveOccurred())
		var constructed []reviewgrade.ConstructedFinding
		Expect(json.Unmarshal(data, &constructed)).To(Succeed())

		measured, err := reviewgrade.MeasureMatcher(studyRules(), samples(), constructed)

		Expect(err).NotTo(HaveOccurred())
		Expect(measured.Findings).To(Equal(50))
		report, err := json.Marshal(measured)
		Expect(err).NotTo(HaveOccurred())
		Expect(os.ReadFile("testdata/matcher-error.json")).To(MatchJSON(report))
	})
})
