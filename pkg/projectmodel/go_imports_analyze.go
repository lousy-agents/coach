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
) (files []File, edges []ImportEdge, unresolvedEdges, excludedEdges int, truncated, unreadable bool, diagnostics []Diagnostic) {
	admitted, truncated := admitGoSources(snapshot, allFiles, budgets)
	results := analyzeAdmittedGoSources(admitted, imports, workers)

	analysis := goSourceAnalysis{files: make([]File, 0, len(admitted)), truncated: truncated}
	for i, source := range admitted {
		analysis.add(source, results[i], modules, packageFiles, fileModule)
	}
	return analysis.files, analysis.edges, analysis.unresolvedEdges, analysis.excludedEdges, analysis.truncated, analysis.unreadable, analysis.diagnostics
}

type goSourceAnalysis struct {
	files           []File
	edges           []ImportEdge
	unresolvedEdges int
	excludedEdges   int
	truncated       bool
	unreadable      bool
	diagnostics     []Diagnostic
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
		a.unreadable = true
		a.diagnostics = append(a.diagnostics, Diagnostic{Code: DiagFileUnavailable, Path: f, Message: source.readErr.Error()})
		return
	}
	if result.err != nil {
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
		kind, to := classifyGoImport(imp.Path, owner, modules, packageFiles)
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
