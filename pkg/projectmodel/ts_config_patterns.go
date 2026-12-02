package projectmodel

import (
	"regexp"
	"strings"
)

// The config fields below are read from the text, not parsed, so a comment that names one of them is read too. A name
// is given only when the text is unambiguous: a comment can cost a name, never give a wrong one for a parsed config.
var (
	configExtends    = regexp.MustCompile(`"extends"\s*:`)
	configReferences = regexp.MustCompile(`"references"\s*:\s*\[([^\]]*)\]`)
	configInclude    = regexp.MustCompile(`"include"\s*:\s*\[([^\]]*)\]`)
	configFiles      = regexp.MustCompile(`"files"\s*:\s*\[([^\]]*)\]`)
	configExclude    = regexp.MustCompile(`"exclude"\s*:\s*\[([^\]]*)\]`)
	configPathValue  = regexp.MustCompile(`"path"\s*:\s*"((?:[^"\\]|\\.)*)"`)
	quotedValue      = regexp.MustCompile(`"((?:[^"\\]|\\.)*)"`)
)

// includePatternsOf are the config's include entries, which tsc reads as globs. A config with neither include nor files
// reaches everything beneath its directory. A files entry is a literal path, so it is not a pattern here.
func includePatternsOf(text string) []string {
	hasInclude := configInclude.MatchString(text)
	if !hasInclude && !configFiles.MatchString(text) {
		return []string{"**/*"}
	}
	match := configInclude.FindStringSubmatch(text)
	if match == nil {
		return nil
	}
	return quotedValues(match[1])
}

func quotedValues(list string) []string {
	var values []string
	for _, match := range quotedValue.FindAllStringSubmatch(list, -1) {
		values = append(values, match[1])
	}
	return values
}

func relativeToDir(dir, p string) (string, bool) {
	if dir == "." {
		return p, true
	}
	if rest, ok := strings.CutPrefix(p, dir+"/"); ok {
		return rest, true
	}
	return "", false
}

func anyIncludeMatches(patterns []string, rel string) bool {
	for _, pattern := range patterns {
		if includeMatches(pattern, rel) {
			return true
		}
	}
	return false
}
