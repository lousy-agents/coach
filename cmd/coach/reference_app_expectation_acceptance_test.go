package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func matchingReferenceAppExpectation() referenceAppExpectation {
	var expectation referenceAppExpectation
	expectation.Status = "known_miss"
	expectation.KnownMiss.Reason = "types are not in the snapshot"
	expectation.ExpectedFinding.Source.Handler = "exportUsersHandler"
	expectation.MeasuredOnMain = referenceAppMeasurement{
		RouteRegistrations:         7,
		Signals:                    0,
		StrictExceptionLinePrinted: true,
		CoverageCauses:             map[string]int{"ts_reachability_framework_types_unavailable": 1},
	}
	return expectation
}

func matchingReferenceAppObservation() referenceAppObservation {
	return referenceAppObservation{
		RouteRegistrations: 7,
		CoverageCauses:     map[string]int{"ts_reachability_framework_types_unavailable": 1},
		Text:               "No active CodeSignal findings, but the analysis is incomplete: project analysis did not complete.\n",
		StrictText:         "note: " + referenceAppStrictExemptionLine + "\n",
	}
}

func writeReferenceAppExpectation(document map[string]any) string {
	GinkgoHelper()
	directory := GinkgoT().TempDir()
	data, err := json.Marshal(document)
	Expect(err).NotTo(HaveOccurred())
	Expect(os.WriteFile(filepath.Join(directory, "expected.json"), data, 0o644)).To(Succeed())
	return directory
}

func referenceAppDocument(expectation referenceAppExpectation) map[string]any {
	GinkgoHelper()
	data, err := json.Marshal(expectation)
	Expect(err).NotTo(HaveOccurred())
	var document map[string]any
	Expect(json.Unmarshal(data, &document)).To(Succeed())
	return document
}

func withoutJSONPath(document map[string]any, path string) map[string]any {
	segments := strings.Split(path, ".")
	object := document
	for _, segment := range segments[:len(segments)-1] {
		object = object[segment].(map[string]any)
	}
	delete(object, segments[len(segments)-1])
	return document
}

func referenceAppKeyEntries() []TableEntry {
	var entries []TableEntry
	for _, path := range requiredReferenceAppKeys() {
		entries = append(entries, Entry(path, path))
	}
	return entries
}

