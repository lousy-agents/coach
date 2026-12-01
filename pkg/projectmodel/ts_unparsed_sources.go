package projectmodel

import (
	"errors"
	"fmt"
	"path"

	"github.com/lousy-agents/coach/internal/projectbridge"
	"github.com/lousy-agents/coach/pkg/semantics"
)

// unparsedSourceDiagnostics names each first-party TypeScript source in scope, under a declared root, that Coach's own
// parser cannot parse. The project model is built from the compiler's reading of the files, which recovers from a
// syntax error, so the model does not say that a source was left out of the per-file analysis: this is the TypeScript
// side of the rule that a first-party source left out makes the model incomplete (#1065), as DiagFileSyntaxError is
// for a Go file. Every file the snapshot holds is judged, whatever flow reads it and whatever the change touched. An
// empty source is a valid module with nothing to analyse, unlike an empty Go file, which has no package clause.
func unparsedSourceDiagnostics(files []projectbridge.ProjectFile, rules sourceScope) []Diagnostic {
	candidates := firstPartyTypeScriptSources(files, rules)
	if len(candidates) == 0 {
		return nil
	}
	analyzer, err := semantics.NewAnalyzer(semantics.AnalyzerOptions{Languages: []semantics.Language{semantics.LanguageTypeScript, semantics.LanguageTSX}})
	if err != nil {
		return []Diagnostic{{Code: DiagBackendUnavailable, Message: fmt.Sprintf("the TypeScript sources could not be checked for syntax errors: %v", err)}}
	}
	results := parseConcurrently(analyzer, candidates)

	var diagnostics []Diagnostic
	for i, source := range candidates {
		switch {
		case results[i] == nil, errors.Is(results[i], semantics.ErrEmptyContent):
		case errors.Is(results[i], semantics.ErrSyntax):
			diagnostics = append(diagnostics, Diagnostic{Code: DiagFileSyntaxError, Path: source.Path, Message: fmt.Sprintf("Coach could not parse %s, so no per-file rule read it; correct the syntax error, or report a parser gap if the file is valid", source.Path)})
		default:
			diagnostics = append(diagnostics, Diagnostic{Code: DiagFileUnavailable, Path: source.Path, Message: fmt.Sprintf("%s could not be analysed, so no per-file rule read it (%v)", source.Path, results[i])})
		}
	}
	return diagnostics
}

// firstPartyTypeScriptSources keeps the sources the rule judges: TypeScript, under a declared root, and a first-party
// source in scope. A declaration file, a directory tsc skips and a test file the scope leaves out are not judged.
func firstPartyTypeScriptSources(files []projectbridge.ProjectFile, rules sourceScope) []projectbridge.ProjectFile {
	var kept []projectbridge.ProjectFile
	for _, f := range files {
		if isTypeScriptSource(f.Path) && rules.underDeclaredRoot(f.Path) && rules.countsAsSource(rules.rootHolding(f.Path), f.Path) {
			kept = append(kept, f)
		}
	}
	return kept
}

// underDeclaredRoot is whether p sits under one of the declared roots. No declared root means the whole repository.
func (s sourceScope) underDeclaredRoot(p string) bool {
	if len(s.roots) == 0 {
		return true
	}
	for _, root := range s.roots {
		if withinRoot(path.Clean(root), p) {
			return true
		}
	}
	return false
}
