package doctor

import (
	"cmp"
	"strings"
)

var (
	severityRank   = map[Severity]int{SeverityCritical: 0, SeverityHigh: 1, SeverityMedium: 2, SeverityLow: 3, SeverityInfo: 4}
	confidenceRank = map[Confidence]int{ConfidenceHigh: 0, ConfidenceMedium: 1, ConfidenceLow: 2}
)

// compareFindings orders findings by priority, blocking first, then by severity and confidence (OQ-19), then by path,
// range, rule id and id, comparing strings as UTF-8 bytes (AC-2.6). A finding about a whole file comes before those
// inside it.
func compareFindings(a, b Finding) int {
	return cmp.Or(
		compareBlocking(a.Blocking, b.Blocking),
		cmp.Compare(severityRank[a.Severity], severityRank[b.Severity]),
		cmp.Compare(confidenceRank[a.Confidence], confidenceRank[b.Confidence]),
		strings.Compare(a.Path, b.Path),
		compareRanges(a.Range, b.Range),
		strings.Compare(a.RuleID, b.RuleID),
		strings.Compare(a.ID, b.ID),
	)
}

// compareLocations orders findings by path, then range, no range first, as built-in checks meet them in a walk.
func compareLocations(a, b Finding) int {
	return cmp.Or(strings.Compare(a.Path, b.Path), compareRanges(a.Range, b.Range))
}

func compareBlocking(a, b bool) int {
	switch {
	case a == b:
		return 0
	case a:
		return -1
	}
	return 1
}

func compareRanges(a, b *Range) int {
	switch {
	case a == nil && b == nil:
		return 0
	case a == nil:
		return -1
	case b == nil:
		return 1
	}
	return cmp.Or(cmp.Compare(a.StartLine, b.StartLine), cmp.Compare(a.StartColumn, b.StartColumn),
		cmp.Compare(a.EndLine, b.EndLine), cmp.Compare(a.EndColumn, b.EndColumn))
}
