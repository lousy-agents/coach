package doctor_test

import (
	"path"
	"slices"

	"github.com/lousy-agents/coach/pkg/doctor"
)

const sharedHarness = "shared"

// specOwner is a reference model of docs/doctor/spec.md's "Which harness a file belongs to", run over the spec
// data, so the documented order is pinned by rows before the library implements it. It returns "" for no harness.
func specOwner(spec doctor.SpecData, file string) string {
	if isAdditionalClaudeMemoryFile(spec, file) {
		return "claude"
	}
	owner := soleOwner(claimingHarnesses(spec, file))
	if owner == "" {
		owner = soleOwner(nestedNameHarnesses(spec, file))
	}
	if excludedBySuffix(spec, file) {
		return ""
	}
	return owner
}

// harnessesInUse lists the harnesses a tree of files puts in use: those that own at least one file. shared and no
// harness put none in use.
func harnessesInUse(spec doctor.SpecData, files []string) []string {
	inUse := []string{}
	for _, file := range files {
		owner := specOwner(spec, file)
		if owner != "" && owner != sharedHarness && !slices.Contains(inUse, owner) {
			inUse = append(inUse, owner)
		}
	}
	slices.Sort(inUse)
	return inUse
}

func soleOwner(harnesses []string) string {
	switch len(harnesses) {
	case 0:
		return ""
	case 1:
		return harnesses[0]
	default:
		return sharedHarness
	}
}

// claimingHarnesses lists the harnesses with an indicator that claims the file. A suffix-restricted directory's
// indicator does not claim a nested instruction name, since that harness does not load it.
func claimingHarnesses(spec doctor.SpecData, file string) []string {
	var claiming []string
	for _, harness := range spec.Harnesses {
		if slices.ContainsFunc(harness.PrimaryIndicators, func(indicator string) bool {
			return indicatorClaims(indicator, file) && !(isNestedName(spec, path.Base(file)) && suffixRestricted(spec, indicator))
		}) {
			claiming = append(claiming, harness.Name)
		}
	}
	return claiming
}
