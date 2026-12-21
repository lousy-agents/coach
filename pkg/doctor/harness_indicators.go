package doctor

import (
	"slices"
	"strings"
)

// claimingHarnesses lists the harnesses with an indicator that claims file. A suffix-restricted directory's indicator
// does not claim a nested instruction name, since that harness does not load it.
func (s specData) claimingHarnesses(file string) []string {
	var claiming []string
	nested := s.isNestedName(baseName(file))
	for _, harness := range s.Harnesses {
		if slices.ContainsFunc(harness.PrimaryIndicators, func(indicator string) bool {
			return indicatorClaims(indicator, file) && !(nested && s.isSuffixRestricted(indicator))
		}) {
			claiming = append(claiming, harness.Name)
		}
	}
	return claiming
}

// nestedNameHarnesses lists, for a file in a subdirectory whose name is in nested_instruction_files, the harnesses
// that list that name as an indicator.
func (s specData) nestedNameHarnesses(file string) []string {
	name := baseName(file)
	if !strings.Contains(file, "/") || !s.isNestedName(name) {
		return nil
	}
	var named []string
	for _, harness := range s.Harnesses {
		if slices.Contains(harness.PrimaryIndicators, name) {
			named = append(named, harness.Name)
		}
	}
	return named
}

func indicatorClaims(indicator, file string) bool {
	return file == indicator || (strings.HasSuffix(indicator, "/") && strings.HasPrefix(file, indicator))
}

func (s specData) isSuffixRestricted(indicator string) bool {
	return slices.ContainsFunc(s.Catalog.Locations, func(location catalogLocation) bool {
		return location.Match == matchDirectoryPrefix && location.FileSuffix != "" && location.Path+"/" == indicator
	})
}

func (s specData) isNestedName(name string) bool { return s.nestedFormat(name) != "" }

func (s specData) nestedFormat(name string) string {
	for _, nested := range s.Catalog.NestedInstructionFiles {
		if nested.Name == name {
			return nested.InstructionFormat
		}
	}
	return ""
}
