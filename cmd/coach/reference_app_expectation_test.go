package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strings"
)

const referenceAppsRoot = "../../testdata/reference-apps"

const referenceAppStrictExemptionLine = "the strict flag did not fail on unread route handlers in this release"

var referenceAppUnqualifiedAllClear = regexp.MustCompile(`(?m)^No active CodeSignal findings\.$`)

type referenceAppMeasurement struct {
	ProjectCoverageComplete      bool           `json:"project_coverage_complete"`
	RouteRegistrations           int            `json:"route_registrations"`
	RouteRegistrationsSearched   int            `json:"route_registrations_searched"`
	Signals                      int            `json:"signals"`
	ExitDefault                  int            `json:"exit_default"`
	ExitFailOnIncompleteCoverage int            `json:"exit_fail_on_incomplete_coverage"`
	StrictExceptionLinePrinted   bool           `json:"strict_exception_line_printed"`
	CoverageCauses               map[string]int `json:"coverage_causes"`
}

type referenceAppExpectation struct {
	Status          string                  `json:"status"`
	MeasuredOnMain  referenceAppMeasurement `json:"measured_on_main"`
	ExpectedFinding struct {
		Source struct {
			Handler string `json:"handler"`
		} `json:"source"`
	} `json:"expected_finding"`
	KnownMiss struct {
		Reason string `json:"reason"`
	} `json:"known_miss"`
}

// referenceAppObservation is what one scan of a materialized app showed.
type referenceAppObservation struct {
	ProjectCoverageComplete    bool
	RouteRegistrations         int
	RouteRegistrationsSearched int
	Signals                    int
	DefaultExit, StrictExit    int
	CoverageCauses             map[string]int
	Text, StrictText           string
	ReportedChangeSources      []string
}

// requiredReferenceAppKeys lists every JSON path that referenceAppExpectation reads. A path missing from expected.json
// would decode to a Go zero value that can equal what the scan shows, so the loader rejects it instead.
func requiredReferenceAppKeys() []string {
	return jsonKeyPaths(reflect.TypeOf(referenceAppExpectation{}), "")
}

func jsonKeyPaths(structType reflect.Type, prefix string) []string {
	var paths []string
	for i := 0; i < structType.NumField(); i++ {
		name := strings.Split(structType.Field(i).Tag.Get("json"), ",")[0]
		path := prefix + name
		paths = append(paths, path)
		if structType.Field(i).Type.Kind() == reflect.Struct {
			paths = append(paths, jsonKeyPaths(structType.Field(i).Type, path+".")...)
		}
	}
	return paths
}

func jsonPathPresent(document map[string]any, path string) bool {
	current := any(document)
	for _, segment := range strings.Split(path, ".") {
		object, isObject := current.(map[string]any)
		if !isObject {
			return false
		}
		next, found := object[segment]
		if !found || next == nil {
			return false
		}
		current = next
	}
	return true
}

func loadReferenceAppExpectation(appDirectory string) (referenceAppExpectation, error) {
	var expectation referenceAppExpectation
	data, err := os.ReadFile(filepath.Join(appDirectory, "expected.json"))
	if err != nil {
		return expectation, err
	}
	var document map[string]any
	if err := json.Unmarshal(data, &document); err != nil {
		return expectation, fmt.Errorf("expected.json is not a JSON object: %w", err)
	}
	var missing []string
	for _, path := range requiredReferenceAppKeys() {
		if !jsonPathPresent(document, path) {
			missing = append(missing, path)
		}
	}
	if len(missing) > 0 {
		return expectation, fmt.Errorf("expected.json lacks %s", strings.Join(missing, ", "))
	}
	if err := json.Unmarshal(data, &expectation); err != nil {
		return expectation, err
	}
	for _, rejection := range []struct {
		rejected bool
		reason   string
	}{
		{expectation.Status != "known_miss" && expectation.Status != "reported", `status must be "known_miss" or "reported"`},
		{expectation.KnownMiss.Reason == "", "known_miss.reason must say why the bypass is missed, or why it was before it was reported"},
		{expectation.ExpectedFinding.Source.Handler == "", "expected_finding.source.handler must name the planted handler"},
	} {
		if rejection.rejected {
			return expectation, fmt.Errorf("expected.json: %s", rejection.reason)
		}
	}
	return expectation, nil
}

func referenceAppNames() ([]string, error) {
	entries, err := os.ReadDir(referenceAppsRoot)
	if err != nil {
		return nil, err
	}
	var names []string
	for _, entry := range entries {
		if entry.IsDir() {
			names = append(names, entry.Name())
		}
	}
	return names, nil
}

// referenceAppDeviations names each way a scan differs from what expected.json records, one entry per clause.
func referenceAppDeviations(expected referenceAppExpectation, observed referenceAppObservation) []string {
	measured := expected.MeasuredOnMain
	var deviations []string
	differ := func(name string, want, got any) {
		if !reflect.DeepEqual(want, got) {
			deviations = append(deviations, fmt.Sprintf("%s: expected.json has %v, the scan shows %v", name, want, got))
		}
	}
	differ("project_coverage_complete", measured.ProjectCoverageComplete, observed.ProjectCoverageComplete)
	differ("route_registrations", measured.RouteRegistrations, observed.RouteRegistrations)
	differ("route_registrations_searched", measured.RouteRegistrationsSearched, observed.RouteRegistrationsSearched)
	differ("coverage_causes", measured.CoverageCauses, observed.CoverageCauses)
	differ("signals", measured.Signals, observed.Signals)
	differ("exit_default", measured.ExitDefault, observed.DefaultExit)
	differ("exit_fail_on_incomplete_coverage", measured.ExitFailOnIncompleteCoverage, observed.StrictExit)
	differ("strict_exception_line_printed", measured.StrictExceptionLinePrinted, strings.Contains(observed.StrictText, referenceAppStrictExemptionLine))
	if !measured.ProjectCoverageComplete && referenceAppUnqualifiedAllClear.MatchString(observed.Text) {
		deviations = append(deviations, "no_unqualified_all_clear: the text report says the scan is clear while coverage is incomplete")
	}
	handler := expected.ExpectedFinding.Source.Handler
	reported := slices.ContainsFunc(observed.ReportedChangeSources, func(source string) bool { return strings.HasSuffix(source, handler) })
	switch {
	case expected.Status == "known_miss" && reported:
		deviations = append(deviations, "planted_bypass: the scan reports the planted handler, so it is no longer a known miss; update expected.json")
	case expected.Status == "reported" && !reported:
		deviations = append(deviations, "planted_bypass: expected.json says the scan reports the planted handler, and it does not")
	}
	return deviations
}

func coverageCauseCounts(codes []string) map[string]int {
	counts := map[string]int{}
	for _, code := range codes {
		counts[code]++
	}
	return counts
}
