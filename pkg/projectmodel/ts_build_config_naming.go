package projectmodel

import (
	"encoding/base64"
	"path"
	"regexp"
	"strings"

	"github.com/lousy-agents/coach/internal/projectbridge"
)

// The config fields below are read from the text, not parsed, so a comment that names one of them is read too. A name
// is given only when the text is unambiguous: a comment can cost a name, never give a wrong one for a parsed config.
var (
	configReferences = regexp.MustCompile(`"references"\s*:\s*\[([^\]]*)\]`)
	configInclude    = regexp.MustCompile(`"include"\s*:\s*\[([^\]]*)\]`)
	configFiles      = regexp.MustCompile(`"files"\s*:\s*\[([^\]]*)\]`)
	configExclude    = regexp.MustCompile(`"exclude"\s*:\s*\[([^\]]*)\]`)
	configPathValue  = regexp.MustCompile(`"path"\s*:\s*"((?:[^"\\]|\\.)*)"`)
	quotedValue      = regexp.MustCompile(`"((?:[^"\\]|\\.)*)"`)
)

// tsconfigTextsOf returns the tsconfig*.json files the sidecar was sent, by path. A file that does not decode is left out,
// so no name is given for a config the scan could not read.
func tsconfigTextsOf(files []projectbridge.ProjectFile) map[string][]byte {
	texts := map[string][]byte{}
	for _, file := range files {
		if !strings.HasPrefix(path.Base(file.Path), "tsconfig") || !strings.HasSuffix(file.Path, ".json") {
			continue
		}
		if content, err := base64.StdEncoding.DecodeString(file.ContentB64); err == nil {
			texts[file.Path] = content
		}
	}
	return texts
}

// namedBuildConfig is the tsconfig the build reads for the unlisted files, when the scan shows one. The zero value names
// none.
type namedBuildConfig struct {
	path       string
	referenced bool // the root's solution-style tsconfig.json references this config
	excluded   bool // this config's exclude leaves every unlisted file out
}

// buildConfigFor names the tsconfig the build reads for the unlisted paths, or none. A root tsconfig.json with its own
// include is named only when its include reaches every path. A solution-style one (it references configs and lists no
// files of its own) is never named: the one referenced config whose include reaches every path is named instead, and
// when there is none, or more than one, or a reference or the root file cannot be read, nothing is named.
func buildConfigFor(rootConfig string, paths []string, texts map[string][]byte) namedBuildConfig {
	text, ok := texts[rootConfig]
	if !ok {
		return namedBuildConfig{}
	}
	references, solution := solutionReferences(string(text))
	if !solution {
		return coveringConfig(rootConfig, text, paths, false)
	}
	var named namedBuildConfig
	covering := 0
	for _, reference := range references {
		target, ok := referencedConfigPath(rootConfig, reference)
		if !ok {
			return namedBuildConfig{}
		}
		referenced, ok := texts[target]
		if !ok {
			return namedBuildConfig{}
		}
		if candidate := coveringConfig(target, referenced, paths, true); candidate.path != "" {
			named = candidate
			covering++
		}
	}
	if covering != 1 {
		return namedBuildConfig{}
	}
	return named
}

// buildConfigNamedFor is the path buildConfigFor names, or "".
func buildConfigNamedFor(rootConfig string, paths []string, texts map[string][]byte) string {
	return buildConfigFor(rootConfig, paths, texts).path
}

func coveringConfig(configPath string, text []byte, paths []string, referenced bool) namedBuildConfig {
	if !configCoversAll(configPath, text, paths) {
		return namedBuildConfig{}
	}
	return namedBuildConfig{
		path:       configPath,
		referenced: referenced,
		excluded:   configExcludesAll(configPath, string(text), paths),
	}
}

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

// configCoversAll reports whether the config at configPath, which lists files of its own, reaches every path: its include
// and files entries are the patterns, and an absent include and files means everything beneath its directory.
func configCoversAll(configPath string, text []byte, paths []string) bool {
	if _, solution := solutionReferences(string(text)); solution || len(paths) == 0 {
		return false
	}
	patterns := coveragePatterns(string(text))
	dir := path.Dir(configPath)
	for _, p := range paths {
		rel, ok := relativeToDir(dir, p)
		if !ok || !anyIncludeMatches(patterns, rel) {
			return false
		}
	}
	return true
}

// configExcludesAll reports whether the config's exclude patterns leave out every path.
func configExcludesAll(configPath, text string, paths []string) bool {
	match := configExclude.FindStringSubmatch(text)
	if match == nil || len(paths) == 0 {
		return false
	}
	patterns := quotedValues(match[1])
	dir := path.Dir(configPath)
	for _, p := range paths {
		rel, ok := relativeToDir(dir, p)
		if !ok || !anyIncludeMatches(patterns, rel) {
			return false
		}
	}
	return true
}

func coveragePatterns(text string) []string {
	hasInclude := configInclude.MatchString(text)
	hasFiles := configFiles.MatchString(text)
	if !hasInclude && !hasFiles {
		return []string{"**/*"}
	}
	var patterns []string
	if match := configInclude.FindStringSubmatch(text); match != nil {
		patterns = append(patterns, quotedValues(match[1])...)
	}
	if match := configFiles.FindStringSubmatch(text); match != nil {
		patterns = append(patterns, quotedValues(match[1])...)
	}
	return patterns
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
		for i := 0; i <= len(segments); i++ {
			if segmentsMatch(pattern[1:], segments[i:]) {
				return true
			}
		}
		return false
	}
	if len(segments) == 0 {
		return false
	}
	matched, err := path.Match(pattern[0], segments[0])
	return err == nil && matched && segmentsMatch(pattern[1:], segments[1:])
}
