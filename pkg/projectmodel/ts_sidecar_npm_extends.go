package projectmodel

import (
	"fmt"
	"io/fs"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// diagTSConfig is the code the TypeScript sidecar gives a tsconfig that the compiler could not read cleanly.
const diagTSConfig = "ts_config_diagnostic"

var compilerFileNotFound = regexp.MustCompile(`^File '(.+)' not found\.$`)

// nameNpmPackageExtends words the cause of a config that extends a package. The sidecar is sent the committed tree and no
// node_modules, so the compiler reports the base as "File '<package path>' not found.", which reads as a typo in a path
// that exists. The code, the coverage verdict and the files analysed do not change; only the message does, and only for a
// specifier that the config itself names as a bare package specifier.
func nameNpmPackageExtends(model Model, snapshot fs.FS) Model {
	diagnostics := slices.Clone(model.Coverage.Diagnostics)
	renamed := false
	for i, diagnostic := range diagnostics {
		if specifier, ok := npmPackageExtendsOf(snapshot, diagnostic); ok {
			diagnostics[i].Message = npmPackageExtendsMessage(diagnostic.Path, specifier)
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

func npmPackageExtendsOf(snapshot fs.FS, diagnostic Diagnostic) (string, bool) {
	if diagnostic.Code != diagTSConfig {
		return "", false
	}
	match := compilerFileNotFound.FindStringSubmatch(diagnostic.Message)
	if match == nil || !isBarePackageSpecifier(match[1]) {
		return "", false
	}
	return match[1], configNamesExtendsBase(snapshot, diagnostic.Path, match[1])
}

// isBarePackageSpecifier is true for a name that resolves through node_modules: not a relative path, an absolute path, or
// a drive path.
func isBarePackageSpecifier(spec string) bool {
	return spec != "" && !isRelativeExtendsSpec(spec) && !path.IsAbs(spec) && !strings.Contains(spec, `\`) && !strings.Contains(spec, ":")
}

// configNamesExtendsBase reports whether the config at configPath names spec as an extends base, so a diagnostic about some other
// missing file is never reworded.
func configNamesExtendsBase(snapshot fs.FS, configPath, spec string) bool {
	info, err := fs.Stat(snapshot, configPath)
	if err != nil || !info.Mode().IsRegular() || info.Size() > maxTSSidecarExtendsConfigBytes {
		return false
	}
	content, err := fs.ReadFile(snapshot, configPath)
	if err != nil {
		return false
	}
	for _, quoted := range extendsRawSpecs(content) {
		if unquoted, err := strconv.Unquote(`"` + string(quoted) + `"`); err == nil && unquoted == spec {
			return true
		}
	}
	return false
}

func npmPackageExtendsMessage(configPath, spec string) string {
	return fmt.Sprintf("%s extends '%s', which is in an npm package. Coach reads the committed tree and does not read node_modules, so that configuration was not read and this project's settings are incomplete. "+
		"Reading a configuration that extends an npm package is not yet supported; run the scan without --fail-on-incomplete-coverage to see what Coach could read, with this gap reported.", configPath, spec)
}
