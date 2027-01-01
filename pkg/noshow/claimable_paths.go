package noshow

import (
	"strings"
)

// claimablePaths tells, from a few names alone, most files that no harness claims from those that one may. A full scan
// asks isAgentFile and harnessOf about every file, nearly all of them source files, and going through the whole catalog
// for each took a fifth of a scan of 50,000 entries.
type claimablePaths struct {
	// tops are the first names of the paths in the catalog and of the harnesses' indicators.
	tops map[string]bool
	// names are the file names that are claimed in any folder.
	names map[string]bool
}

func newClaimablePaths(spec specData) claimablePaths {
	c := claimablePaths{tops: map[string]bool{}, names: map[string]bool{skillFileName: true}}
	for _, anchor := range spec.anchorPaths() {
		c.tops[firstName(anchor)] = true
	}
	for _, nested := range spec.Catalog.NestedInstructionFiles {
		c.names[nested.Name] = true
	}
	return c
}

// mayClaim reports false only for a file that isAgentFile and harnessOf decide against.
func (c claimablePaths) mayClaim(file string) bool {
	return c.tops[firstName(file)] || c.names[baseName(file)] || strings.Contains(file, "/.claude/rules/")
}

func firstName(path string) string {
	first, _, _ := strings.Cut(path, "/")
	return first
}
