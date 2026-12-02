package codesignalcli

import (
	"fmt"
	"slices"
	"strings"

	"github.com/lousy-agents/coach/pkg/domain"
	"github.com/lousy-agents/coach/pkg/projectmodel"
)

// withEmptyRootsJudged marks the head side of a Go project analysis
// incomplete when it analysed no file under the policy's roots. The base side
// is not judged: a diff that adds the project has no Go source before it.
// Coverage already incomplete for another cause is left alone, because a zero
// count then says discovery stopped early, not that the roots hold no Go source.
func withEmptyRootsJudged(coverage projectmodel.Coverage, roots []string, observed goEmptyRootsObservation, unreadable []UnreadableSource) projectmodel.Coverage {
	if !coverage.Complete || coverage.Counts["files_seen"] != 0 {
		return coverage
	}

	named, skipped := splitUnreadableBySkippedDirectory(unreadableUnder(unreadable, roots, isGoSource))
	observed.sourceInSkippedDirectories = observed.sourceInSkippedDirectories || len(skipped) > 0

	return withRootsEmptyDiagnostic(coverage, goRootsEmptyMessage(roots, coverage.Counts, observed, named))
}

// goRootsEmptyMessage words project_roots_empty for Go. Where no module sits at or under the roots (roots_seen is 0), the
// roots may well hold Go source: what is missing is a module, so it says that, and names the go.mod above the roots, whose
// module does not make a root inside it readable. Where a module is there and holds no Go file, the roots do hold no Go source.
func goRootsEmptyMessage(roots []string, counts map[string]int, observed goEmptyRootsObservation, unreadable []UnreadableSource) string {
	list := strings.Join(roots, ", ")
	tail := fmt.Sprintf("roots_seen=%d, files_seen=%d; the Go project analysis saw nothing", counts["roots_seen"], counts["files_seen"])
	if counts["roots_seen"] == 0 {
		return fmt.Sprintf("the policy's roots [%s] hold no Go module: no go.mod sits at or under them%s%s; %s", list, modulesAboveClause(list, observed.modulesAbove), typeScriptClause(observed.typeScript), tail)
	}
	return fmt.Sprintf("the policy's roots [%s] %s: %s", list, goSourceUnreadClause(observed, unreadable), tail)
}

// goSourceUnreadClause says why a root that holds a module analysed no Go file: its Go source could not be read, it lies
// outside every module, it sits only where the Go tool does not look, or there is none.
func goSourceUnreadClause(observed goEmptyRootsObservation, unreadable []UnreadableSource) string {
	switch {
	case len(unreadable) > 0:
		return "hold Go source that could not be read: " + unreadableList(unreadable)
	case observed.sourceOutsideModules:
		return "hold Go source outside every module, so none of it was read"
	case observed.sourceInSkippedDirectories:
		return "hold Go source only under directories the Go tool does not read (testdata, vendor, or a name that starts with a dot), so none of it was read"
	}
	return "hold no Go source"
}

func modulesAboveClause(roots string, modulesAbove []string) string {
	switch len(modulesAbove) {
	case 0:
		return ""
	case 1:
		return fmt.Sprintf(", and a go.mod sits above them (%s): %s", modulesAbove[0], notReadClause("that module", "the module's", roots))
	}
	return fmt.Sprintf(", and go.mod files sit above them (%s): %s", strings.Join(modulesAbove, ", "), notReadClause("those modules", "a module's", roots))
}

// notReadClause says that a root inside the module or modules above the roots is not read, and what to do about it.
func notReadClause(modules, directory, roots string) string {
	return fmt.Sprintf("a root inside %s is not read: Coach reads a Go root only when a module sits at or under it, so name %s directory as the root in the policy; adding a go.mod at or under [%s] changes the Go build, because go.mod is the Go build's file", modules, directory, roots)
}

// withEmptyTSProjectsJudged does the same for the head side of a TypeScript
// project analysis, where the sidecar reports a complete analysis that opened
// no project when the roots hold no tsconfig.json and no TypeScript source. A
// coverage that is already incomplete keeps its own cause.
func withEmptyTSProjectsJudged(coverage projectmodel.Coverage, roots []string) projectmodel.Coverage {
	if !coverage.Complete || projectmodel.SourceResolverConfigs(coverage.Counts) != 0 {
		return coverage
	}

	return withRootsEmptyDiagnostic(coverage, fmt.Sprintf("the policy's roots [%s] hold no TypeScript project: tsconfig_count=%d, files_seen=%d; the TypeScript project analysis saw nothing",
		strings.Join(roots, ", "), coverage.Counts["tsconfig_count"], coverage.Counts["files_seen"]))
}

func withRootsEmptyDiagnostic(coverage projectmodel.Coverage, message string) projectmodel.Coverage {
	judged := coverage
	judged.Complete = false
	judged.Diagnostics = append(slices.Clone(coverage.Diagnostics), projectmodel.Diagnostic{
		Code:    projectmodel.DiagRootsEmpty,
		Message: message,
	})
	return domain.CanonicalCoverage(judged)
}

// typeScriptClause gives the next step for TypeScript found where no Go module is, and nothing when none was found.
func typeScriptClause(found string) string {
	if found == "" {
		return ""
	}
	return "; " + found + ", which the Go project analysis does not read: run with --project-language typescript, or set \"language\": \"typescript\" in the policy"
}
