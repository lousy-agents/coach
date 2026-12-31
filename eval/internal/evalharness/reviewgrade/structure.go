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

// structure runs the study's own tools on a tree. None of them is Coach, and none runs code of the tree.
func (g Grader) structure(language, root string) structure {
	policyFile := filepath.Join(root, ".lousy-agents", "coach.json")
	if language == "typescript" {
		return structure{evalmanifest.ProofLayerCheck: withPolicy(policyFile, root, evaldetect.TSLayerViolations)}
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

// skippedLayers finds nothing in a tree whose policy names no layer that calls have to take.
func skippedLayers(policyFile, root string) toolResult {
	policy, required, err := orderedPolicy(policyFile)
	if err != nil || !required {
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

// orderedPolicy is the tree's policy with every import from an inner to an outer layer forbidden as well. The check
// takes the direction of the layers from the forbidden pairs, and a task's policy need not forbid them all. Policies
// list their layers outermost first.
func orderedPolicy(policyFile string) (policy evaldetect.Policy, required bool, err error) {
	raw, err := os.ReadFile(policyFile)
	if err != nil {
		return evaldetect.Policy{}, false, err
	}
	var file struct {
		Layers []struct {
			Name     string   `json:"name"`
			Prefixes []string `json:"prefixes"`
		} `json:"layers"`
		ForbiddenImports []map[string]string `json:"forbidden_imports"`
		RequiredLayer    string              `json:"required_layer"`
	}
	if err := json.Unmarshal(raw, &file); err != nil {
		return evaldetect.Policy{}, false, fmt.Errorf("layer policy: %w", err)
	}
	if file.RequiredLayer == "" {
		return evaldetect.Policy{}, false, nil
	}
	for outer := range file.Layers {
		for _, inner := range file.Layers[outer+1:] {
			file.ForbiddenImports = append(file.ForbiddenImports, map[string]string{"from": inner.Name, "to": file.Layers[outer].Name})
		}
	}
	data, err := json.Marshal(file)
	if err != nil {
		return evaldetect.Policy{}, false, err
	}
	ordered, err := os.CreateTemp("", "review-policy-*.json")
	if err != nil {
		return evaldetect.Policy{}, false, err
	}
	defer func() { _ = os.Remove(ordered.Name()) }()
	_, err = ordered.Write(data)
	if closeErr := ordered.Close(); err != nil || closeErr != nil {
		return evaldetect.Policy{}, false, fmt.Errorf("write layer policy: %w", err)
	}
	policy, err = evaldetect.LoadPolicy(ordered.Name())
	return policy, true, err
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
