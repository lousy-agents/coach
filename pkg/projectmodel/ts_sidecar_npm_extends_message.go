package projectmodel

import (
	"fmt"
	"slices"
	"strings"
)

func npmPackageExtendsMessage(configPath, spec string, counts map[string]int) string {
	parts := []string{
		fmt.Sprintf("%s extends '%s', which is in an npm package. Coach does not read node_modules, so that configuration was not read and this project's settings are incomplete.", configPath, spec),
		analysedClause(counts),
		"Reading a configuration that extends an npm package is not yet supported. If this scan used --fail-on-incomplete-coverage, run it without that flag to see what Coach could read with the settings this configuration states itself, with this gap reported.",
	}
	if looksLikeRelativeFile(spec) {
		parts = append(parts, fmt.Sprintf("If '%s' is a file in this repository, a file in this repository is written './%s'.", spec, spec))
	}
	return strings.Join(slices.DeleteFunc(parts, func(part string) bool { return part == "" }), " ")
}

// looksLikeRelativeFile is true for a bare specifier that names a .json file with no directory part, which a person wrote
// as a repository file and tsc reads as a package.
func looksLikeRelativeFile(spec string) bool {
	return strings.HasSuffix(spec, ".json") && !strings.Contains(spec, "/")
}

// analysedClause says how many files the project analysis read with the settings it could. The count is the project analysis's own,
// the one project_coverage reports, so the sentence names that analysis, and no project and no rule. A model that carries no count
// says nothing.
func analysedClause(counts map[string]int) string {
	analysed, counted := counts["files_analyzed"]
	switch {
	case !counted:
		return ""
	case analysed == 0:
		return "The project analysis read no file with the settings Coach could read."
	case analysed == 1:
		return "The project analysis read 1 file, using only the settings Coach could read."
	}
	return fmt.Sprintf("The project analysis read %d files, using only the settings Coach could read.", analysed)
}
