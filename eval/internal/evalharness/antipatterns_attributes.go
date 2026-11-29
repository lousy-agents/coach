package evalharness

import (
	"fmt"
	"strings"
)

// attributeMismatches is one line for each stated attribute of an expected finding that a reported signal of its rule,
// path and subject does not carry. An attribute the expectation does not state is not compared.
func attributeMismatches(expected []expectedFinding, actual []observedFinding) []string {
	var lines []string
	for _, finding := range expected {
		for _, signal := range reportedFor(finding, actual) {
			lines = append(lines, finding.attributeLines(signal)...)
		}
	}
	return lines
}

// reportedFor is the reported signals of the rule, path and subject of an expected finding.
func reportedFor(finding expectedFinding, actual []observedFinding) []observedFinding {
	var reported []observedFinding
	for _, signal := range actual {
		if signal.key() == finding.key() {
			reported = append(reported, signal)
		}
	}
	return reported
}

func (f expectedFinding) attributeLines(signal observedFinding) []string {
	where := fmt.Sprintf("%s at %s (%s)", f.RuleID, f.Path, f.Subject)
	var lines []string
	if f.Confidence != nil && *f.Confidence != signal.Confidence {
		lines = append(lines, fmt.Sprintf("%s confidence: expected %s, got %s", where, *f.Confidence, signal.Confidence))
	}
	if f.Recommendation == nil {
		return lines
	}
	for _, fragment := range f.Recommendation.Contains {
		if !strings.Contains(signal.Recommendation, fragment) {
			lines = append(lines, fmt.Sprintf("%s advice does not contain %q", where, fragment))
		}
	}
	for _, fragment := range f.Recommendation.Excludes {
		if strings.Contains(signal.Recommendation, fragment) {
			lines = append(lines, fmt.Sprintf("%s advice contains %q", where, fragment))
		}
	}
	return lines
}
