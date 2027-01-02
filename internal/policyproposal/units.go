package policyproposal

import (
	"slices"
	"strings"
)

var (
	testSupportDirectories = []string{"tests", "test", "__tests__", "mock", "mocks", "testutil", "testutils", "test-utils"}
	generatedTopLevel      = []string{"proto", "docs", "gen"}
	// containerDirectories hold units and are not one.
	containerDirectories = []string{".", "internal", "src", "pkg", "web", "frontend", "web/src", "frontend/src"}
)

// LeftOutOfDerivation is whether a directory holds tests, mocks or generated code, which no rule is derived from.
func LeftOutOfDerivation(dir string) bool {
	segments := strings.Split(dir, "/")
	return slices.Contains(generatedTopLevel, segments[0]) ||
		slices.ContainsFunc(segments, func(s string) bool { return slices.Contains(testSupportDirectories, s) })
}

// unitsOf is the units the files belong to, sorted. Of two nested units only the outer one stays, so layer prefixes
// never overlap.
func unitsOf(files []File) []string {
	divided := layoutOf(files)
	var candidates []string
	for _, file := range files {
		if unit, ok := divided.unitFor(file); ok {
			candidates = append(candidates, unit)
		}
	}
	slices.Sort(candidates)
	candidates = slices.Compact(candidates)
	return slices.DeleteFunc(slices.Clone(candidates), func(unit string) bool {
		return slices.ContainsFunc(candidates, func(outer string) bool { return strings.HasPrefix(unit, outer+"/") })
	})
}

// unitOf is the unit a directory belongs to by its own path: its first segment, or more below a directory that only
// holds other parts of a project.
func unitOf(dir string) (string, bool) {
	if slices.Contains(containerDirectories, dir) {
		return "", false
	}
	segments := strings.Split(dir, "/")
	depth := unitDepth(segments)
	if depth < len(segments) && segments[depth-1] == "modules" {
		depth++
	}
	if segments[depth-1] == "modules" {
		return "", false
	}
	return strings.Join(segments[:depth], "/"), true
}

func unitDepth(segments []string) int {
	switch {
	case len(segments) == 1:
		return 1
	case (segments[0] == "web" || segments[0] == "frontend") && len(segments) > 2:
		return 3
	case slices.Contains(containerDirectories, segments[0]):
		return 2
	default:
		return 1
	}
}

func (g unitGraph) unitHolding(dir string) (string, bool) {
	for _, unit := range g.units {
		if within(dir, unit) {
			return unit, true
		}
	}
	return "", false
}

func within(dir, unit string) bool {
	return dir == unit || strings.HasPrefix(dir, unit+"/")
}
