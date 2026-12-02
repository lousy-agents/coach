package domain

import (
	"sort"
	"strings"
)

// LayerMembership counts a revision's project files under the configured roots
// and how many of them no declared layer contains. It describes reach only:
// code outside every layer is not evaluated by the layer rules, and this says
// how much of it there is. It is information, not a finding.
type LayerMembership struct {
	AnalyzedFiles      int `json:"analyzed_files"`
	FilesOutsideLayers int `json:"files_outside_layers"`

	// OutsideFiles names the keys outside every layer when there are few enough to name; it stays off the wire, because the
	// text wording is the only reader.
	OutsideFiles []string `json:"-"`
}

// LayerPrefixContains reports whether key lies at or under prefix. The
// prefix "." contains every key. It is the single definition of layer
// membership, shared by the layer rules, the layer-bypass search, config
// authoring, and LayerMembership, so the count agrees with what the rules
// evaluate.
func LayerPrefixContains(prefix, key string) bool {
	return prefix == "." || key == prefix || strings.HasPrefix(key, prefix+"/")
}

// NewLayerMembership counts keys that no prefix contains. A key is the unit
// a layer rule matches: a package directory for Go, a file path for
// TypeScript. Each analyzed file contributes one key.
func NewLayerMembership(keys []string, prefixes []string) LayerMembership {
	var outside []string
	for _, key := range keys {
		if !AnyLayerPrefixContains(prefixes, key) {
			outside = append(outside, key)
		}
	}
	membership := LayerMembership{AnalyzedFiles: len(keys), FilesOutsideLayers: len(outside)}
	if len(outside) > 0 {
		sort.Strings(outside)
		membership.OutsideFiles = outside[:min(len(outside), OutsideFilesNamedCap)]
	}
	return membership
}

// OutsideFilesNamedCap is the most keys a LayerMembership names, in sorted order; the count says how many more there are.
const OutsideFilesNamedCap = 3

// AnyLayerPrefixContains reports whether any of a layer's prefixes contains key,
// by LayerPrefixContains. A layer is the union of its prefixes, so every
// membership question about a layer is this one.
func AnyLayerPrefixContains(prefixes []string, key string) bool {
	for _, prefix := range prefixes {
		if LayerPrefixContains(prefix, key) {
			return true
		}
	}
	return false
}
