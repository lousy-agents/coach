package projectmodel

import (
	"fmt"
	"path"
)

// unparsedSourceDiagnostics names each first-party TypeScript source in scope that the per-file analysis could not
// parse. The project model is built from the compiler's own reading of the files, which recovers from a syntax error,
// so the model does not say that a file was skipped: this is the TypeScript side of the rule that a first-party source
// left out of the analysis makes the model incomplete (#1065), as DiagFileSyntaxError is for a Go file.
func unparsedSourceDiagnostics(paths []string, rules sourceScope) []Diagnostic {
	var diagnostics []Diagnostic
	for _, p := range paths {
		if !isTypeScriptSource(p) || !rules.underDeclaredRoot(p) || !rules.countsAsSource(rules.rootHolding(p), p) {
			continue
		}
		diagnostics = append(diagnostics, Diagnostic{
			Code:    DiagFileSyntaxError,
			Path:    p,
			Message: fmt.Sprintf("Coach could not parse %s, so no per-file rule read it; correct the syntax error, or report a parser gap if the file is valid", p),
		})
	}
	return diagnostics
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
