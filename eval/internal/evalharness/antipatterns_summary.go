package evalharness

import "fmt"

func (t *antipatternTable) add(report fixtureReport) {
	t.Fixtures = append(t.Fixtures, report)
	if report.has(resultIncomplete) {
		t.Summary.Incomplete = append(t.Summary.Incomplete, report.ID)
	}
	switch {
	case report.Status == statusNotCovered:
		t.Summary.NotCovered = append(t.Summary.NotCovered, report.ID)
		t.countFailure(report)
	case report.allPass():
		t.Summary.Pass++
	default:
		t.Summary.Fail++
	}
}

func (r fixtureReport) has(result string) bool {
	for _, variant := range r.variants() {
		if variant.report.Result == result {
			return true
		}
	}
	return false
}

func (r fixtureReport) allPass() bool {
	for _, variant := range r.variants() {
		if variant.report.Result != resultPass {
			return false
		}
	}
	return true
}

// countFailure counts a known miss as a failure when one of its variants makes the run exit 1, such as an unexpected incomplete scan.
func (t *antipatternTable) countFailure(report fixtureReport) {
	for _, variant := range report.variants() {
		if !variant.report.ok {
			t.Summary.Fail++
			return
		}
	}
}

// failures is one line for each variant that makes the run exit 1, naming the fixture and the variant.
func (t antipatternTable) failures() []string {
	var lines []string
	for _, report := range t.Fixtures {
		lines = append(lines, report.failureLines()...)
	}
	return lines
}

func (r fixtureReport) failureLines() []string {
	var lines []string
	for _, variant := range r.variants() {
		if !variant.report.ok {
			lines = append(lines, fmt.Sprintf("FAIL %s %s: %s", r.ID, variant.name, variant.report.Detail))
		}
	}
	return lines
}
