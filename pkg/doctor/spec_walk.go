package doctor

import (
	"fmt"
	"slices"
)

// walkSkips are the directories the walk does not enter. Each rule looks only at segments inside the tree, never at
// the root's own name (DR-6).
type walkSkips struct {
	// DirectoryNames are skipped at any depth.
	DirectoryNames []string `json:"directory_names"`
	// ParentChildDirectories are skipped only below a directory named Parent, so tests/fixtures is skipped and
	// src/fixtures is not.
	ParentChildDirectories []parentChildDirectory `json:"parent_child_directories"`
}

type parentChildDirectory struct {
	Parent string `json:"parent"`
	Child  string `json:"child"`
}

// specLimits holds the defaults a zero Limits field takes, and the import depth Claude Code documents (DR-17).
type specLimits struct {
	Defaults      Limits `json:"defaults"`
	MaxImportHops int    `json:"max_import_hops"`
}

func decodeSkipsFile(name string, body []byte, data specData) (specData, error) {
	var skips walkSkips
	if err := decodeStrict(name, body, &skips); err != nil {
		return data, err
	}
	if err := validateSkips(skips); err != nil {
		return data, fmt.Errorf("%s: %w", name, err)
	}
	data.Skips = skips
	return data, nil
}

func validateSkips(skips walkSkips) error {
	_, repeated := duplicateIn(skips.DirectoryNames)
	return firstUnmet(
		require(len(skips.DirectoryNames) > 0, "directory_names is required"),
		require(len(skips.ParentChildDirectories) > 0, "parent_child_directories is required"),
		require(!slices.ContainsFunc(skips.DirectoryNames, isNotPathSegment) && !repeated,
			"directory_names must each be one directory name, named once"),
		require(!slices.ContainsFunc(skips.ParentChildDirectories, isNotSegmentPair),
			"parent_child_directories: parent and child must each be one directory name"),
	)
}

func isNotPathSegment(name string) bool { return !isPathSegment(name) }

func isNotSegmentPair(pair parentChildDirectory) bool {
	return !isPathSegment(pair.Parent) || !isPathSegment(pair.Child)
}

func decodeLimitsFile(name string, body []byte, data specData) (specData, error) {
	var limits specLimits
	if err := decodeStrict(name, body, &limits); err != nil {
		return data, err
	}
	err := firstUnmet(
		require(limits.Defaults.MaxDepth > 0, "defaults.max_depth must be 1 or more"),
		require(limits.Defaults.MaxEntries > 0, "defaults.max_entries must be 1 or more"),
		require(limits.Defaults.MaxLinkCopies > 0, "defaults.max_link_copies must be 1 or more"),
		require(limits.Defaults.MaxFileBytes > 0, "defaults.max_file_bytes must be 1 or more"),
		require(limits.Defaults.MaxEdges > 0, "defaults.max_edges must be 1 or more"),
		require(limits.Defaults.MaxIgnoreBytes > 0, "defaults.max_ignore_bytes must be 1 or more"),
		require(limits.Defaults.MaxIgnoreSteps > 0, "defaults.max_ignore_steps must be 1 or more"),
		require(limits.Defaults.MaxApplyToBytes > 0, "defaults.max_apply_to_bytes must be 1 or more"),
		require(limits.Defaults.MaxRulePathsBytes > 0, "defaults.max_rule_paths_bytes must be 1 or more"),
		require(limits.MaxImportHops > 0, "max_import_hops must be 1 or more"),
		require(limits.Defaults.MaxRelatedLocations > 0, "defaults.max_related_locations must be 1 or more"),
		require(limits.Defaults.MaxFindingsPerRule > 0, "defaults.max_findings_per_rule must be 1 or more"),
		require(limits.Defaults.MaxReferences > 0, "defaults.max_references must be 1 or more"),
	)
	if err != nil {
		return data, fmt.Errorf("%s: %w", name, err)
	}
	data.Limits = limits
	return data, nil
}
