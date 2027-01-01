package yamlblock

import (
	"slices"

	"go.yaml.in/yaml/v4"
)

// Mapping is the mapping a block holds.
type Mapping struct {
	root   *yaml.Node
	source *source
	// Aliases counts the aliases in the block.
	Aliases int
}

// Value returns the value of the key name: the last one the mapping gives it, or else the first one a merge key brings.
func (m Mapping) Value(name string) (Value, bool) {
	search := keySearch{name: name, seen: map[*yaml.Node]bool{}}
	search.lookIn(m.root)
	return Value{node: search.found, source: m.source}, search.found != nil
}

// HasRepeatedKey reports whether the mapping gives some key twice, which many YAML parsers refuse. It compares keys that are
// scalars.
func (m Mapping) HasRepeatedKey() bool {
	seen := make(map[string]bool, len(m.root.Content)/2)
	for pair := range slices.Chunk(m.root.Content, 2) {
		key := target(pair[0])
		if key.Kind != yaml.ScalarNode {
			continue
		}
		if seen[key.Value] {
			return true
		}
		seen[key.Value] = true
	}
	return false
}
