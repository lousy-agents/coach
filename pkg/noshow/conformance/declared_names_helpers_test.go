package conformance

import (
	"encoding/base64"
	"fmt"
	"io/fs"
	"slices"
	"strings"
	"unicode/utf8"
)

// resolveDeclaredNames turns each path_base64 into the name's bytes in Path, so the rest of the runner handles every
// declared name the same way. path_base64 is only for a name that is not UTF-8: one that is goes in path, where a
// reviewer can read it.
func resolveDeclaredNames(spec caseSpec) (caseSpec, error) {
	files := slices.Clone(spec.Files)
	for i, file := range files {
		resolved, err := resolveName("file", file.Path, file.PathBase64)
		if err != nil {
			return caseSpec{}, err
		}
		files[i].Path = resolved
	}
	links := slices.Clone(spec.Links)
	for i, link := range links {
		resolved, err := resolveName("link", link.Path, link.PathBase64)
		if err != nil {
			return caseSpec{}, err
		}
		links[i].Path = resolved
	}
	resolved := spec
	resolved.Files, resolved.Links = files, links
	return resolved, nil
}

func resolveName(kind, path string, pathBase64 *string) (string, error) {
	if pathBase64 == nil {
		return path, nil
	}
	if path != "" {
		return "", fmt.Errorf("%s %q sets both path and path_base64", kind, path)
	}
	decoded, err := base64.StdEncoding.DecodeString(*pathBase64)
	if err != nil {
		return "", fmt.Errorf("a %s's path_base64 %q is not base64: %w", kind, *pathBase64, err)
	}
	if utf8.Valid(decoded) {
		return "", fmt.Errorf("%s %q is valid UTF-8; declare it with path", kind, decoded)
	}
	return string(decoded), nil
}

// validRepoPath reports whether rel is a repo-relative path a case may declare: a valid fs.FS name, except that it
// may hold bytes that are not UTF-8, which fs.ValidPath refuses and a Linux file system holds.
func validRepoPath(rel string) bool {
	return rel != "." && fs.ValidPath(strings.ToValidUTF8(rel, "_"))
}
