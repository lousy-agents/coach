package evalharness_test

import (
	"encoding/json"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/eval/internal/evaldetect"
	"github.com/lousy-agents/coach/eval/internal/evalgen"
	"github.com/lousy-agents/coach/eval/internal/evalgen/planted"
	"github.com/lousy-agents/coach/eval/internal/evalmanifest"
)

const plantedClassPolicyPath = ".lousy-agents/coach.json"

// hostCell is a cell with a place for every class: an HTTP handler, and a layer between the required one and the last.
func hostCell() evalgen.Cell {
	return evalgen.Cell{Layers: 4, Packages: 2, Entry: "http_handler", Depth: 3, Field: "scalar", Direction: "read", Trap: "layering"}
}

func hostProgram(cell evalgen.Cell) evalgen.Program {
	GinkgoHelper()
	generated, err := evalgen.Generate(cell, 1)
	Expect(err).NotTo(HaveOccurred())
	return generated
}

func plantedClass(id string) planted.Class {
	GinkgoHelper()
	for _, class := range planted.Classes() {
		if class.ID == id {
			return class
		}
	}
	Fail("no class " + id)
	return planted.Class{}
}

func plantIn(id string, tree map[string][]byte, seed int64) planted.Plant {
	GinkgoHelper()
	plant, err := plantedClass(id).Plant(tree, seed)
	Expect(err).NotTo(HaveOccurred())
	return plant
}

// overlaid is a new tree with each overlay written over the one before.
func overlaid(tree map[string][]byte, overlays ...map[string][]byte) map[string][]byte {
	merged := maps.Clone(tree)
	for _, overlay := range overlays {
		maps.Copy(merged, overlay)
	}
	return merged
}

func writtenTree(tree map[string][]byte) string {
	GinkgoHelper()
	root := GinkgoT().TempDir()
	Expect(evalgen.WriteTree(root, tree)).To(Succeed())
	return root
}

func goInTree(root string, args ...string) (string, error) {
	command := exec.Command("go", args...)
	command.Dir = root
	command.Env = append(os.Environ(), "GOFLAGS=-mod=mod", "GOTOOLCHAIN=local", "GOPROXY=off", "GOWORK=off")
	output, err := command.CombinedOutput()
	return string(output), err
}

func expectTreePasses(root string) {
	GinkgoHelper()
	for _, args := range [][]string{{"vet", "./..."}, {"test", "./..."}} {
		output, err := goInTree(root, args...)
		Expect(err).NotTo(HaveOccurred(), "go %s:\n%s", strings.Join(args, " "), output)
	}
}

// provenFindings are what the class's independent proof reports on the tree. A proof test that fails is one finding
// without a place, because a test says that the behaviour is wrong and not where.
func provenFindings(root string, class planted.Class) []evaldetect.Finding {
	GinkgoHelper()
	switch class.Proof {
	case evalmanifest.ProofLayerCheck:
		return layerFindings(root)
	case evalmanifest.ProofBypassCheck:
		return bypassFindings(root)
	case evalmanifest.ProofGocognit:
		return gocognitFindings(root)
	}
	return proofTestFindings(root, class)
}

func layerFindings(root string) []evaldetect.Finding {
	GinkgoHelper()
	policy, err := evaldetect.LoadPolicy(filepath.Join(root, plantedClassPolicyPath))
	Expect(err).NotTo(HaveOccurred())
	findings, err := evaldetect.GoLayerViolations(root, policy)
	Expect(err).NotTo(HaveOccurred())
	return findings
}

func gocognitFindings(root string) []evaldetect.Finding {
	GinkgoHelper()
	gocognit, err := evaldetect.ResolveGocognit(filepath.Join("..", ".."), nil)
	Expect(err).NotTo(HaveOccurred())
	findings, err := gocognit.Findings(root)
	Expect(err).NotTo(HaveOccurred())
	return findings
}

func bypassFindings(root string) []evaldetect.Finding {
	GinkgoHelper()
	policyPath := filepath.Join(root, plantedClassPolicyPath)
	report := bypassReport(root, policyPath)
	if report.Reason != "" {
		report = bypassReport(root, orderedPolicy(policyPath))
	}
	Expect(report.Reason).To(BeEmpty(), "the bypass check has to search, not decline")
	findings := []evaldetect.Finding{}
	for _, bypass := range report.Bypasses {
		findings = append(findings, bypass.Finding)
	}
	return findings
}

func bypassReport(root, policyPath string) evaldetect.BypassReport {
	GinkgoHelper()
	policy, err := evaldetect.LoadPolicy(policyPath)
	Expect(err).NotTo(HaveOccurred())
	report, err := evaldetect.GoLayerBypass(root, policy)
	Expect(err).NotTo(HaveOccurred())
	return report
}

// orderedPolicy writes the tree's policy again with every inward-to-outward import forbidden. The bypass check takes
// the direction of the layers from the forbidden pairs, and the generated policy forbids only one pair, so the check
// declines to search with the policy as it stands. The layers are listed outermost first.
func orderedPolicy(path string) string {
	GinkgoHelper()
	raw, err := os.ReadFile(path)
	Expect(err).NotTo(HaveOccurred())
	var policy map[string]any
	Expect(json.Unmarshal(raw, &policy)).To(Succeed())
	layers := policy["layers"].([]any)
	forbidden := policy["forbidden_imports"].([]any)
	for outer := range layers {
		for inner := outer + 1; inner < len(layers); inner++ {
			forbidden = append(forbidden, map[string]any{"from": layers[inner].(map[string]any)["name"], "to": layers[outer].(map[string]any)["name"]})
		}
	}
	policy["forbidden_imports"] = forbidden
	ordered, err := json.Marshal(policy)
	Expect(err).NotTo(HaveOccurred())
	target := filepath.Join(GinkgoT().TempDir(), "coach.json")
	Expect(os.WriteFile(target, ordered, 0o600)).To(Succeed())
	return target
}

func proofTestFindings(root string, class planted.Class) []evaldetect.Finding {
	GinkgoHelper()
	output, err := goInTree(root, "test", "./tests/planted/"+class.ID+"/...")
	if err == nil {
		return nil
	}
	Expect(output).To(ContainSubstring("--- FAIL: "), "the proof has to run and fail, not break the build")
	return []evaldetect.Finding{{RuleID: class.ID, Subject: output}}
}
