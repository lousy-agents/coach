package projectmodel

import (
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
