package policyproposal

import (
	"fmt"
	"strings"
)

// Policy is a proposal in the shape of a schema-version-1 policy file. It has no required_layer: imports do not show
// which layer every handler must pass through.
type Policy struct {
	SchemaVersion    string            `json:"schema_version"`
	Language         string            `json:"language,omitempty"`
	Roots            []string          `json:"roots"`
	Layers           []Layer           `json:"layers,omitempty"`
	ForbiddenImports []ForbiddenImport `json:"forbidden_imports,omitempty"`
}

// ForbiddenImport is one rule as the policy file writes it.
type ForbiddenImport struct {
	From string `json:"from"`
	To   string `json:"to"`
}

// Policy is the proposal as a policy over roots.
func (p Proposal) Policy(roots []string) Policy {
	policy := Policy{SchemaVersion: "1", Roots: roots, Layers: p.Layers}
	for _, rule := range p.Rules {
		policy.ForbiddenImports = append(policy.ForbiddenImports, ForbiddenImport{From: rule.From, To: rule.To})
	}
	return policy
}

// layerNamesFor names each unit after its path. Units are taken in order, so which of two units that would share a
// name gets the number is fixed.
func layerNamesFor(units []string) map[string]string {
	names := make(map[string]string, len(units))
	taken := make(map[string]bool, len(units))
	for _, unit := range units {
		base := strings.ReplaceAll(unit, "/", "-")
		name := base
		for n := 2; taken[name]; n++ {
			name = fmt.Sprintf("%s-%d", base, n)
		}
		names[unit], taken[name] = name, true
	}
	return names
}
