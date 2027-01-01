package planted

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
)

const policyFile = ".lousy-agents/coach.json"

// layerPolicy is the part of a repository's layer policy that the layer classes read.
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

// goesAround is true for a way in from the first layer that starts behind the required one.
func (p layerPolicy) goesAround(from, to int) bool {
	required := p.required()
	return required >= 0 && from >= 0 && to >= 0 && from != required && to != required &&
		p.outside(from, required) && p.outside(required, to)
}

// required is the position of the required layer, or -1.
func (p layerPolicy) required() int {
	for index, layer := range p.Layers {
		if layer.Name == p.RequiredLayer {
			return index
		}
	}
	return -1
}

// outside is true when the first layer is the outer one of the two: only the import from the second to the first is
// forbidden or, when the policy forbids both or neither, the first is listed earlier.
func (p layerPolicy) outside(first, second int) bool {
	if p.forbids(second, first) != p.forbids(first, second) {
		return p.forbids(second, first)
	}
	return first < second
}
