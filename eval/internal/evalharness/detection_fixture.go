package evalharness

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"github.com/lousy-agents/coach/eval/internal/evalmanifest"
)

// detectionFixtureKind is the kind of manifest eval-detection reads (design section 11).
const detectionFixtureKind = "detection_fixture"

// detectionFixture is one cached fixture: the rows its manifest declares, and the base and mutated trees they are judged on.
type detectionFixture struct {
	id, language, base, mutated string
	// baseSHA and mutatedSHA are the commits the manifest says the trees make, or empty when it does not say.
	baseSHA, mutatedSHA string
	rows                []evalmanifest.Row
}

func (f detectionFixture) typeScript() bool { return f.language != "go" }

// scanLanguage is the language coach is told the project is in: typescript and tsx are both read by its TypeScript backend.
func (f detectionFixture) scanLanguage() string {
	if f.typeScript() {
		return "typescript"
	}
	return ""
}

func loadDetectionFixtures(root, repo string) ([]detectionFixture, error) {
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil, fmt.Errorf("the fixtures directory %s cannot be read: %v", root, err)
	}
	var fixtures []detectionFixture
	for _, entry := range entries {
		if entry.IsDir() {
			fixture, err := loadDetectionFixture(filepath.Join(root, entry.Name()), repo)
			if err != nil {
				return nil, err
			}
			fixtures = append(fixtures, fixture)
		}
	}
	if len(fixtures) == 0 {
		return nil, fmt.Errorf("no fixture under %s", root)
	}
	sort.Slice(fixtures, func(i, j int) bool { return fixtures[i].id < fixtures[j].id })
	return fixtures, nil
}

// loadDetectionFixture reads and checks the manifest of the fixture in dir, and finds its two trees.
func loadDetectionFixture(dir, repo string) (detectionFixture, error) {
	name := filepath.Base(dir)
	data, err := os.ReadFile(filepath.Join(dir, "manifest.json"))
	if err != nil {
		return detectionFixture{}, fmt.Errorf("fixture %s: no manifest.json: %v", name, err)
	}
	fixture, err := parseDetectionManifest(name, data)
	if err != nil {
		return detectionFixture{}, err
	}
	fixture.base, fixture.mutated = filepath.Join(dir, "base"), filepath.Join(dir, "mutated")
	for _, tree := range []string{fixture.base, fixture.mutated} {
		if info, err := os.Stat(tree); err != nil || !info.IsDir() {
			return detectionFixture{}, fmt.Errorf("fixture %s: no %s tree", name, filepath.Base(tree))
		}
	}
	if problem := fixture.basisProblem(repo); problem != "" {
		return detectionFixture{}, fmt.Errorf("fixture %s: %s", name, problem)
	}
	return fixture, nil
}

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
	if head.Kind != detectionFixtureKind {
		return detectionFixture{}, fmt.Errorf("fixture %s: kind %q is not %s", name, head.Kind, detectionFixtureKind)
	}
	manifest, err := evalmanifest.Parse(data)
	if err != nil {
		return detectionFixture{}, fmt.Errorf("fixture %s: the manifest does not follow the schema: %v", name, err)
	}
	if len(manifest.Language) != 1 {
		return detectionFixture{}, fmt.Errorf("fixture %s: a fixture is scanned as one language, but lists %d", name, len(manifest.Language))
	}
	for _, row := range manifest.Rows {
		if !isContractRule(row.RuleID) {
			return detectionFixture{}, fmt.Errorf("fixture %s: row %s names %s, which is not a rule of the CLI contract", name, row.RowID, row.RuleID)
		}
	}
	id := head.ID
	if id == "" {
		id = name
	}
	return detectionFixture{id: id, language: manifest.Language[0], baseSHA: head.Source.BaseSHA, mutatedSHA: head.Source.MutatedSHA, rows: manifest.Rows}, nil
}

// basisProblem is the first row's basis that points into docs/ at a file or a heading that does not exist.
func (f detectionFixture) basisProblem(repo string) string {
	for _, row := range f.rows {
		if problem := docsBasisProblem(repo, row.Basis); problem != "" {
			return problem
		}
	}
	return ""
}
