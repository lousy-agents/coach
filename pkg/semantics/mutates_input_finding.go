package semantics

import (
	"sort"

	"github.com/lousy-agents/coach/pkg/semantics/internal/engine"
)

const hiddenMutationConfidence = "medium"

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
func (g *mutatesInputFindings) record(findings []Finding, group mutatesInputGroup, funcName string, site engine.Node, shape resultShape) []Finding {
	if *g == nil {
		*g = mutatesInputFindings{}
	}
	loc := locationFromNode(site)
	index, found := (*g)[group]
	if !found {
		(*g)[group] = len(findings)
		return append(findings, newMutatesInputFinding(funcName, group.paramName, loc, shape))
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
func newMutatesInputFinding(funcName, paramName string, first Location, shape resultShape) Finding {
	return Finding{
		Kind:             "mutates_input",
		Name:             funcName + ":" + paramName,
		Location:         first,
		RelatedLocations: []Location{first},
		Confidence:       hiddenMutationConfidence,
		Evidence:         "writes through parameter " + paramName,
		Recommendation:   hiddenMutationAdvice(shape, paramName),
		SuggestedSkill:   "refactor-hidden-mutation",
	}
}

// asDeclaredOutParameterFinding lowers finding's confidence and replaces its
// advice for a mutation of a declared out-parameter of a void function: the
// caller cannot be told to return a value the function's own signature
// forbids it to return, and the signature already says the parameter is an
// output. It is still reported; only how sure the finding is, and what it
// suggests, change.
func asDeclaredOutParameterFinding(finding Finding, param string) Finding {
	finding.Confidence = "low"
	finding.Recommendation = declaredOutParameterAdvice(param)
	return finding
}

// asHiddenMutationFinding gives finding the confidence and advice of a mutation that is not a declared output. A
// declared output belongs to a void function, so the advice is that of a write that is the function's only effect.
func asHiddenMutationFinding(finding Finding, param string) Finding {
	finding.Confidence = hiddenMutationConfidence
	finding.Recommendation = hiddenMutationAdvice(resultShapeNone, param)
	return finding
}
