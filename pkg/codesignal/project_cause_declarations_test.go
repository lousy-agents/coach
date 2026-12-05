package codesignal

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

var (
	goCauseConstant = regexp.MustCompile(`(?m)^\s*(?:const\s+)?(?:Diag|TSGap)\w*\s*=\s*"((?:project|ts)_[a-z0-9_]+)"`)
	tsCauseCode     = regexp.MustCompile(`(?:code:\s*|Code\s*=\s*)"(ts_[a-z0-9_]+)"|"(ts_reference_[a-z_]+|ts_extends_cycle|ts_reachability_[a-z_]+_gap)"`)
)

// declaredCauseCodes are the coverage cause codes the Go backends and the TypeScript sidecar declare in their sources.
func declaredCauseCodes(t *testing.T) []string {
	t.Helper()
	var codes []string
	for _, source := range []struct {
		pattern    string
		expression *regexp.Regexp
	}{
		{"../projectmodel/*.go", goCauseConstant},
		{"../domain/*.go", goCauseConstant},
		{"../../js/semantics/src/project-sidecar/*.ts", tsCauseCode},
	} {
		for _, file := range productionSources(t, source.pattern) {
			codes = appendNewCodes(codes, causeCodesIn(t, file, source.expression))
		}
	}
	return codes
}

func productionSources(t *testing.T, pattern string) []string {
	t.Helper()
	files, err := filepath.Glob(pattern)
	if err != nil || len(files) == 0 {
		t.Fatalf("no sources match %s: %v", pattern, err)
	}
	return slices.DeleteFunc(files, func(file string) bool {
		return strings.HasSuffix(file, "_test.go") || strings.HasSuffix(file, ".test.ts")
	})
}

func causeCodesIn(t *testing.T, file string, expression *regexp.Regexp) []string {
	t.Helper()
	source, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	var codes []string
	for _, match := range expression.FindAllStringSubmatch(string(source), -1) {
		codes = append(codes, slices.DeleteFunc(match[1:], func(code string) bool { return code == "" })...)
	}
	return codes
}

func appendNewCodes(codes, found []string) []string {
	for _, code := range found {
		if !slices.Contains(codes, code) {
			codes = append(codes, code)
		}
	}
	return codes
}

func TestEveryDeclaredCoverageCauseHasAScope(t *testing.T) {
	for _, code := range declaredCauseCodes(t) {
		if _, listed := ProjectCauseKindOf(code); !listed {
			t.Errorf("%s is declared as a coverage cause but projectCauses does not say which rules it degrades", code)
		}
	}
}

func TestTheCauseTableListsOnlyCodesABackendDeclares(t *testing.T) {
	declared := declaredCauseCodes(t)
	for _, code := range ProjectCauseCodes() {
		if !slices.Contains(declared, code) {
			t.Errorf("projectCauses lists %s, which no backend declares", code)
		}
	}
}
