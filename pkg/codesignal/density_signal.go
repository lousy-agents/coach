package codesignal

import (
	"sort"
	"strconv"

	"github.com/lousy-agents/coach/pkg/semantics"
)

// densitySites are the places in one file that a density rule counts: the first, which anchors the signal, and every
// one of them as a related location.
type densitySites struct {
	first   semantics.Location
	related []ProjectLocation
}

// collectDensitySites orders the sites by position, so the anchor is the first in the file whatever order the findings
// arrived in. It needs at least one finding, which the density gate guarantees.
func collectDensitySites(path string, findings []semantics.Finding) densitySites {
	locations := make([]semantics.Location, 0, len(findings))
	for _, finding := range findings {
		locations = append(locations, finding.Location)
	}
	sort.SliceStable(locations, func(i, j int) bool { return signalLocationLess(locations[i], locations[j]) })
	related := make([]ProjectLocation, 0, len(locations))
	for _, location := range locations {
		related = append(related, ProjectLocation{Path: path, Location: location})
	}
	return densitySites{first: locations[0], related: related}
}

// densityMachineEvidence is the count that reached the threshold and the threshold it reached. They are machine
// evidence, not Evidence, because the fingerprint hashes Evidence: a function added to a flagged file must leave the
// signal what it was.
func densityMachineEvidence(ruleID string, count int) map[string]string {
	return map[string]string{
		"count":     strconv.Itoa(count),
		"threshold": strconv.Itoa(ruleThreshold(ruleID, densityGateThreshold)),
	}
}
