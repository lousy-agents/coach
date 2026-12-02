package configauthoring

import (
	"github.com/lousy-agents/coach/pkg/projectmodel"
)

// SourceReport is what the coverage preview reads from a repository at HEAD: the tracked paths the default scope does
// not treat as test-only, and the TypeScript compiler's readiness, because the sources a scan analyses depend on it.
type SourceReport struct {
	Paths    []string
	Compiler CompilerReadiness
}

// CompilerReadiness is the TypeScript compiler check as far as the coverage preview needs it.
type CompilerReadiness struct {
	Passed            bool
	Code              string
	FoundVersion      string
	SupportedVersions []string
	// DeclaredVersion is the range the project declares for TypeScript, and DeclarationExcludesSupported says that no
	// version in it can be the supported compiler, so setting the compiler up, not an install, is what is missing.
	DeclaredVersion              string
	DeclarationExcludesSupported bool
}

// SourceReader reports the SourceReport of the repository at dir. The caller supplies it, because the compiler check
// belongs to readiness packages that this package does not import.
type SourceReader func(dir string) (SourceReport, error)

// coverageSources is what the coverage preview matches each layer's prefixes against: the tracked TypeScript sources at
// HEAD, or the reason they cannot be determined.
type coverageSources struct {
	files        []string
	undetermined string
	// compilerNotSet is the one sentence a preview says, once, when the compiler is not set up and the project's declaration
	// is why an install would not help; the layers then say only that their files cannot be listed yet.
	compilerNotSet string
}

// readCoverageSources lists the tracked TypeScript sources at HEAD in dir. The sources a scan analyses depend on the
// TypeScript compiler, so they are reported as undetermined, with the reason, when the compiler is not usable or the
// repository cannot be listed.
func readCoverageSources(read SourceReader, dir string, roots []string) coverageSources {
	if dir == "" {
		return coverageSources{undetermined: "no repository was given"}
	}
	report, err := read(dir)
	if err != nil {
		return coverageSources{undetermined: err.Error()}
	}
	if note := compilerNotSetNote(report.Compiler); note != "" {
		return coverageSources{compilerNotSet: note}
	}
	if reason := compilerUndeterminedReason(report.Compiler); reason != "" {
		return coverageSources{undetermined: reason}
	}
	var sources []string
	for _, file := range report.Paths {
		if firstPartyUnderAnyRoot(file, roots) {
			sources = append(sources, file)
		}
	}
	return coverageSources{files: sources}
}

func firstPartyUnderAnyRoot(file string, roots []string) bool {
	for _, root := range roots {
		if projectmodel.TypeScriptFirstPartySource(root, file) {
			return true
		}
	}
	return false
}
