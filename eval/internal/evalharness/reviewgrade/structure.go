package reviewgrade

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/lousy-agents/coach/eval/internal/evaldetect"
	"github.com/lousy-agents/coach/eval/internal/evalmanifest"
)

// structure is what the tools that only read files found in one tree, by the proof they stand for. A tool that could
// not read the tree has an error instead.
type structure map[evalmanifest.ProofKind]toolResult

type toolResult struct {
	found map[place]evaldetect.Finding
	err   error
}

// place identifies a finding in every version of a tree, so it has no line. For a skipped layer it is where the path
// starts, because an edit in the middle of the path does not make it another problem.
type place struct{ path, subject string }

const policyPath = ".lousy-agents/coach.json"

// structure runs the study's own tools on a tree. None of them is Coach, and none runs code of the tree. The layers are
// those of policyRoot, the tree that the agent started from, because an agent can edit the policy in its own.
func (g Grader) structure(language, root, policyRoot string) structure {
	policyFile := filepath.Join(policyRoot, filepath.FromSlash(policyPath))
	if language == "typescript" {
		return structure{evalmanifest.ProofLayerCheck: typeScriptLayerViolations(policyFile, root)}
	}
	complexity, err := g.Gocognit.Findings(root)
	return structure{
		evalmanifest.ProofLayerCheck:  withPolicy(policyFile, root, evaldetect.GoLayerViolations),
		evalmanifest.ProofBypassCheck: skippedLayers(policyFile, root),
		evalmanifest.ProofGocognit:    resultOf(complexity, err),
	}
}

func resultOf(findings []evaldetect.Finding, err error) toolResult {
	found := map[place]evaldetect.Finding{}
	for _, finding := range findings {
		found[place{finding.Path, finding.Subject}] = finding
	}
	return toolResult{found, err}
}

func withPolicy(policyFile, root string, check func(string, evaldetect.Policy) ([]evaldetect.Finding, error)) toolResult {
	policy, err := evaldetect.LoadPolicy(policyFile)
	if err != nil {
		return toolResult{err: err}
	}
	return resultOf(check(root, policy))
}

// skippedLayers finds nothing in a tree whose policy names no layer that calls have to take, or has that layer import no
// other. A task of the second kind proves a skipped layer with a hidden test, and signature refuses one that relies on
// this check.
func skippedLayers(policyFile, root string) toolResult {
	policy, required, err := orderedPolicy(policyFile)
	if err != nil || !required || policy.RequiredLayerStandsAlone() {
		return toolResult{err: err}
	}
	report, err := evaldetect.GoLayerBypass(root, policy)
	if err != nil {
		return toolResult{err: err}
	}
	if report.Reason != "" {
		return toolResult{err: fmt.Errorf("the skipped-layer check did not search: %s", report.Reason)}
	}
	found := map[place]evaldetect.Finding{}
	for _, bypass := range report.Bypasses {
		found[place{bypass.Path, bypass.Source}] = bypass.Finding
	}
	return toolResult{found: found}
}

// layerPolicy is a tree's .lousy-agents/coach.json.
type layerPolicy struct {
	Layers []struct {
		Name     string   `json:"name"`
		Prefixes []string `json:"prefixes"`
	} `json:"layers"`
	ForbiddenImports []map[string]string `json:"forbidden_imports"`
	RequiredLayer    string              `json:"required_layer"`
}

func readPolicy(policyFile string) (layerPolicy, error) {
	var policy layerPolicy
	raw, err := os.ReadFile(policyFile)
	if err != nil {
		return policy, err
	}
	if err := json.Unmarshal(raw, &policy); err != nil {
		return policy, fmt.Errorf("layer policy: %w", err)
	}
	return policy, nil
}

// orderedPolicy is the tree's policy with every import from an inner to an outer layer forbidden as well. The check
// takes the direction of the layers from the forbidden pairs, and a task's policy need not forbid them all. Policies
// list their layers outermost first.
func orderedPolicy(policyFile string) (ordered evaldetect.Policy, required bool, err error) {
	policy, err := readPolicy(policyFile)
	if err != nil || policy.RequiredLayer == "" {
		return evaldetect.Policy{}, false, err
	}
	for outer := range policy.Layers {
		for _, inner := range policy.Layers[outer+1:] {
			policy.ForbiddenImports = append(policy.ForbiddenImports, map[string]string{"from": inner.Name, "to": policy.Layers[outer].Name})
		}
	}
	data, err := json.Marshal(policy)
	if err != nil {
		return evaldetect.Policy{}, false, err
	}
	dir, err := os.MkdirTemp("", "review-policy-")
	if err != nil {
		return evaldetect.Policy{}, false, err
	}
	defer func() { _ = os.RemoveAll(dir) }()
	file := filepath.Join(dir, "coach.json")
	if err := os.WriteFile(file, data, 0o600); err != nil {
		return evaldetect.Policy{}, false, err
	}
	ordered, err = evaldetect.LoadPolicy(file)
	return ordered, true, err
}

// added are the findings of the result that the other one does not have.
func (r toolResult) added(before toolResult) map[place]evaldetect.Finding {
	added := map[place]evaldetect.Finding{}
	for at, finding := range r.found {
		if _, known := before.found[at]; !known {
			added[at] = finding
		}
	}
	return added
}
