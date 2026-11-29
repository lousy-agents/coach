package evalharness

import (
	"fmt"

	"github.com/lousy-agents/coach/eval/internal/evalgen"
)

// detectionTypeScriptTools finds the pinned compiler when a fixture is TypeScript, and refuses, naming that fixture,
// when it is not there: a TypeScript fixture that went unscanned would read as one that passed.
func detectionTypeScriptTools(fixtures []detectionFixture) (*evalgen.TypeScriptTools, error) {
	for _, fixture := range fixtures {
		if !fixture.typeScript() {
			continue
		}
		tools, err := evalgen.ResolveTypeScriptTools(".")
		if err != nil {
			return nil, fmt.Errorf("fixture %s is TypeScript, which is scanned with the pinned compiler (set EVAL_TSC, or run mise run js-install): %v", fixture.id, err)
		}
		return &tools, nil
	}
	return nil, nil
}
