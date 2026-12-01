package projectmodel

import (
	"path"
	"strconv"
	"strings"
)

// The JavaScript family names a test as #281 names a TypeScript one: a *.test or *.spec file of any of the four
// extensions, or any file under a __tests__ or __mocks__ directory. sourcescope's classifier names TypeScript files only
// and is not changed, so this rule applies the JavaScript names itself.
func isJavaScriptTestPath(p string) bool {
	stem := strings.TrimSuffix(path.Base(p), path.Ext(p))
	if strings.HasSuffix(stem, ".test") || strings.HasSuffix(stem, ".spec") {
		return true
	}
	for _, directory := range strings.Split(path.Dir(p), "/") {
		if directory == "__tests__" || directory == "__mocks__" {
			return true
		}
	}
	return false
}

// listedJavaScriptTestSources is the JavaScript test files the projects list that production scope leaves out. It is zero
// under --scope all, where they are counted as any listed JavaScript is.
func listedJavaScriptTestSources(raw []RootScope, rules sourceScope) int {
	if rules.includesTests {
		return 0
	}
	left := map[string]bool{}
	for _, scope := range raw {
		for _, p := range leftOutTests(scope, rules) {
			left[p] = true
		}
	}
	return len(left)
}

// listedJavaScriptTestNote is the informational diagnostic that says production scope left listed JavaScript test files
// out, with the count that goes with it in Coverage.Counts. It is nil when there are none, and never changes `complete`.
func listedJavaScriptTestNote(count int) *Diagnostic {
	if count == 0 {
		return nil
	}
	subject := "1 JavaScript test file that a tsconfig.json lists"
	if count != 1 {
		subject = strconv.Itoa(count) + " JavaScript test files that a tsconfig.json lists"
	}
	return &Diagnostic{
		Code:    DiagTestSourcesListedNotAnalysed,
		Message: "Production scope leaves out " + subject + ", which does not affect this result. Coach analyses TypeScript only, so --scope all would report project coverage incomplete.",
	}
}

func leftOutTests(scope RootScope, rules sourceScope) []string {
	return narrowedTo(scope.ListedJavaScriptPaths, func(p string) bool {
		return isJavaScriptTestPath(p) && !rules.underHiddenDirectory(scope.Root, p)
	})
}
