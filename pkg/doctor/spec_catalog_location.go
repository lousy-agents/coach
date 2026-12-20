package doctor

import (
	"fmt"
	"slices"
)

// validateCatalogLocation checks one location against the matching rules docs/doctor/spec.md defines (AC-8.2).
func validateCatalogLocation(location catalogLocation, data specData) error {
	exact := location.Match == matchExact
	err := firstUnmet(
		require(isKebabName(location.ID), "id %q is not kebab-case", location.ID),
		require(isRepoPath(location.Path), "path %q is not a repo path", location.Path),
		require(matchKindValues[location.Match], "match %q is not exact or directory-prefix", location.Match),
		require(!exact || location.FileSuffix == "", "file_suffix applies only to a directory-prefix location"),
		require(!exact || location.IncludeSubdirectories == nil,
			"include_subdirectories applies only to a directory-prefix location"),
		require(location.FileSuffix == "" || isPathSegment(location.FileSuffix),
			"file_suffix %q is not part of one file name", location.FileSuffix),
		require(constructValues[location.PrimaryConstruct],
			"primary_construct %q is not a known construct", location.PrimaryConstruct),
		requireSecondaryConstructs(location),
		require(location.InstructionFormat == "" || instructionFormatValues[location.InstructionFormat],
			"instruction_format %q is not a known format", location.InstructionFormat),
		require(len(location.HarnessHints) > 0, "harness_hints is required"),
		require(!slices.ContainsFunc(location.HarnessHints, isNotHarnessIn(data)),
			"harness_hints names a harness that is not in harnesses.json"),
	)
	if err != nil {
		return fmt.Errorf("location %q: %w", location.ID, err)
	}
	return nil
}

func requireSecondaryConstructs(location catalogLocation) requirement {
	constructs := append([]string{location.PrimaryConstruct}, location.SecondaryConstructs...)
	_, repeated := duplicateIn(constructs)
	known := !slices.ContainsFunc(location.SecondaryConstructs, func(c string) bool { return !constructValues[c] })
	return require(known && !repeated, "secondary_constructs must be known constructs, each named once")
}

func isNotHarnessIn(data specData) func(string) bool {
	return func(name string) bool { return !data.hasHarness(name) }
}
