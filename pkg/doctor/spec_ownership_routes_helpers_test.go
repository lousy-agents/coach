package doctor_test

import (
	"cmp"
	"path"
	"slices"
	"strings"

	"github.com/lousy-agents/coach/pkg/doctor"
)

// isAdditionalClaudeMemoryFile reports a claude-md instruction outside the catalog's own locations: a .md file below
// a subdirectory's own .claude/rules/, or a Claude memory name no instruction location loads.
func isAdditionalClaudeMemoryFile(spec doctor.SpecData, file string) bool {
	claudeName := strings.Contains(file, "/") && nestedFormat(spec, path.Base(file)) == "claude-md"
	return (isNestedClaudeRule(file) || claudeName) && !loadedByInstructionLocation(spec, file)
}

func isNestedClaudeRule(file string) bool {
	segments := strings.Split(file, "/")
	for index := 1; index+2 < len(segments); index++ {
		if segments[index] == ".claude" && segments[index+1] == "rules" {
			return strings.HasSuffix(file, ".md")
		}
	}
	return false
}

func loadedByInstructionLocation(spec doctor.SpecData, file string) bool {
	return slices.ContainsFunc(spec.Catalog.Locations, func(location doctor.SpecLocation) bool {
		return location.InstructionFormat != "" && locationLoads(location, file)
	})
}

func locationLoads(location doctor.SpecLocation, file string) bool {
	if location.Match == "exact" {
		return file == location.Path
	}
	below, under := strings.CutPrefix(file, location.Path+"/")
	suffix := cmp.Or(location.FileSuffix, ".md")
	deep := location.IncludeSubdirectories != nil && *location.IncludeSubdirectories
	return under && strings.HasSuffix(file, suffix) && (deep || !strings.Contains(below, "/"))
}

// excludedBySuffix reports a file below a suffix-restricted directory that lacks the suffix, belongs to no location
// and is not a nested instruction name: the harness that owns the directory does not load it.
func excludedBySuffix(spec doctor.SpecData, file string) bool {
	if isNestedName(spec, path.Base(file)) || slices.ContainsFunc(spec.Catalog.Locations, func(location doctor.SpecLocation) bool {
		return locationMatches(location, file)
	}) {
		return false
	}
	return slices.ContainsFunc(spec.Catalog.Locations, func(location doctor.SpecLocation) bool {
		return location.Match == "directory-prefix" && location.FileSuffix != "" &&
			strings.HasPrefix(file, location.Path+"/")
	})
}

func locationMatches(location doctor.SpecLocation, file string) bool {
	if file == location.Path {
		return true
	}
	return location.Match == "directory-prefix" && strings.HasPrefix(file, location.Path+"/") &&
		strings.HasSuffix(file, location.FileSuffix)
}
