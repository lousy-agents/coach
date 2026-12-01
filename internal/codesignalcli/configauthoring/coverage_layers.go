package configauthoring

import (
	"github.com/lousy-agents/coach/internal/codesignalcli/projectconfig"
	"github.com/lousy-agents/coach/pkg/domain"
)

// matchingSourceFiles returns the files under one of layer's prefixes, in the order given. The prefix "." is the
// repository root, which holds every file.
func matchingSourceFiles(layer projectconfig.Layer, files []string) []string {
	var matched []string
	for _, file := range files {
		if domain.AnyLayerPrefixContains(layer.Prefixes, file) {
			matched = append(matched, file)
		}
	}
	return matched
}
