package sourcescope

import (
	"path"
	"path/filepath"
	"strings"
)

// configDirVariable is TypeScript's template for the directory of the config that is being resolved. In a base config it
// names the directory of the config that extends it, not the base's own.
const configDirVariable = "${configDir}"

// rebaseTSConfigPatterns prefixes patterns with declaringDir relative to snapshotRoot (TS resolves them against the
// declaring config's directory), and replaces ${configDir} with configDir, the directory of the config at the head of
// the extends chain. Nil stays nil.
func rebaseTSConfigPatterns(snapshotRoot, declaringDir, configDir string, patterns []string) []string {
	if patterns == nil {
		return nil
	}
	relDeclaring, err := filepath.Rel(snapshotRoot, declaringDir)
	if err != nil {
		return patterns
	}
	relConfig, err := filepath.Rel(snapshotRoot, configDir)
	if err != nil {
		return patterns
	}
	rebased := make([]string, len(patterns))
	for i, pattern := range patterns {
		if rest, found := strings.CutPrefix(pattern, configDirVariable); found {
			rebased[i] = joinedAsWritten(relConfig, rest)
			continue
		}
		rebased[i] = joinedAsWritten(relDeclaring, pattern)
	}
	return rebased
}

// joinedAsWritten is pattern resolved against dir. A pattern that names a directory by "." or ".." still names one when
// it is resolved, but its last component is then the directory's own name, which may hold a "." (".config") that makes
// includeSpecGlob read it as a file, so it is written as the directory's contents.
func joinedAsWritten(dir, pattern string) string {
	joined := filepath.ToSlash(filepath.Join(dir, pattern))
	if last := path.Base(path.Clean(filepath.ToSlash(pattern))); last == "." || last == ".." {
		return joined + "/**/*"
	}
	return joined
}
