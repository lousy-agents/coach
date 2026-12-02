package projectmodel

import (
	"path"
	"strings"
)

// includeMatches reports whether a TypeScript include or files entry reaches rel, a path relative to the config's
// directory. A pattern that names a directory reaches everything beneath it. `*` and `?` match within one segment, and
// `**` matches any number of segments.
func includeMatches(pattern, rel string) bool {
	pattern = path.Clean(strings.TrimPrefix(pattern, "./"))
	if pattern == "." {
		pattern = "**/*"
	}
	if !strings.ContainsAny(path.Base(pattern), "*?[") && path.Ext(pattern) == "" {
		pattern = path.Join(pattern, "**", "*")
	}
	return segmentsMatch(strings.Split(pattern, "/"), strings.Split(rel, "/"))
}

func segmentsMatch(pattern, segments []string) bool {
	if len(pattern) == 0 {
		return len(segments) == 0
	}
	if pattern[0] == "**" {
		return anySuffixMatches(pattern[1:], segments)
	}
	if len(segments) == 0 {
		return false
	}
	matched, err := path.Match(pattern[0], segments[0])
	return err == nil && matched && segmentsMatch(pattern[1:], segments[1:])
}

// anySuffixMatches reports whether pattern matches some suffix of segments, which is how `**` spans any number of them.
func anySuffixMatches(pattern, segments []string) bool {
	for i := 0; i <= len(segments); i++ {
		if segmentsMatch(pattern, segments[i:]) {
			return true
		}
	}
	return false
}
