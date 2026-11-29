package evalharness

import (
	"fmt"
	"sort"
	"strings"
)

// countMismatch is an expected finding that carries a count and was reported another number of times.
type countMismatch struct {
	finding expectedFinding
	got     int
}

// difference is the expected findings Coach did not report, the reported ones nobody expected, and the expected ones
// with a count that Coach reported another number of times, which includes none.
func difference(expected []expectedFinding, actual []observedFinding) (missing []expectedFinding, unexpected []observedFinding, miscounted []countMismatch) {
	want := map[findingKey]bool{}
	for _, finding := range expected {
		want[finding.key()] = true
	}
	got := map[findingKey]int{}
	for _, finding := range actual {
		got[finding.key()]++
		if !want[finding.key()] {
			unexpected = append(unexpected, finding)
		}
	}
	for _, finding := range expected {
		reported := got[finding.key()]
		switch {
		case finding.Count != nil && reported != *finding.Count:
			miscounted = append(miscounted, countMismatch{finding, reported})
		case finding.Count == nil && reported == 0:
			missing = append(missing, finding)
		}
	}
	return missing, unexpected, miscounted
}

func describe(missing []expectedFinding, unexpected []observedFinding, miscounted []countMismatch, attributes []string) string {
	var parts []string
	for _, finding := range missing {
		parts = append(parts, fmt.Sprintf("missing %s at %s (%s)", finding.RuleID, finding.Path, finding.Subject))
	}
	for _, finding := range unexpected {
		parts = append(parts, fmt.Sprintf("unexpected %s at %s (%s)", finding.RuleID, finding.Path, finding.Subject))
	}
	for _, mismatch := range miscounted {
		finding := mismatch.finding
		parts = append(parts, fmt.Sprintf("%s at %s (%s): expected %d, got %d", finding.RuleID, finding.Path, finding.Subject, *finding.Count, mismatch.got))
	}
	parts = append(parts, attributes...)
	sort.Strings(parts)
	return strings.Join(parts, "; ")
}
