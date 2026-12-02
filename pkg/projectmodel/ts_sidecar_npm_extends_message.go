package projectmodel

import (
	"fmt"
	"strings"
)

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
