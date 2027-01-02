package initrepo

import (
	"path"
	"slices"
	"strings"

	"github.com/lousy-agents/coach/internal/codesignalcli/gitrepo"
	"github.com/lousy-agents/coach/internal/codesignalcli/sourcescope"
	"github.com/lousy-agents/coach/internal/policyproposal"
	"github.com/lousy-agents/coach/pkg/projectmodel"
)

// SourceCounts counts the committed source files that are neither tests nor vendored.
func (r *Repository) SourceCounts() (policyproposal.SourceCounts, error) {
	files, _, err := gitrepo.DiscoverTrackedFiles(r.root, r.revision)
	if err != nil {
		return policyproposal.SourceCounts{}, err
	}
	var counts policyproposal.SourceCounts
	for _, file := range files {
		switch {
		case sourcescope.IsTestOnlyPath(file.Path) || vendored(file.Path):
		case path.Ext(file.Path) == ".go" && !notBuilt(file.Path):
			counts.Go++
		case projectmodel.TypeScriptFirstPartySource(".", file.Path):
			counts.TypeScript++
		}
	}
	return counts, nil
}

func vendored(file string) bool {
	return slices.Contains(strings.Split(path.Dir(file), "/"), "vendor")
}
