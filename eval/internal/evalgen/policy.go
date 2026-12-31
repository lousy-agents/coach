package evalgen

import (
	_ "embed"
	"encoding/json"
)

// selfReviewScript is the block in docs/cli-codesignal.md "### The check", byte for byte; a spec compares them.
//
//go:embed coach-self-review.sh
var selfReviewScript []byte

type policyLayer struct {
	Name     string   `json:"name"`
	Prefixes []string `json:"prefixes"`
}

type policyEdge struct {
	From string `json:"from"`
	To   string `json:"to"`
}

type policy struct {
	SchemaVersion    string        `json:"schema_version"`
	Language         string        `json:"language,omitempty"`
	Roots            []string      `json:"roots"`
	Layers           []policyLayer `json:"layers"`
	ForbiddenImports []policyEdge  `json:"forbidden_imports"`
	RequiredLayer    string        `json:"required_layer,omitempty"`
}

// policyJSON is the policy of a Go program. It requires the second layer on every route from the entry layer to the
// data layer only where the entry is an HTTP handler: Coach reports a review as incomplete when a policy requires a
// layer and it recognises no route handler, so any other program could never pass its own hook.
func policyJSON(layers []string, entry string) []byte {
	required := ""
	if entry == "http_handler" {
		required = layers[1]
	}
	return policyDocument(layers, "internal/", "", required)
}

// policyDocument is the policy of a program whose layers sit under root. It forbids the one pair that has no reverse
// path (the entry layer reaching the data layer). A language is named only where the scan cannot default to it, and a
// required layer only where one is given.
func policyDocument(layers []string, root, language, required string) []byte {
	declared := make([]policyLayer, 0, len(layers))
	for _, name := range layers {
		declared = append(declared, policyLayer{Name: name, Prefixes: []string{root + name}})
	}
	data, _ := json.MarshalIndent(policy{
		SchemaVersion:    "1",
		Language:         language,
		Roots:            []string{"."},
		Layers:           declared,
		ForbiddenImports: []policyEdge{{From: layers[0], To: layers[len(layers)-1]}},
		RequiredLayer:    required,
	}, "", "  ")
	return append(data, '\n')
}
