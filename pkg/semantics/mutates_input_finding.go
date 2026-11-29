package semantics

import (
	"sort"

	"github.com/lousy-agents/coach/pkg/semantics/internal/engine"
)

// mutatesInputGroup identifies the finding a write belongs to: the declaration that holds it and the parameter it
// writes through. The function name is not part of it, because two methods of one name on different receivers, and
// two anonymous functions under one holder, share a name.
type mutatesInputGroup struct {
	declaration uint
	paramName   string
}

// mutatesInputFindings folds every write through one parameter of one declaration into one "mutates_input" Finding,
// kept at the position in the findings slice where its first write was seen.
type mutatesInputFindings map[mutatesInputGroup]int

// record adds the write at site to its group's finding, creating the finding when the group has none. A write at a
// span the group already holds is not added twice.
func (g *mutatesInputFindings) record(findings []Finding, group mutatesInputGroup, funcName string, site engine.Node) []Finding {
	if *g == nil {
		*g = mutatesInputFindings{}
	}
	loc := locationFromNode(site)
	index, found := (*g)[group]
	if !found {
		(*g)[group] = len(findings)
		return append(findings, newMutatesInputFinding(funcName, group.paramName, loc))
	}
	finding := &findings[index]
	if holdsSpan(finding.RelatedLocations, loc) {
		return findings
	}
	finding.RelatedLocations = append(finding.RelatedLocations, loc)
	sort.SliceStable(finding.RelatedLocations, func(i, j int) bool {
		return finding.RelatedLocations[i].StartByte < finding.RelatedLocations[j].StartByte
	})
	finding.Location = finding.RelatedLocations[0]
	return findings
}

func holdsSpan(locations []Location, loc Location) bool {
	for _, held := range locations {
		if held.StartByte == loc.StartByte && held.EndByte == loc.EndByte {
			return true
		}
	}
	return false
}

// newMutatesInputFinding builds a "mutates_input" Finding for writes through parameter paramName within
// function/method funcName, located at its first write. Its Evidence does not name a write, so that adding a write
// to a function that is already reported leaves the finding's identity as it was.
func newMutatesInputFinding(funcName, paramName string, first Location) Finding {
	return Finding{
		Kind:             "mutates_input",
		Name:             funcName + ":" + paramName,
		Location:         first,
		RelatedLocations: []Location{first},
		Confidence:       "medium",
		Evidence:         "writes through parameter " + paramName,
		Recommendation:   "Return a copy instead of mutating the caller's value, or document/rename this function to make the in-place mutation explicit.",
		SuggestedSkill:   "refactor-hidden-mutation",
	}
}
