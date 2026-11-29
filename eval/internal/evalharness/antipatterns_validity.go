package evalharness

import (
	"fmt"
	"strings"

	"github.com/lousy-agents/coach/eval/internal/evalgen"
)

// validity is what a variant of one language must be before it is scanned: a program that builds, so that a silent
// scan is Coach's, and not a broken file's.
type validity interface {
	// check returns the reason the variant in work is not a valid program, or nil.
	check(work string) error
	// projectLanguage is the --project-language the scan is given, or "" for the default, Go.
	projectLanguage() string
}

type goValidity struct{}

func (goValidity) check(work string) error {
	output, err := runIn(work, []string{"GOFLAGS=-mod=mod", "GOTOOLCHAIN=local", "GOPROXY=off", "GOWORK=off"}, "", "go", "vet", "./...")
	if err != nil {
		return fmt.Errorf("go vet failed: %v: %s", err, strings.TrimSpace(output))
	}
	return nil
}

func (goValidity) projectLanguage() string { return "" }

// typeScriptValidity type-checks a variant with the pinned compiler, which the variant's tsconfig.json configures.
type typeScriptValidity struct{ tools evalgen.TypeScriptTools }

func (v typeScriptValidity) check(work string) error {
	output, err := runIn(work, nil, "", v.tools.TSC, "-p", ".")
	if err != nil {
		return fmt.Errorf("tsc failed: %v: %s", err, strings.TrimSpace(output))
	}
	return nil
}

func (typeScriptValidity) projectLanguage() string { return "typescript" }

// validityOf is how the variants of a fixture are checked. tools is nil when no fixture of the run is TypeScript.
func validityOf(fixture antipattern, tools *evalgen.TypeScriptTools) validity {
	if language, _ := fixture.scanLanguage(); language != "go" && tools != nil {
		return typeScriptValidity{tools: *tools}
	}
	return goValidity{}
}

// typeScriptTools finds the pinned compiler when a fixture needs it, and refuses, naming that fixture, when it is not there:
// a TypeScript fixture that went unscanned would read as one that passed.
func typeScriptTools(fixtures []antipattern) (*evalgen.TypeScriptTools, error) {
	for _, fixture := range fixtures {
		if language, _ := fixture.scanLanguage(); language == "go" {
			continue
		}
		tools, err := evalgen.ResolveTypeScriptTools(".")
		if err != nil {
			return nil, fmt.Errorf("fixture %s is TypeScript, which is checked with the pinned compiler (set EVAL_TSC, or run mise run js-install): %v", fixture.ID, err)
		}
		return &tools, nil
	}
	return nil, nil
}
