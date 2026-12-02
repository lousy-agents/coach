package projectmodel

import (
	"path"
	"strings"
)

// solutionReferences returns the references of a config that lists no files of its own, and ok. Any other config is not
// solution-style.
func solutionReferences(text string) (references []string, ok bool) {
	references = referencePaths(text)
	if len(references) == 0 || configInclude.MatchString(text) {
		return nil, false
	}
	if files := configFiles.FindStringSubmatch(text); files != nil && len(quotedValues(files[1])) > 0 {
		return nil, false
	}
	return references, true
}

func referencePaths(text string) []string {
	match := configReferences.FindStringSubmatch(text)
	if match == nil {
		return nil
	}
	var references []string
	for _, value := range configPathValue.FindAllStringSubmatch(match[1], -1) {
		references = append(references, value[1])
	}
	return references
}

// referencedConfigPath is the repository path of a reference from the config at from. A reference that names a directory
// is that directory's tsconfig.json, and one that names a file is used as written.
func referencedConfigPath(from, reference string) (string, bool) {
	reference = strings.ReplaceAll(reference, `\`, "/")
	if reference == "" || strings.HasPrefix(reference, "/") {
		return "", false
	}
	target := path.Join(path.Dir(from), reference)
	if !strings.HasSuffix(target, ".json") {
		target = path.Join(target, "tsconfig.json")
	}
	return target, target != ".." && !strings.HasPrefix(target, "../")
}
