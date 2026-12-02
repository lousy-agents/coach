package projectmodel

import (
	"fmt"
	"strings"
)

func npmPackageExtendsMessage(configPath, spec string, nothingAnalysed bool) string {
	message := fmt.Sprintf("%s extends '%s', which is in an npm package. Coach reads the committed tree and does not read node_modules, so that configuration was not read and this project's settings are incomplete. "+
		"%s "+
		"Reading a configuration that extends an npm package is not yet supported. If this scan used --fail-on-incomplete-coverage, run it without that flag to see what Coach could read with default compiler settings, with this gap reported.", configPath, spec, analysedClause(nothingAnalysed))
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

func analysedClause(nothingAnalysed bool) string {
	if nothingAnalysed {
		return "No file of this project was analysed with the settings Coach could read."
	}
	return "The project's files were still analysed, and project rules ran on them, with only the settings Coach could read."
}
