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

var (
	compilerFileNotFound = regexp.MustCompile(`^File '(.+)' not found\.$`)
	compilerCannotRead   = regexp.MustCompile(`^Cannot read file '(.+)'\.$`)
)

// nameNpmPackageExtends words the cause of a config that extends a package. The sidecar is sent no node_modules, so the compiler
// reports the base as "File '<package path>' not found.", which reads as a typo in a path that exists. The code, the coverage
// verdict and the files analysed do not change; only the message does, and only for a path that a config on the diagnostic's own
// extends chain writes as a bare package specifier or as a relative path into node_modules.
func nameNpmPackageExtends(model Model, snapshot fs.FS) Model {
	diagnostics := slices.Clone(model.Coverage.Diagnostics)
	renamed := false
	for i, diagnostic := range diagnostics {
		if config, specifier, ok := npmPackageExtendsOf(snapshot, diagnostic); ok {
			diagnostics[i].Message = npmPackageExtendsMessage(config, specifier, model.Coverage.Counts)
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

// npmPackageExtendsOf returns the config that extends the package the diagnostic is about, and the spec it writes. The
// compiler attaches the diagnostic to the config it was opening, which can be several relative extends away from the config
// that writes the spec, so the chain is followed from the diagnostic's path.
func npmPackageExtendsOf(snapshot fs.FS, diagnostic Diagnostic) (config, specifier string, ok bool) {
	if diagnostic.Code != diagTSConfig {
		return "", "", false
	}
	if match := compilerFileNotFound.FindStringSubmatch(diagnostic.Message); match != nil {
		return configNamingExtendsBase(snapshot, diagnostic.Path, func(config, spec string) bool { return writesMissingPackage(config, spec, match[1]) })
	}
	if match := compilerCannotRead.FindStringSubmatch(diagnostic.Message); match != nil {
		return configNamingExtendsBase(snapshot, diagnostic.Path, func(config, spec string) bool { return pointsIntoNodeModules(config, spec, match[1]) })
	}
	return "", "", false
}

// pointsIntoNodeModules is true for a relative spec in config that resolves into node_modules, to the file the compiler
// could not read. The compiler words the path relative to the repository, and without a leading directory for a base above
// the config, so the two are compared from the end.
func pointsIntoNodeModules(config, spec, unreadable string) bool {
	if !isRelativeExtendsSpec(spec) {
		return false
	}
	target := path.Join(path.Dir(config), spec)
	return isWithinNodeModules(target) && strings.HasSuffix(target, strings.TrimPrefix(unreadable, "/"))
}

// writesMissingPackage is true when spec, as written in config, is the path the compiler could not find and it names a package:
// a bare specifier, or a relative path that resolves into node_modules.
func writesMissingPackage(config, spec, missing string) bool {
	if spec != missing {
		return false
	}
	return isBarePackageSpecifier(spec) || (isRelativeExtendsSpec(spec) && isWithinNodeModules(path.Join(path.Dir(config), spec)))
}

// isBarePackageSpecifier is true for a name that resolves through node_modules: not a relative path, an absolute path, or
// a drive path.
func isBarePackageSpecifier(spec string) bool {
	return !isRelativeExtendsSpec(spec) && !path.IsAbs(spec) && !strings.Contains(spec, `\`) && !strings.Contains(spec, ":")
}
