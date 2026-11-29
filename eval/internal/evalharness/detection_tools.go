package evalharness

import (
	"fmt"

	"github.com/lousy-agents/coach/eval/internal/evalgen"
)

// detectionTypeScriptTools finds the pinned compiler when a fixture, seeded or in a pack, is TypeScript, and refuses,
// naming that fixture, when it is not there: a TypeScript fixture that went unscanned would read as one that passed.
func detectionTypeScriptTools(input detectionInput) (*evalgen.TypeScriptTools, error) {
	for _, fixture := range input.seeded {
		if fixture.typeScript() {
			tools, err := resolveFor(fixture.id)
			return &tools, err
		}
	}
	return typeScriptTools(input.packs)
}

func resolveFor(id string) (evalgen.TypeScriptTools, error) {
	tools, err := evalgen.ResolveTypeScriptTools(".")
	if err != nil {
		return evalgen.TypeScriptTools{}, fmt.Errorf("fixture %s is TypeScript, which is scanned with the pinned compiler (set EVAL_TSC, or run mise run js-install): %v", id, err)
	}
	return tools, nil
}
