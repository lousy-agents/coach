package projectmodel

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"path"
	"regexp"
	"slices"
	"strings"
)

// diagTSConfig is the code the TypeScript sidecar gives a tsconfig that the compiler could not read cleanly.
const diagTSConfig = "ts_config_diagnostic"

var compilerFileNotFound = regexp.MustCompile(`^File '(.+)' not found\.$`)

// nameNpmPackageExtends words the cause of a config that extends a package. The sidecar is sent the committed tree and no
// node_modules, so the compiler reports the base as "File '<package path>' not found.", which reads as a typo in a path
// that exists. The code, the coverage verdict and the files analysed do not change; only the message does, and only for a
// specifier that a config on the diagnostic's own extends chain names as a bare package specifier.
func nameNpmPackageExtends(model Model, snapshot fs.FS) Model {
	diagnostics := slices.Clone(model.Coverage.Diagnostics)
	renamed := false
	for i, diagnostic := range diagnostics {
		if config, specifier, ok := npmPackageExtendsOf(snapshot, diagnostic); ok {
			diagnostics[i].Message = npmPackageExtendsMessage(config, specifier)
			renamed = true
		}
	}
	if !renamed {
		return model
	}
	model.Coverage.Diagnostics = diagnostics
	model.Coverage = canonicalCoverage(model.Coverage)
	return model
}

// npmPackageExtendsOf returns the config that extends the missing package, and the specifier it names. The compiler attaches
// the diagnostic to the config it was opening, which can be several relative extends away from the config that names the
// package, so the chain is followed from the diagnostic's path.
func npmPackageExtendsOf(snapshot fs.FS, diagnostic Diagnostic) (config, specifier string, ok bool) {
	if diagnostic.Code != diagTSConfig {
		return "", "", false
	}
	match := compilerFileNotFound.FindStringSubmatch(diagnostic.Message)
	if match == nil || !isBarePackageSpecifier(match[1]) {
		return "", "", false
	}
	config, ok = configNamingExtendsBase(snapshot, diagnostic.Path, match[1])
	return config, match[1], ok
}

// isBarePackageSpecifier is true for a name that resolves through node_modules: not a relative path, an absolute path, or
// a drive path.
func isBarePackageSpecifier(spec string) bool {
	return !isRelativeExtendsSpec(spec) && !path.IsAbs(spec) && !strings.Contains(spec, `\`) && !strings.Contains(spec, ":")
}

// configNamingExtendsBase walks the relative extends chain from start, each config once, and returns the first config that
// names spec as an extends base.
func configNamingExtendsBase(snapshot fs.FS, start, spec string) (string, bool) {
	seen := map[string]bool{start: true}
	queue := []string{start}
	for len(queue) > 0 && len(seen) <= maxTSSidecarExtendsTargets {
		config := queue[0]
		queue = queue[1:]
		if configNamesSpec(snapshot, config, spec) {
			return config, true
		}
		for _, target := range extendsTargetsOf(snapshot, config) {
			if !seen[target] {
				seen[target] = true
				queue = append(queue, target)
			}
		}
	}
	return "", false
}

func configNamesSpec(snapshot fs.FS, configPath, spec string) bool {
	info, err := fs.Stat(snapshot, configPath)
	if err != nil || info.Size() > maxTSSidecarExtendsConfigBytes {
		return false
	}
	content, err := fs.ReadFile(snapshot, configPath)
	if err != nil {
		return false
	}
	for _, quoted := range extendsRawSpecs(content) {
		var named string
		if json.Unmarshal([]byte(`"`+string(quoted)+`"`), &named) == nil && named == spec {
			return true
		}
	}
	return false
}

func npmPackageExtendsMessage(configPath, spec string) string {
	message := fmt.Sprintf("%s extends '%s', which is in an npm package. Coach reads the committed tree and does not read node_modules, so that configuration was not read and this project's settings are incomplete. "+
		"The project's files were still analysed, with only the settings Coach could read. "+
		"Reading a configuration that extends an npm package is not yet supported; run the scan without --fail-on-incomplete-coverage to see what Coach could read, with this gap reported.", configPath, spec)
	if looksLikeRelativeFile(spec) {
		message += fmt.Sprintf(" If '%s' is a file in this repository, a file in this repository is written './%s'.", spec, spec)
	}
	return message
}

// looksLikeRelativeFile is true for a bare specifier that names a .json file with no directory part, which a person wrote
// as a repository file and tsc reads as a package.
func looksLikeRelativeFile(spec string) bool {
	return strings.HasSuffix(spec, ".json") && !strings.Contains(spec, "/")
}
