package policyproposal_test

import (
	"path"

	"github.com/lousy-agents/coach/internal/policyproposal"
)

// source is one source file in dir with one import statement per entry of imports.
func source(dir string, imports ...string) policyproposal.File {
	return policyproposal.File{Path: path.Join(dir, "main.go"), Imports: imports}
}

func forbidden(proposal policyproposal.Proposal) []string {
	var rules []string
	for _, rule := range proposal.Rules {
		rules = append(rules, rule.From+" -> "+rule.To)
	}
	return rules
}

func layerNames(proposal policyproposal.Proposal) []string {
	var names []string
	for _, layer := range proposal.Layers {
		names = append(names, layer.Name)
	}
	return names
}

func ruleBetween(proposal policyproposal.Proposal, from, to string) policyproposal.Rule {
	for _, rule := range proposal.Rules {
		if rule.From == from && rule.To == to {
			return rule
		}
	}
	return policyproposal.Rule{}
}
