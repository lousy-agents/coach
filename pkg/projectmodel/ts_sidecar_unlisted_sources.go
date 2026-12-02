package projectmodel

import (
	"fmt"
	"path"
	"strings"
)

// A tsconfig lists the files its include reaches, and a scan analyses only those. The roots are named only when some
// tsconfig was opened: with none, every source is unlisted and `ts_no_project_config` already says so (#1019). TypeScript the include leaves out
// is analysed by no project, and nothing else says so, so these diagnostics do, and the model is incomplete. The limit
// that a config is read only when it is a tsconfig.json under a root, or one of those references it, is what #628 settled.

// rootSourcesUnlistedDiagnostics names each root with first-party TypeScript sources that no tsconfig read in the scan
// lists. Each is a source coach skipped under a declared root, so the model that carries one is incomplete (#1065, the
// owner's ruling on #1031 row 3). A project lists a file of a root wherever its tsconfig is: a nested root, or a sibling
// that a tsconfig outside it includes, is listed, and only the files it leaves out are named.
func rootSourcesUnlistedDiagnostics(scopes []RootScope, testOnly func(path string) bool, configTexts map[string][]byte) []Diagnostic {
	var diagnostics []Diagnostic
	for _, scope := range scopes {
		if len(scope.UnlistedPaths) == 0 {
			continue
		}
		covered := scope.CandidateFiles > 0 || scope.ListedFiles > 0
		buildConfig := buildConfigNamedFor(path.Join(scope.Root, "tsconfig.json"), scope.UnlistedPaths, configTexts)
		diagnostics = append(diagnostics, Diagnostic{
			Code:    DiagRootSourcesUnlisted,
			Message: rootSourcesUnlistedMessage(scope.Root, scope.UnlistedPaths, covered, anyMatches(scope.UnlistedPaths, testOnly), buildConfig),
			Path:    scope.Root,
		})
	}
	return diagnostics
}

func rootSourcesUnlistedMessage(root string, paths []string, covered, hasTests bool, buildConfig string) string {
	subject, was, object := sourcesPhrase(len(paths))
	if !covered {
		return fmt.Sprintf("root %q: %s listed by no tsconfig.json read in this scan %s not analysed, and the root's findings are missing (%s). To analyse %s, add a tsconfig.json in a subdirectory rather than at the root of a directory your build compiles, one whose include lists %s, or reference such a config from a tsconfig.json under the root. %s %s%s",
			root, subject, was, namedPaths(paths), object, object, commitFirst, configsRead, scopeOptOut(hasTests, object))
	}
	return fmt.Sprintf("root %q: %s listed by no tsconfig.json read in this scan %s not analysed (%s). To analyse %s, add a tsconfig.json in a directory the build does not compile, in the directory that holds %s, whose include lists %s. %s %s %s%s",
		root, subject, was, namedPaths(paths), object, object, object, commitFirst, buildConsequence, buildConfigSentence(root, paths, object, buildConfig), scopeOptOut(hasTests, object))
}

// buildConfigSentence says which config the build reads for the root's unlisted files. It names a file only when the scan
// shows that file is the build's: the root's own tsconfig.json, or the config a solution-style one references that
// covers them. Otherwise it names none, so no remedy points at a file that compiles nothing.
func buildConfigSentence(root string, paths []string, object, buildConfig string) string {
	const caveat = "so check first whether that config drives your build, and make such an edit only if no separate tsconfig.json can list "
	switch buildConfig {
	case "":
		return "The build's config for the root is not named here, because no single config is known to cover " + namedPaths(paths) + "; an edit to the build's include or exclude can change or break the build, " + caveat + object + "."
	case path.Join(root, "tsconfig.json"):
		return "The build's config for the root is " + buildConfig + ", or the config it references that covers the root; an edit to its include or exclude can change or break the build, " + caveat + object + "."
	default:
		return "The build's config for the root is " + buildConfig + ", which the root's tsconfig.json references and whose include covers " + object + "; an edit to its include or exclude can change or break the build, " + caveat + object + "."
	}
}

// commitFirst says why an edit to a tsconfig is not read yet: a --baseline scan reads the committed tsconfig (ADR-009), and
// --worktree reads the working tree's tsconfig*.json.
const commitFirst = "Coach reads tsconfig.json from the committed HEAD in a --baseline scan, so commit the new file and rerun, or scan with --worktree to read it uncommitted."

// buildConsequence says what an edit to a build's config does: a file added to its include joins its type-check.
const buildConsequence = "Adding a file to a build config adds it to that config's type-check, and its rootDir or outDir can reject it, so an edit can change or break the build."

const (
	checkBuild      = "check first whether that file also drives your build."
	checkBuildFirst = "Check first whether that file also drives your build."
	configsRead     = "Coach reads each tsconfig.json under a root, and the configs they reference."
)

// scopeOptOut is the sentence that offers the default scope as a way to accept the unlisted files as unanalysed, said
// only when one of them is a test file. It is an opt-out, not a fix, and says so. It is reached only under --scope all:
// under production a test file is not counted at all.
func scopeOptOut(hasTests bool, object string) string {
	if !hasTests {
		return ""
	}
	return " To accept " + object + " as unanalysed, scan with --scope production instead."
}

func anyMatches(paths []string, matches func(path string) bool) bool {
	if matches == nil {
		return false
	}
	for _, p := range paths {
		if matches(p) {
			return true
		}
	}
	return false
}

// maxNamedPaths bounds the files a cause names, so a root with hundreds of unlisted files stays one readable line.
const maxNamedPaths = 3

// namedPaths is the first few paths, in order, and how many more there are.
func namedPaths(paths []string) string {
	if len(paths) <= maxNamedPaths {
		return strings.Join(paths, ", ")
	}
	return fmt.Sprintf("%s and %d more", strings.Join(paths[:maxNamedPaths], ", "), len(paths)-maxNamedPaths)
}

// sourcesPhrase is the count of unlisted sources with the verb and the pronoun that agree with it.
func sourcesPhrase(count int) (subject, was, object string) {
	if count == 1 {
		return "1 TypeScript file", "was", "it"
	}
	return fmt.Sprintf("%d TypeScript files", count), "were", "them"
}
