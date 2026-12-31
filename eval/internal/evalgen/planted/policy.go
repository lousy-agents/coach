package planted

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
)

const policyFile = ".lousy-agents/coach.json"

// layerPolicy is the part of a repository's layer policy that the layer classes read. Layers are listed outermost first.
type layerPolicy struct {
	Layers []struct {
		Name     string   `json:"name"`
		Prefixes []string `json:"prefixes"`
	} `json:"layers"`
	Forbidden     []layerPair `json:"forbidden_imports"`
	RequiredLayer string      `json:"required_layer"`
}

type layerPair struct {
	From string `json:"from"`
	To   string `json:"to"`
}

func readPolicy(tree map[string][]byte) (layerPolicy, error) {
	var policy layerPolicy
	raw, exists := tree[policyFile]
	if !exists {
		return policy, nil
	}
	if err := json.Unmarshal(raw, &policy); err != nil {
		return policy, fmt.Errorf("%s: %w", policyFile, err)
	}
	return policy, nil
}

// layerOf is the position of the layer whose longest prefix holds the directory, or -1.
func (p layerPolicy) layerOf(dir string) int {
	found, longest := -1, -1
	for index, layer := range p.Layers {
		for _, prefix := range layer.Prefixes {
			if (dir == prefix || strings.HasPrefix(dir, prefix+"/")) && len(prefix) > longest {
				found, longest = index, len(prefix)
			}
		}
	}
	return found
}

func (p layerPolicy) forbids(from, to int) bool {
	return from >= 0 && to >= 0 && slices.Contains(p.Forbidden, layerPair{From: p.Layers[from].Name, To: p.Layers[to].Name})
}
