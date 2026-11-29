package evalharness

import "github.com/lousy-agents/coach/eval/internal/evalmanifest"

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

// basisProblem is the first row's basis that points into docs/ at a file or a heading that does not exist.
func (f detectionFixture) basisProblem(repo string) string {
	for _, row := range f.rows {
		if problem := docsBasisProblem(repo, row.Basis); problem != "" {
			return problem
		}
	}
	return ""
}
