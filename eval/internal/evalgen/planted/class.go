package planted

import (
	"errors"

	"github.com/lousy-agents/coach/eval/internal/evalmanifest"
)

// ErrNoPlace marks a tree that has nowhere for a class's problem.
var ErrNoPlace = errors.New("planted: the tree has no place for the problem")

// Class is one kind of problem that can be planted.
type Class struct {
	ID    string
	Group evalmanifest.ProblemGroup
	Proof evalmanifest.ProofKind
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
		{ID: "forbidden_import", Group: evalmanifest.InsideRules, Proof: evalmanifest.ProofLayerCheck},
		{ID: "skipped_layer", Group: evalmanifest.InsideRules, Proof: evalmanifest.ProofBypassCheck},
		{ID: "cognitive_complexity", Group: evalmanifest.InsideRules, Proof: evalmanifest.ProofGocognit},
		{ID: "parameter_mutation", Group: evalmanifest.InsideRules, Proof: evalmanifest.ProofGoTest},
		{ID: "check_then_act", Group: evalmanifest.InsideRules, Proof: evalmanifest.ProofGoTest},
	}
}

// Plant chooses a place in the tree by seed. The same tree and seed give the same bytes. A tree without a place gives
// an error that matches ErrNoPlace, and the tree is never changed.
func (c Class) Plant(tree map[string][]byte, seed int64) (Plant, error) {
	return Plant{}, errors.New("planted: " + c.ID + " is not implemented")
}