var _ = Describe("expected.json is held as the single record of a reference app (#1262, gate 1)", func() {
	When("the loader reads an expected.json", func() {
		It("accepts a document that holds every key", func() {
			loaded, err := loadReferenceAppExpectation(writeReferenceAppExpectation(referenceAppDocument(matchingReferenceAppExpectation())))
			Expect(err).NotTo(HaveOccurred())
			Expect(loaded.MeasuredOnMain.RouteRegistrations).To(Equal(7))
		})

		DescribeTable("rejects it when one key is missing, even though its Go zero value could equal what a scan shows",
			func(path string) {
				directory := writeReferenceAppExpectation(withoutJSONPath(referenceAppDocument(matchingReferenceAppExpectation()), path))
				_, err := loadReferenceAppExpectation(directory)
				Expect(err).To(MatchError(ContainSubstring("lacks " + path)))
			},
			referenceAppKeyEntries(),
		)

		It("rejects an app directory that has no expected.json", func() {
			_, err := loadReferenceAppExpectation(GinkgoT().TempDir())
			Expect(err).To(MatchError(os.ErrNotExist))
		})

		It("rejects a file that is not a JSON object", func() {
			directory := GinkgoT().TempDir()
			Expect(os.WriteFile(filepath.Join(directory, "expected.json"), []byte("[1]"), 0o644)).To(Succeed())
			_, err := loadReferenceAppExpectation(directory)
			Expect(err).To(MatchError(ContainSubstring("not a JSON object")))
		})

		DescribeTable("rejects a value that would make the spec vacuous",
			func(change func(*referenceAppExpectation), want string) {
				expectation := matchingReferenceAppExpectation()
				change(&expectation)
				_, err := loadReferenceAppExpectation(writeReferenceAppExpectation(referenceAppDocument(expectation)))
				Expect(err).To(MatchError(ContainSubstring(want)))
			},
			Entry("a status that is neither known_miss nor reported", func(e *referenceAppExpectation) { e.Status = "fixed" }, "status must be"),
			Entry("a known miss with no reason", func(e *referenceAppExpectation) { e.KnownMiss.Reason = "" }, "known_miss.reason"),
			Entry("a planted handler with no name, which every source path ends with", func(e *referenceAppExpectation) { e.ExpectedFinding.Source.Handler = "" }, "source.handler"),
		)
	})

	When("a scan is compared with the loaded expectation", func() {
		It("finds no deviation where the scan shows what the file records", func() {
			Expect(referenceAppDeviations(matchingReferenceAppExpectation(), matchingReferenceAppObservation())).To(BeEmpty())
		})

		DescribeTable("names the one clause that a single changed observation breaks",
			func(change func(*referenceAppExpectation, *referenceAppObservation), clause string) {
				expectation, observation := matchingReferenceAppExpectation(), matchingReferenceAppObservation()
				change(&expectation, &observation)
				deviations := referenceAppDeviations(expectation, observation)
				Expect(deviations).To(HaveLen(1), "%v", deviations)
				Expect(deviations[0]).To(HavePrefix(clause + ":"))
			},
			Entry("coverage complete where the file says incomplete", func(_ *referenceAppExpectation, o *referenceAppObservation) { o.ProjectCoverageComplete = true }, "project_coverage_complete"),
			Entry("another registration count", func(_ *referenceAppExpectation, o *referenceAppObservation) { o.RouteRegistrations = 6 }, "route_registrations"),
			Entry("a registration searched", func(_ *referenceAppExpectation, o *referenceAppObservation) { o.RouteRegistrationsSearched = 1 }, "route_registrations_searched"),
			Entry("an extra cause", func(_ *referenceAppExpectation, o *referenceAppObservation) {
				o.CoverageCauses["ts_reachability_no_route_sources"] = 1
			}, "coverage_causes"),
			Entry("a cause named twice", func(_ *referenceAppExpectation, o *referenceAppObservation) {
				o.CoverageCauses["ts_reachability_framework_types_unavailable"] = 2
			}, "coverage_causes"),
			Entry("a missing cause", func(_ *referenceAppExpectation, o *referenceAppObservation) { o.CoverageCauses = map[string]int{} }, "coverage_causes"),
			Entry("a signal", func(_ *referenceAppExpectation, o *referenceAppObservation) { o.Signals = 1 }, "signals"),
			Entry("another default exit", func(_ *referenceAppExpectation, o *referenceAppObservation) { o.DefaultExit = 3 }, "exit_default"),
			Entry("another strict exit", func(_ *referenceAppExpectation, o *referenceAppObservation) { o.StrictExit = 3 }, "exit_fail_on_incomplete_coverage"),
			Entry("the exemption line absent where the file says it prints", func(_ *referenceAppExpectation, o *referenceAppObservation) { o.StrictText = "" }, "strict_exception_line_printed"),
			Entry("the exemption line present where the file says it does not", func(e *referenceAppExpectation, _ *referenceAppObservation) {
				e.MeasuredOnMain.StrictExceptionLinePrinted = false
			}, "strict_exception_line_printed"),
			Entry("an unqualified all-clear on incomplete coverage", func(_ *referenceAppExpectation, o *referenceAppObservation) {
				o.Text = "No active CodeSignal findings.\n"
			}, "no_unqualified_all_clear"),
			Entry("the planted handler reported", func(_ *referenceAppExpectation, o *referenceAppObservation) {
				o.ReportedChangeSources = []string{"src/routes/users.ts#exportUsersHandler"}
			}, "planted_bypass"),
			Entry("the planted handler missing from a scan whose file says it is reported", func(e *referenceAppExpectation, o *referenceAppObservation) {
				e.Status = "reported"
				o.ReportedChangeSources = nil
			}, "planted_bypass"),
		)

		It("finds no deviation where a file that records the bypass as reported is scanned and the bypass is reported", func() {
			expectation, observation := matchingReferenceAppExpectation(), matchingReferenceAppObservation()
			expectation.Status = "reported"
			observation.ReportedChangeSources = []string{"src/routes/users.ts#exportUsersHandler"}
			Expect(referenceAppDeviations(expectation, observation)).To(BeEmpty())
		})

		It("allows the plain all-clear when the file records complete coverage", func() {
			expectation, observation := matchingReferenceAppExpectation(), matchingReferenceAppObservation()
			expectation.MeasuredOnMain.ProjectCoverageComplete, observation.ProjectCoverageComplete = true, true
			observation.Text = "No active CodeSignal findings.\n"
			Expect(referenceAppDeviations(expectation, observation)).To(BeEmpty())
		})

		It("does not take a reported change for another handler as the planted one", func() {
			observation := matchingReferenceAppObservation()
			observation.ReportedChangeSources = []string{"src/routes/users.ts#listUsersHandler"}
			Expect(referenceAppDeviations(matchingReferenceAppExpectation(), observation)).To(BeEmpty())
		})
	})
})
