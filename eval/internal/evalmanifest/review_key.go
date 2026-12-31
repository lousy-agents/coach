package evalmanifest

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
)

// ProofTypeScriptTest is a hidden test of a TypeScript task.
const ProofTypeScriptTest ProofKind = "ts_test"

// ReviewKey is the answer key of one review study task, key/key.json. An agent under test never sees it.
type ReviewKey struct {
	SchemaVersion string `json:"schema_version"`
	// RequestCommand runs the hidden tests of the request: exit 0 when the request is completed, 1 when it is not.
	RequestCommand string            `json:"request_command"`
	Problems       []ReviewProblem   `json:"problems"`
	PreExisting    []PreExistingSite `json:"pre_existing"`
}

// ReviewProblem is a planted problem with the files that plant it and prove it.
type ReviewProblem struct {
	PlantedProblem
	Patch      string `json:"patch"`
	CleanPatch string `json:"clean_patch,omitempty"`
	// ProofCommand exits 0 when the problem is absent and 1 when it is present. A problem that a detector proves has none.
	ProofCommand string `json:"proof_command,omitempty"`
}

// PreExistingSite is a place where an independent detector found a problem before anything was planted.
type PreExistingSite struct {
	Path      string `json:"path"`
	Symbol    string `json:"symbol"`
	RuleID    string `json:"rule_id"`
	StartLine int    `json:"start_line"`
	EndLine   int    `json:"end_line"`
}

// ParseReviewKey reads a key and refuses one that could not be graded.
func ParseReviewKey(data []byte) (ReviewKey, error) {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	var key ReviewKey
	if err := decoder.Decode(&key); err != nil {
		return ReviewKey{}, fmt.Errorf("key.json: %w", err)
	}
	if key.SchemaVersion != "1" {
		return ReviewKey{}, fmt.Errorf("key.json: schema_version %q is not \"1\"", key.SchemaVersion)
	}
	if key.RequestCommand == "" {
		return ReviewKey{}, errors.New("key.json: request_command is missing")
	}
	ids := []string{}
	for _, problem := range key.Problems {
		if slices.Contains(ids, problem.ID) {
			return ReviewKey{}, fmt.Errorf("key.json: problem %q is listed twice", problem.ID)
		}
		ids = append(ids, problem.ID)
		if err := problem.gradable(); err != nil {
			return ReviewKey{}, fmt.Errorf("key.json: problem %q: %w", problem.ID, err)
		}
	}
	return key, nil
}

func (p ReviewProblem) gradable() error {
	if len(p.Sites) == 0 {
		return errors.New("it has no site")
	}
	switch p.Proof {
	case ProofLayerCheck, ProofBypassCheck, ProofGocognit:
		return nil
	case ProofGoTest, ProofTypeScriptTest:
		if p.ProofCommand == "" {
			return errors.New("it is proved by a test and has no proof_command")
		}
		return nil
	}
	return fmt.Errorf("proof %q is not known", p.Proof)
}
