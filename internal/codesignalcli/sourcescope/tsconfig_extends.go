package sourcescope

import (
	"os"
	"path"
	"path/filepath"
	"strings"
)

// resolveTSConfigExtendsTarget retries with ".json" when the literal path is missing.
func resolveTSConfigExtendsTarget(target string) string {
	if strings.HasSuffix(target, ".json") {
		return target
	}
	if info, err := os.Stat(target); err == nil && !info.IsDir() {
		return target
	}
	return target + ".json"
}

// isProjectAnalysisConfigName is whether the project analysis is sent a config of that name: only tsconfig*.json files
// reach it, so it reads an extends target with any other name as unresolved, and source scope has to as well for the two
// to select the same files (#628).
func isProjectAnalysisConfigName(name string) bool {
	return strings.HasPrefix(name, "tsconfig") && strings.HasSuffix(name, ".json")
}

// resolveExtendedTSConfig joins extends relative to dir, then enforces the
// snapshotRoot boundary after EvalSymlinks (gitrepo.ExtractRevision preserves symlinks;
// a lexical-only check would read through an in-bounds symlink to a host
// path). Boundary is snapshotRoot, not the current hop's directory.
func resolveExtendedTSConfig(snapshotRoot, dir, extends string) (config tsConfig, baseDir, basePath string, ok bool) {
	if !isTSConfigPathSpecifier(extends) {
		return tsConfig{}, "", "", false
	}
	target := extends
	if !filepath.IsAbs(target) {
		target = filepath.Join(dir, target)
	}
	if extends == "." || extends == ".." {
		target = directoryTSConfigTarget(snapshotRoot, target)
	} else {
		target = resolveTSConfigExtendsTarget(target)
	}
	if !isRegularExtendsTarget(snapshotRoot, dir, target) {
		return tsConfig{}, "", "", false
	}

	resolvedRoot, err := filepath.EvalSymlinks(snapshotRoot)
	if err != nil {
		return tsConfig{}, "", "", false
	}
	resolvedTarget, err := filepath.EvalSymlinks(target)
	if err != nil {
		return tsConfig{}, "", "", false
	}
	rel, err := filepath.Rel(resolvedRoot, resolvedTarget)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return tsConfig{}, "", "", false
	}
	base, found, err := readTSConfigFile(resolvedTarget)
	if err != nil || !found {
		return tsConfig{}, "", "", false
	}
	return base, filepath.Dir(resolvedTarget), filepath.Clean(resolvedTarget), true
}

// isRegularExtendsTarget is whether target, written from the config in dir, is a regular file reached through directories
// only. The project analysis reads the git tree, where a symlink is its link text, so a target that is a link or sits
// behind one is no config there, and source scope has to select files as if it were absent too (#1193).
func isRegularExtendsTarget(snapshotRoot, dir, target string) bool {
	resolvedRoot, relativeDir, ok := snapshotRelativeDirectory(snapshotRoot, dir)
	if !ok {
		return false
	}
	fromDir, err := filepath.Rel(dir, target)
	if err != nil {
		return false
	}
	relative := path.Join(relativeDir, filepath.ToSlash(fromDir))
	if relative == ".." || strings.HasPrefix(relative, "../") {
		return false
	}
	return isRegularPath(resolvedRoot, relative)
}
