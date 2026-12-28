package doctor

import (
	"maps"
	"slices"
)

// CatalogClaims and CatalogOwner are IsAgentFile and HarnessOf by the whole catalog, for every path.
func CatalogClaims(file string) bool  { return mustBuiltinSpec().claimsAgentFile(file) }
func CatalogOwner(file string) string { return mustBuiltinSpec().claimedBy(file) }

// SpecPaths are the paths in the catalog, the harnesses' indicators and the names claimed in any folder.
func SpecPaths() []string {
	spec := mustBuiltinSpec()
	return append(spec.anchorPaths(), slices.Collect(maps.Keys(spec.claimable.names))...)
}
