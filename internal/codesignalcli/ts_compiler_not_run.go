package codesignalcli

import (
	"path"

	"github.com/lousy-agents/coach/internal/codesignalcli/tstoolchain"
	"github.com/lousy-agents/coach/pkg/codesignal"
)

// compilerNotRunDiagnostics say, once for each project compiler that was refused, that Coach did not run it and used a compiler
// of another origin, so that falling through to mise is never silent.
func compilerNotRunDiagnostics(refusals []tstoolchain.ProjectRefusal) []codesignal.Diagnostic {
	diagnostics := make([]codesignal.Diagnostic, 0, len(refusals))
	for _, refusal := range refusals {
		diagnostics = append(diagnostics, codesignal.Diagnostic{Path: refusal.Path, Kind: codesignal.DiagKindProjectCompilerNotRun, Message: refusal.Sentence()})
	}
	return diagnostics
}

// compilerDiagnostics is what a scan says about the compiler it ran on.
func compilerDiagnostics(runtime tsRuntime) []codesignal.Diagnostic {
	diagnostics := compilerNotRunDiagnostics(runtime.RefusedProject)
	for _, excluded := range runtime.ExcludedDeclarations {
		diagnostics = append(diagnostics, codesignal.Diagnostic{
			Path:    path.Join(excluded.Root, "package.json"),
			Kind:    codesignal.DiagKindProjectCompilerVersionDiffers,
			Message: tstoolchain.ExcludedDeclarationSentence(excluded.Declared, runtime.CompilerVersion),
		})
	}
	return diagnostics
}
