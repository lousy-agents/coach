package doctor_test

import (
	"path"
	"slices"
	"strings"

	"github.com/lousy-agents/coach/pkg/doctor"
)

func nestedNameHarnesses(spec doctor.SpecData, file string) []string {
	if !strings.Contains(file, "/") || !isNestedName(spec, path.Base(file)) {
		return nil
	}
	var named []string
	for _, harness := range spec.Harnesses {
		if slices.Contains(harness.PrimaryIndicators, path.Base(file)) {
			named = append(named, harness.Name)
		}
	}
	return named
}

func indicatorClaims(indicator, file string) bool {
	return file == indicator || (strings.HasSuffix(indicator, "/") && strings.HasPrefix(file, indicator))
}

func suffixRestricted(spec doctor.SpecData, indicator string) bool {
	return slices.ContainsFunc(spec.Catalog.Locations, func(location doctor.SpecLocation) bool {
		return location.Match == "directory-prefix" && location.FileSuffix != "" && location.Path+"/" == indicator
	})
}

func isNestedName(spec doctor.SpecData, name string) bool {
	return nestedFormat(spec, name) != ""
}

func nestedFormat(spec doctor.SpecData, name string) string {
	for _, nested := range spec.Catalog.NestedInstructionFiles {
		if nested.Name == name {
			return nested.InstructionFormat
		}
	}
	return ""
}
