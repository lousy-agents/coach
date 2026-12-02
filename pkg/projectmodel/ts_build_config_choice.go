package projectmodel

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
	return onlyCoveringReference(rootConfig, references, paths, texts)
}

// onlyCoveringReference is the one referenced config that covers every path, or none: an unreadable reference or a second
// covering config leaves nothing named.
func onlyCoveringReference(rootConfig string, references []string, paths []string, texts map[string][]byte) namedBuildConfig {
	var named namedBuildConfig
	covering := 0
	for _, reference := range references {
		candidate, ok := referencedCandidate(rootConfig, reference, paths, texts)
		if !ok {
			return namedBuildConfig{}
		}
		if candidate.path != "" {
			named = candidate
			covering++
		}
	}
	if covering != 1 {
		return namedBuildConfig{}
	}
	return named
}

// referencedCandidate is the covering config a reference names, and ok false when the reference or its file cannot be read.
func referencedCandidate(rootConfig, reference string, paths []string, texts map[string][]byte) (namedBuildConfig, bool) {
	target, ok := referencedConfigPath(rootConfig, reference)
	if !ok {
		return namedBuildConfig{}, false
	}
	referenced, ok := texts[target]
	if !ok {
		return namedBuildConfig{}, false
	}
	return coveringConfig(target, referenced, paths, true), true
}

// buildConfigNamedFor is the path buildConfigFor names, or "".
func buildConfigNamedFor(rootConfig string, paths []string, texts map[string][]byte) string {
	return buildConfigFor(rootConfig, paths, texts).path
}
