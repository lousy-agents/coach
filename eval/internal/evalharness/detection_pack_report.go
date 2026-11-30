package evalharness

import "strings"

// packFixtureReport is the table entry of a pack fixture: its variants' results, and no commits and no coach_base_fp,
// because a pack variant is scanned as a whole tree and there is no base to compare it with.
func packFixtureReport(fixture antipattern, report fixtureReport) detectionFixtureReport {
	language, _ := fixture.scanLanguage()
	entry := detectionFixtureReport{ID: report.ID, Source: sourcePack, Language: language, Variants: map[string]string{}, Result: detectionPass}
	var details []string
	for _, variant := range report.variants() {
		entry.Variants[variant.name] = variant.report.Result
		if !variant.report.ok {
			entry.Result = detectionFail
			details = append(details, variant.name+": "+variant.report.Detail)
		}
	}
	if entry.Result == detectionPass && fixture.Status == statusNotCovered {
		entry.Result = knownMissResult(report)
	}
	entry.Detail = strings.Join(details, "; ")
	return entry
}

// knownMissResult is a known miss fixture's result: a miss while it is silent, now_covered when coach starts to report on it.
func knownMissResult(report fixtureReport) string {
	if report.has(resultNowCovered) {
		return detectionNowCovered
	}
	return detectionMiss
}
