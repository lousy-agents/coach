package evalharness

import (
	"encoding/json"
	"fmt"

	"github.com/lousy-agents/coach/eval/internal/evalmanifest"
)

// manifestHead is the members of a manifest that the schema package does not read.
type manifestHead struct {
	ID     string `json:"id"`
	Kind   string `json:"kind"`
	Source struct {
		BaseSHA    string `json:"base_sha"`
		MutatedSHA string `json:"mutated_sha"`
	} `json:"source"`
}

func parseDetectionManifest(name string, data []byte) (detectionFixture, error) {
	var head manifestHead
	if err := json.Unmarshal(data, &head); err != nil {
		return detectionFixture{}, fmt.Errorf("fixture %s: manifest.json is not JSON: %v", name, err)
	}
	if otherManifestKinds[head.Kind] {
		return detectionFixture{}, errOtherKind
	}
	if head.Kind != detectionFixtureKind {
		return detectionFixture{}, fmt.Errorf("fixture %s: kind %q is not %s", name, head.Kind, detectionFixtureKind)
	}
	manifest, err := evalmanifest.Parse(data)
	if err != nil {
		return detectionFixture{}, fmt.Errorf("fixture %s: the manifest does not follow the schema: %v", name, err)
	}
	if err := checkContract(name, manifest); err != nil {
		return detectionFixture{}, err
	}
	id := head.ID
	if id == "" {
		id = name
	}
	return detectionFixture{id: id, language: manifest.Language[0], baseSHA: head.Source.BaseSHA, mutatedSHA: head.Source.MutatedSHA, rows: manifest.Rows}, nil
}

// checkContract refuses a manifest of more than one language, and a row of a rule that is none of the twelve.
func checkContract(name string, manifest evalmanifest.Manifest) error {
	if len(manifest.Language) != 1 {
		return fmt.Errorf("fixture %s: a fixture is scanned as one language, but lists %d", name, len(manifest.Language))
	}
	for _, row := range manifest.Rows {
		if !isContractRule(row.RuleID) {
			return fmt.Errorf("fixture %s: row %s names %s, which is not a rule of the CLI contract", name, row.RowID, row.RuleID)
		}
	}
	return nil
}
