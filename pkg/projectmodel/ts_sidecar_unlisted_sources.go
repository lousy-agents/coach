package projectmodel

import (
	"fmt"
	"path"
	"strings"
)

// A tsconfig lists the files its include reaches, and a scan analyses only those. The roots are named only when some
// tsconfig was opened: with none, every source is unlisted and `ts_no_project_config` already says so (#1019). TypeScript the
// include leaves out is analysed by no project, and nothing else says so, so these diagnostics do, and the model is
// incomplete. A config is read only when it is a tsconfig.json under a root, or one of those references it (#628).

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
		build := buildConfigFor(path.Join(scope.Root, "tsconfig.json"), scope.UnlistedPaths, configTexts)
		diagnostics = append(diagnostics, Diagnostic{
			Code:    DiagRootSourcesUnlisted,
			Message: rootSourcesUnlistedMessage(scope.Root, scope.UnlistedPaths, covered, anyMatches(scope.UnlistedPaths, testOnly), build),
			Path:    scope.Root,
		})
	}
	return diagnostics
}

func rootSourcesUnlistedMessage(root string, paths []string, covered, hasTests bool, build namedBuildConfig) string {
	subject, was, object := sourcesPhrase(len(paths))
	diagnosis := fmt.Sprintf("root %q: %s listed by no tsconfig.json read in this scan %s not analysed", root, subject, was)
	if !covered {
		return fmt.Sprintf("%s, and the root's findings are missing (%s).%s%s %s",
			diagnosis, namedPaths(paths), scopeOptOut(hasTests, object), separateTSConfigClause(object), commitFirst)
	}
	return fmt.Sprintf("%s (%s).%s%s %s %s",
		diagnosis, namedPaths(paths), scopeOptOut(hasTests, object), separateTSConfigClause(object), buildConfigSentences(paths, object, build), commitFirst)
}

// separateTSConfigClause is the route that analyses the files without changing the build: a tsconfig.json under the root
// that the build does not use, so the build's own config is not edited (#1150).
func separateTSConfigClause(object string) string {
	return " To analyse " + object + ", add a separate tsconfig.json under the root, one your build does not use (for example in your tests directory), whose include lists " + object + ". If it extends another tsconfig, give it its own exclude, because it otherwise inherits that config's exclude, which may be what leaves " + object + " out."
}

// buildConfigSentences says which config the build reads for the unlisted files. It names a config only when the scan
// shows the config's include reaches every one of them, and says what leaves them out when the config's exclude does.
func buildConfigSentences(paths []string, object string, build namedBuildConfig) string {
	if build.path == "" {
		return "Your build's config for the root is not named here, because no single config is known to cover " + namedPaths(paths) + "."
	}
	sentence := "The config that covers " + object + " is " + build.path
	if build.referenced {
		sentence += ", which the root's tsconfig.json references"
	}
	if build.excluded {
		sentence += ", and its exclude leaves " + object + " out. To analyse " + object + " there instead, take " + object + " out of its exclude"
	}
	return sentence + ". Check first whether " + build.path + " is used by your build (for example by tsc -b or your bundler). " + buildConsequence
}

// commitFirst says that a --baseline scan reads the committed tsconfig files, so an edit shows only once it is committed
// or scanned with --worktree (#1150).
const commitFirst = "Without --worktree, Coach reads tsconfig files from the committed HEAD, so commit the new or edited file before you rerun, or rerun with --worktree."

// buildConsequence says what an edit to a build's config does: a file added to its include joins its type-check.
const buildConsequence = "Adding a file to a build config adds it to that config's type-check, and its rootDir or outDir can reject it, so an edit can change or break the build."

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
