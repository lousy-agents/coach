package projectmodel

import (
	"io/fs"
	"path"
	"regexp"
	"strconv"
	"strings"
)

// The collector reads a config to find its extends only up to this size, so a repository's large file is not read in full
// to find a name. A config past the cap is not followed, and the sidecar reports the base it cannot read.
const maxTSSidecarExtendsConfigBytes = 1 << 20

// extendsValue matches a string "extends" value. It also matches inside a comment, which only over-forwards a file the
// sidecar never reads, because the sidecar parses the config.
var extendsValue = regexp.MustCompile(`"extends"\s*:\s*"((?:[^"\\]|\\.)*)"`)

// extendsTargetsOf returns the snapshot paths that the config at configPath extends. Only relative specs are followed,
// the ones sourcescope resolves too; npm packages and absolute paths are not.
func extendsTargetsOf(snapshot fs.FS, configPath string) []string {
	info, err := fs.Stat(snapshot, configPath)
	if err != nil || !info.Mode().IsRegular() || info.Size() > maxTSSidecarExtendsConfigBytes {
		return nil
	}
	content, err := fs.ReadFile(snapshot, configPath)
	if err != nil {
		return nil
	}
	var targets []string
	for _, match := range extendsValue.FindAllSubmatch(content, -1) {
		spec, err := strconv.Unquote(`"` + string(match[1]) + `"`)
		if err != nil || !isRelativeExtendsSpec(spec) {
			continue
		}
		if target, ok := resolveExtendsTarget(snapshot, path.Dir(configPath), spec); ok {
			targets = append(targets, target)
		}
	}
	return targets
}

func isRelativeExtendsSpec(spec string) bool {
	return strings.HasPrefix(spec, "./") || strings.HasPrefix(spec, "../")
}
