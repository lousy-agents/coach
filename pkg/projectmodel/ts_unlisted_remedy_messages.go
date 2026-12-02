package projectmodel

import "fmt"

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
	return " To analyse " + object + ", add a separate tsconfig.json under the root, one your build does not use (for example in a tests or config directory; an include may use ../ to reach files outside it), whose include lists " + object + ". A files entry is a literal path, so a glob belongs in include. If it extends another tsconfig, give it its own exclude, because it otherwise inherits that config's exclude, which may be what leaves " + object + " out."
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
const commitFirst = "Without --worktree, Coach reads tsconfig files from the committed HEAD, so an uncommitted tsconfig edit leaves this cause unchanged: commit the new or edited file before you rerun, or rerun with --worktree, which reads uncommitted edits."

// commitFirstNote is commitFirst for the production-scope note, which is informational and reports no cause (#1150).
const commitFirstNote = "Without --worktree, Coach reads tsconfig files from the committed HEAD, so an uncommitted tsconfig edit leaves this note unchanged: commit the new or edited file before you rerun, or rerun with --worktree, which reads uncommitted edits."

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
