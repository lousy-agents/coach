package evalharness

import (
	"errors"
	"fmt"
	"os"
	"slices"

	"github.com/lousy-agents/coach/eval/internal/evalgen"
)

// loadPackFixtures reads every named pack with the loader of eval-antipatterns, so that a fixture is judged by the same
// rules in both commands: its expect.json, the manifest schema and the basis pointers.
func loadPackFixtures(packs []string, repo string) ([]antipattern, error) {
	var fixtures []antipattern
	for _, pack := range packs {
		if info, err := os.Stat(pack); err != nil || !info.IsDir() {
			return nil, fmt.Errorf("the pack %s cannot be read as a directory of fixtures", pack)
		}
		loaded, err := loadAntipatterns(pack, repo)
		if err != nil {
			return nil, err
		}
		fixtures = append(fixtures, loaded...)
	}
	return fixtures, nil
}

// scanPack scans the pack fixtures with coach as eval-antipatterns does. Coach failing on one is the run's exit 3, and any
// other failure, such as a variant that does not build, is an input that cannot be used.
func scanPack(coach string, fixtures []antipattern, tools *evalgen.TypeScriptTools) (antipatternTable, error) {
	table, err := scanAntipatterns(coach, fixtures, tools)
	var failed coachRunError
	switch {
	case errors.As(err, &failed):
		return antipatternTable{}, coachFailed("%s", failed.message)
	case err != nil:
		return antipatternTable{}, unusable("%v", err)
	}
	return table, nil
}

// hasTypeScript says that a pack fixture is not Go.
func hasTypeScript(fixtures []antipattern) bool {
	return slices.ContainsFunc(fixtures, func(fixture antipattern) bool {
		language, _ := fixture.scanLanguage()
		return language != "go"
	})
}
