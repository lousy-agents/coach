package projectmodel

import (
	"errors"
	"fmt"
	"io/fs"
	"path"

	"golang.org/x/mod/modfile"

	"github.com/lousy-agents/coach/pkg/semantics"
)

// analyzeGoSources reads the files of allFiles in order, under the budgets, analyses them on up to workers
// goroutines, and reports them in the order of allFiles whatever the order the workers finish in. The budgets are
// applied while the files are read, one after another, so the files that are dropped, and the bytes that are
// counted, are those of a loop that reads and analyses one file at a time.
func analyzeGoSources(
	snapshot fs.FS,
	imports goImportsFunc,
	workers int,
	allFiles []string,
	modules map[string]*modfile.File,
	packageFiles map[string][]string,
	fileModule map[string]string,
	budgets GoBudgets,
	rules sourceScope,
) (files []File, edges []ImportEdge, unresolvedEdges, excludedEdges int, truncated, skipped bool, diagnostics []Diagnostic) {
	admitted, truncated := admitGoSources(snapshot, allFiles, budgets)
	results := analyzeAdmittedGoSources(admitted, imports, workers)

	analysis := goSourceAnalysis{files: make([]File, 0, len(admitted)), truncated: truncated, rules: rules, moduleDirs: mapKeysSorted(modules)}
	for i, source := range admitted {
		analysis.add(source, results[i], modules, packageFiles, fileModule)
	}
	return analysis.files, analysis.edges, analysis.unresolvedEdges, analysis.excludedEdges, analysis.truncated, analysis.skipped, analysis.diagnostics
}

type goSourceAnalysis struct {
	files           []File
	edges           []ImportEdge
	unresolvedEdges int
	excludedEdges   int
	truncated       bool
	// skipped is whether a first-party file was left out of the model, because it could not be read or parsed.
	skipped     bool
	diagnostics []Diagnostic
	rules       sourceScope
	// moduleDirs is sorted once for the whole read, because every import is classified against it.
	moduleDirs []string
}

// add reports one admitted file with the result of analysing it.
func (a *goSourceAnalysis) add(
	source admittedGoSource,
	result goFileImports,
	modules map[string]*modfile.File,
	packageFiles map[string][]string,
	fileModule map[string]string,
) {
	f := source.path
	a.files = append(a.files, File{ID: "file:" + f, Path: f, Language: "go"})
	if source.readErr != nil {
		a.skipped = true
		a.diagnostics = append(a.diagnostics, Diagnostic{Code: DiagFileUnavailable, Path: f, Message: source.readErr.Error()})
		return
	}
	if result.err != nil {
		a.skipped = a.skipped || (a.isFirstParty(f) && !excludedByBuildIgnore(source.content))
		code := DiagFileUnavailable
		if errors.Is(result.err, semantics.ErrSyntax) {
			code = DiagFileSyntaxError
		}
		a.diagnostics = append(a.diagnostics, Diagnostic{Code: code, Path: f, Message: result.err.Error()})
		return
	}

	fromID := "package:" + path.Dir(f)
	owner := modules[fileModule[f]]
	for _, imp := range result.imports {
		kind, to := classifyGoImport(imp.Path, owner, a.moduleDirs, modules, packageFiles)
		switch kind {
		case "unresolved":
			a.unresolvedEdges++
		case "excluded":
			a.excludedEdges++
		}
		a.edges = append(a.edges, ImportEdge{
			From: fromID,
			To:   to,
			Kind: kind,
			Site: fmt.Sprintf("%s:%d", f, imp.Location.StartRow+1),
		})
	}
}

// isFirstParty is whether a file that could not be parsed is one whose absence makes the model incomplete: a source in
// scope that the Go tool would build. A test file is in scope only under --scope all, and a file under node_modules or
// an underscore directory below its declared root is never built (#1065, AC6). The root's own directory is not judged.
// testdata, vendor and dot directories never reach here, because the inventory prunes them.
func (a *goSourceAnalysis) isFirstParty(file string) bool {
	return a.rules.countsAsSource(a.rules.rootHolding(file), file)
}
