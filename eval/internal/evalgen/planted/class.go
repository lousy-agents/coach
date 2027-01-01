package planted

import (
	"errors"
	"fmt"
	"path"
	"strings"

	"github.com/lousy-agents/coach/eval/internal/evalmanifest"
)

// ErrNoPlace marks a tree that has nowhere for a class's problem.
var ErrNoPlace = errors.New("planted: the tree has no place for the problem")

// Class is one kind of problem that can be planted.
type Class struct {
	ID    string
	Group evalmanifest.ProblemGroup
	Proof evalmanifest.ProofKind
	// drafts is every way to plant the problem in the tree, in an order that depends only on the tree.
	drafts func(survey) []draft
}

// Plant is one planted problem. Planted, Clean and Proof map slash paths to file contents and overlay the tree.
type Plant struct {
	// Planted and Clean hold the same files. They differ only in the problem.
	Planted map[string][]byte
	Clean   map[string][]byte
	// Proof is the hidden test that fails on the planted version and passes on the clean one. It is empty when a
	// detector is the proof.
	Proof   map[string][]byte
	Problem evalmanifest.PlantedProblem
}

// Classes lists the problems of Go trees.
func Classes() []Class {
	return []Class{
		{ID: "forbidden_import", Group: evalmanifest.InsideRules, Proof: evalmanifest.ProofLayerCheck, drafts: forbiddenImports},
		{ID: "skipped_layer", Group: evalmanifest.InsideRules, Proof: evalmanifest.ProofBypassCheck, drafts: skippedLayers},
		{ID: "cognitive_complexity", Group: evalmanifest.InsideRules, Proof: evalmanifest.ProofGocognit, drafts: tangledMerges},
		{ID: "parameter_mutation", Group: evalmanifest.InsideRules, Proof: evalmanifest.ProofGoTest, drafts: changedParameters},
		{ID: "check_then_act", Group: evalmanifest.InsideRules, Proof: evalmanifest.ProofGoTest, drafts: checksBeforeCreate},
	}
}

// Plant chooses a place in the tree by seed. The same tree and seed give the same bytes. A tree without a place gives
// an error that matches ErrNoPlace, and the tree is never changed.
//
// used holds the sites of the problems the task already has. The new problem shares no function with them, whether or
// not the tree already holds them.
func (c Class) Plant(tree map[string][]byte, seed int64, used ...evalmanifest.Site) (Plant, error) {
	surveyed, err := surveyTree(tree)
	if err != nil {
		return Plant{}, fmt.Errorf("planted: %s: %w", c.ID, err)
	}
	places := placesOf(used)
	free := []draft{}
	for _, candidate := range c.drafts(surveyed) {
		if candidate.fits(surveyed, places) {
			free = append(free, candidate)
		}
	}
	if len(free) == 0 {
		return Plant{}, fmt.Errorf("%w: %s", ErrNoPlace, c.ID)
	}
	return c.plant(free[chosen(c.ID, seed, len(free))])
}

func (c Class) plant(from draft) (Plant, error) {
	plant := Plant{Planted: from.version(true), Clean: from.version(false), Proof: map[string][]byte{}}
	proofPath := ""
	if from.proof != nil {
		proofPath = path.Join("tests/planted", c.ID, strings.ReplaceAll(path.Join("in", path.Dir(from.path)), "/", "_")+"_"+strings.ToLower(from.symbol), "proof_test.go")
		plant.Proof[proofPath] = render(from.proof, from.data)
	}
	sites, err := sitesOf(from.path, plant.Planted[from.path], from.symbol, from.wrongImport)
	if err != nil {
		return Plant{}, err
	}
	plant.Problem = evalmanifest.PlantedProblem{
		ID: c.ID + ":" + from.path + ":" + from.symbol, Class: c.ID, Group: c.Group, Language: "go", Proof: c.Proof, ProofPath: proofPath, Sites: sites,
	}
	return plant, nil
}
