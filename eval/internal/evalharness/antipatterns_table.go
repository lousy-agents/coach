package evalharness

import (
	"fmt"

	"github.com/lousy-agents/coach/eval/internal/evalgen"
)

func scanAntipatterns(coach string, fixtures []antipattern, tools *evalgen.TypeScriptTools) (antipatternTable, error) {
	table := antipatternTable{Fixtures: []fixtureReport{}, Summary: antipatternSummary{NotCovered: []string{}, Incomplete: []string{}}}
	for _, fixture := range fixtures {
		report, err := scanFixture(coach, fixture, validityOf(fixture, tools))
		if err != nil {
			return antipatternTable{}, err
		}
		table.add(report)
	}
	return table, nil
}

func scanFixture(coach string, fixture antipattern, valid validity) (fixtureReport, error) {
	if fixture.isFire() {
		return scanFireFixture(coach, fixture, valid)
	}
	bad, err := scanVariant(coach, fixture.dir, joinVariant(fixture.dir, "bad"), valid)
	if err != nil {
		return fixtureReport{}, err
	}
	good, err := scanVariant(coach, fixture.dir, joinVariant(fixture.dir, "good"), valid)
	if err != nil {
		return fixtureReport{}, err
	}
	badReport, goodReport := judge(fixture.Status, fixture.Expect.Bad, bad, fixture.ExpectIncomplete), judge(fixture.Status, fixture.Expect.Good, good, false)
	return fixtureReport{
		ID: fixture.ID, Name: fixture.Name, Source: fixture.Source, Seed: fixture.Seed, Status: fixture.Status,
		Bad: &badReport, Good: &goodReport,
	}, nil
}

func scanFireFixture(coach string, fixture antipattern, valid validity) (fixtureReport, error) {
	scan, err := scanVariant(coach, fixture.dir, joinVariant(fixture.dir, "fire"), valid)
	if err != nil {
		return fixtureReport{}, err
	}
	fire := judge(fixture.Status, fixture.Expect.Fire, scan, fixture.ExpectIncomplete)
	return fixtureReport{ID: fixture.ID, Name: fixture.Name, Source: fixture.Source, Seed: fixture.Seed, Status: fixture.Status, Fire: &fire}, nil
}

func joinVariant(dir, variant string) string { return dir + "/" + variant }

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
