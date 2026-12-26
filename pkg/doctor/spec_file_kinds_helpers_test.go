package doctor_test

import (
	"slices"
	"strings"

	"github.com/lousy-agents/coach/pkg/doctor"
)

// fileKinds are the kinds of agent file the spec data knows, by name, each with the path of a file of that kind: every
// catalog location, every nested instruction file, a package's own rule, and what only a harness's indicator claims.
func fileKinds(spec doctor.SpecData) map[string]string {
	kinds := map[string]string{"rule-nested-claude": "pkg/.claude/rules/team.md", "skill-nested-claude": "pkg/.claude/skills/pdf/SKILL.md", "output-style-claude": ".claude/output-styles/terse.md"}
	for _, location := range spec.Catalog.Locations {
		kinds[location.ID] = fileAt(location)
	}
	for _, nested := range spec.Catalog.NestedInstructionFiles {
		kinds["nested "+nested.Name] = "pkg/" + nested.Name
	}
	for _, indicator := range indicators(spec) {
		if path := fileFor(indicator); !claimedByLocation(spec, path) {
			kinds["indicator "+indicator] = path
		}
	}
	return kinds
}

func indicators(spec doctor.SpecData) []string {
	all := []string{}
	for _, harness := range spec.Harnesses {
		all = append(all, harness.PrimaryIndicators...)
	}
	return all
}

func fileFor(indicator string) string {
	if strings.HasSuffix(indicator, "/") {
		return indicator + "other.txt"
	}
	return indicator
}

func fileAt(location doctor.SpecLocation) string {
	switch {
	case location.Match == "exact":
		return location.Path
	case strings.HasSuffix(location.Path, "/skills"):
		return location.Path + "/pdf/SKILL.md"
	case location.FileSuffix != "":
		return location.Path + "/a" + location.FileSuffix
	}
	return location.Path + "/a.md"
}

func claimedByLocation(spec doctor.SpecData, path string) bool {
	return slices.ContainsFunc(spec.Catalog.Locations, func(location doctor.SpecLocation) bool {
		return path == location.Path || location.Match != "exact" && strings.HasPrefix(path, location.Path+"/") && strings.HasSuffix(path, location.FileSuffix)
	})
}

// filesOfEveryKind returns the paths of fileKinds that are agent files, sorted.
func filesOfEveryKind(spec doctor.SpecData) []string {
	paths := []string{}
	for _, path := range fileKinds(spec) {
		if doctor.IsAgentFile(path) {
			paths = append(paths, path)
		}
	}
	return slices.Compact(sorted(paths))
}
