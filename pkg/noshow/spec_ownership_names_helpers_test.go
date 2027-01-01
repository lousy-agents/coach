package noshow_test

import (
	"path"
	"slices"
	"strings"

	"github.com/lousy-agents/coach/pkg/noshow"
)

func nestedNameHarnesses(spec noshow.SpecData, file string) []string {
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

func suffixRestricted(spec noshow.SpecData, indicator string) bool {
	return slices.ContainsFunc(spec.Catalog.Locations, func(location noshow.SpecLocation) bool {
		return location.Match == "directory-prefix" && location.FileSuffix != "" && location.Path+"/" == indicator
	})
}

func isNestedName(spec noshow.SpecData, name string) bool {
	return nestedFormat(spec, name) != ""
}

func nestedFormat(spec noshow.SpecData, name string) string {
	for _, nested := range spec.Catalog.NestedInstructionFiles {
		if nested.Name == name {
			return nested.InstructionFormat
		}
	}
	return ""
}
