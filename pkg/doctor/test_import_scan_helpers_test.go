package doctor_test

import (
	"strconv"
	"strings"
)

// testModules are the modules outside the standard library that coach's main module already requires and that
// the library's tests may use (AC-9.5, D-7).
var testModules = []string{"github.com/onsi/ginkgo/v2", "github.com/onsi/gomega", "golang.org/x/mod", "golang.org/x/text", libraryImportPath}

// scanTestImports returns one line per test-file import outside the standard library that is not a module coach
// already requires (AC-9.5).
func scanTestImports(root string) []string {
	var violations []string
	for _, source := range goSources(root, true) {
		for _, spec := range source.file.Imports {
			violations = append(violations, testImportViolation(source.rel, importPath(spec))...)
		}
	}
	return violations
}

func testImportViolation(rel, importPath string) []string {
	if isStandardLibrary(importPath) || isTestModule(importPath) {
		return nil
	}
	return []string{rel + " imports " + strconv.Quote(importPath) + ", which coach's tests do not already use"}
}

func isTestModule(importPath string) bool {
	for _, module := range testModules {
		if importPath == module || strings.HasPrefix(importPath, module+"/") {
			return true
		}
	}
	return false
}
