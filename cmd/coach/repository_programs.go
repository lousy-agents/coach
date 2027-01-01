package main

import (
	"fmt"
	"io"
	"maps"
	"slices"

	"github.com/lousy-agents/coach/internal/codesignalcli/hostpath"
)

// reportRepositoryOnlyTools says which tools coach will not start because only
// the scanned repository offers them, and whether the scan can go on.
func reportRepositoryOnlyTools(confinement hostpath.Confinement, stderr io.Writer) (canScan bool) {
	canScan = true
	for _, tool := range slices.Sorted(maps.Keys(confinement.OnlyInRepository)) {
		fmt.Fprintf(stderr, "coach codesignal: %s is on PATH only inside the scanned repository, or in a directory that links into it (%q), and coach runs no program from there; to use %s, install %s outside the repository\n",
			tool, confinement.OnlyInRepository[tool], tool, tool)
		canScan = canScan && tool != "git"
	}
	return canScan
}
