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

// extendsValue matches a string "extends" value, and extendsArray an array one, whose quoted elements are the bases of
// a TypeScript 5 array. Both also match inside a comment, which only over-forwards a file the sidecar never reads,
// because the sidecar parses the config. A non-string element is not quoted, so it is skipped, as sourcescope skips it.
var (
	extendsValue  = regexp.MustCompile(`"extends"\s*:\s*"((?:[^"\\]|\\.)*)"`)
	extendsArray  = regexp.MustCompile(`"extends"\s*:\s*\[([^\]]*)\]`)
	quotedElement = regexp.MustCompile(`"((?:[^"\\]|\\.)*)"`)
)

// extendsTargetsOf returns the snapshot paths that the config at configPath extends. Only relative specs are followed,
// the ones sourcescope resolves too; npm packages and absolute paths are not.
func extendsTargetsOf(snapshot fs.FS, configPath string) []string {
	var targets []string
	for _, spec := range relativeExtendsSpecs(snapshot, configPath) {
		if target, ok := resolveExtendsTarget(snapshot, path.Dir(configPath), spec); ok {
			targets = append(targets, target)
		}
	}
	return targets
}

// relativeExtendsSpecs are the relative extends specs the config at configPath writes, in order.
func relativeExtendsSpecs(snapshot fs.FS, configPath string) []string {
	info, err := fs.Stat(snapshot, configPath)
	if err != nil || !info.Mode().IsRegular() || info.Size() > maxTSSidecarExtendsConfigBytes {
		return nil
	}
	content, err := fs.ReadFile(snapshot, configPath)
	if err != nil {
		return nil
	}
	var specs []string
	for _, quoted := range extendsRawSpecs(content) {
		spec, err := strconv.Unquote(`"` + string(quoted) + `"`)
		if err == nil && isRelativeExtendsSpec(spec) {
			specs = append(specs, spec)
		}
	}
	return specs
}

// extendsRawSpecs returns the quoted text of each extends spec in content, for a string value or for each element of
// an array value.
func extendsRawSpecs(content []byte) [][]byte {
	var raw [][]byte
	for _, match := range extendsValue.FindAllSubmatch(content, -1) {
		raw = append(raw, match[1])
	}
	for _, match := range extendsArray.FindAllSubmatch(content, -1) {
		for _, element := range quotedElement.FindAllSubmatch(match[1], -1) {
			raw = append(raw, element[1])
		}
	}
	return raw
}

func isRelativeExtendsSpec(spec string) bool {
	return spec == "." || spec == ".." || strings.HasPrefix(spec, "./") || strings.HasPrefix(spec, "../")
}
