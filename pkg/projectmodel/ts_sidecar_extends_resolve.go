package projectmodel

import (
	"io/fs"
	"path"
	"strings"
)

// resolveExtendsTarget resolves a relative extends spec from dir to a snapshot path, as sourcescope does: the literal path,
// or the path with ".json" appended when the literal path is not a file. A target outside the snapshot, or under
// node_modules, is never forwarded.
func resolveExtendsTarget(snapshot fs.FS, dir, spec string) (string, bool) {
	if spec == "." || spec == ".." {
		return resolveDirectoryExtends(snapshot, path.Join(dir, spec))
	}
	target := path.Join(dir, spec)
	if !isForwardableTarget(target) {
		return "", false
	}
	for _, candidate := range extendsCandidates(target) {
		if isRegularFile(snapshot, candidate) {
			return candidate, true
		}
	}
	return "", false
}

func isForwardableTarget(target string) bool {
	return target != "." && target != ".." && !isWithinNodeModules(target)
}

func extendsCandidates(target string) []string {
	if strings.HasSuffix(target, ".json") {
		return []string{target}
	}
	return []string{target, target + ".json"}
}

func isRegularFile(snapshot fs.FS, p string) bool {
	info, err := fs.Stat(snapshot, p)
	return err == nil && info.Mode().IsRegular()
}
