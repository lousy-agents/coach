package doctor

import (
	"cmp"
	"slices"
	"strings"
)

// isAdditionalClaudeMemoryFile reports a claude-md instruction outside the catalog's own locations: a .md file below a
// subdirectory's own .claude/rules/, or a Claude memory name in a subdirectory that no instruction location loads.
func (s specData) isAdditionalClaudeMemoryFile(file string) bool {
	claudeName := strings.Contains(file, "/") && s.nestedFormat(baseName(file)) == "claude-md"
	return (isNestedClaudeRule(file) || claudeName) && !s.loadedByInstructionLocation(file)
}

func (s specData) loadedByInstructionLocation(file string) bool {
	return slices.ContainsFunc(s.Catalog.Locations, func(location catalogLocation) bool {
		return location.InstructionFormat != "" && locationLoads(location, file)
	})
}

func locationLoads(location catalogLocation, file string) bool {
	if location.Match == matchExact {
		return file == location.Path
	}
	below, under := strings.CutPrefix(file, location.Path+"/")
	deep := location.IncludeSubdirectories != nil && *location.IncludeSubdirectories
	return under && strings.HasSuffix(file, cmp.Or(location.FileSuffix, ".md")) && (deep || !strings.Contains(below, "/"))
}
