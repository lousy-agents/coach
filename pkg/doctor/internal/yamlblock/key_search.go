package yamlblock

import (
	"slices"

	"go.yaml.in/yaml/v4"
)

// keySearch looks for the value of the key name. A mapping node holds its keys and their values by turns. A mapping looked
// through once holds nothing new the second time, so merges of merges cost no more than the block is long.
type keySearch struct {
	name  string
	seen  map[*yaml.Node]bool
	found *yaml.Node
}

// lookIn looks in n, and in what n merges when n itself does not have the key.
func (s *keySearch) lookIn(n *yaml.Node) {
	if n.Kind != yaml.MappingNode || s.seen[n] {
		return
	}
	s.seen[n] = true
	for pair := range slices.Chunk(n.Content, 2) {
		if key := target(pair[0]); key.Kind == yaml.ScalarNode && key.Value == s.name {
			s.found = pair[1]
		}
	}
	for pair := range slices.Chunk(n.Content, 2) {
		if s.found == nil && target(pair[0]).Value == "<<" {
			s.lookInMerged(target(pair[1]))
		}
	}
}

func (s *keySearch) lookInMerged(merged *yaml.Node) {
	if merged.Kind != yaml.SequenceNode {
		s.lookIn(merged)
		return
	}
	for _, item := range merged.Content {
		if s.found == nil {
			s.lookIn(target(item))
		}
	}
}
