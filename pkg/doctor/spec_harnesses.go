package doctor

import (
	"fmt"
	"slices"
)

// harnessFootprint is how a harness shows itself in a tree. A file matching a primary indicator belongs to it; an
// indicator ending in "/" names a directory.
type harnessFootprint struct {
	Name              string   `json:"name"`
	PrimaryIndicators []string `json:"primary_indicators"`
}

type harnessesFile struct {
	Harnesses []harnessFootprint `json:"harnesses"`
}

func decodeHarnessesFile(name string, body []byte, data specData) (specData, error) {
	var file harnessesFile
	if err := decodeStrict(name, body, &file); err != nil {
		return data, err
	}
	err := firstError(
		func() error { return eachUnmet("harnesses", file.Harnesses, validateHarness) },
		func() error { return requireUnique("harness", file.Harnesses, harnessName) },
	)
	if err != nil {
		return data, fmt.Errorf("%s: %w", name, err)
	}
	data.Harnesses = file.Harnesses
	return data, nil
}

func harnessName(h harnessFootprint) string { return h.Name }

func validateHarness(harness harnessFootprint) error {
	return firstUnmet(
		require(isKebabName(harness.Name) && harness.Name != appliesToAllHarnesses,
			"name %q is not a kebab-case harness name", harness.Name),
		require(len(harness.PrimaryIndicators) > 0, "harness %q: primary_indicators is required", harness.Name),
		require(!slices.ContainsFunc(harness.PrimaryIndicators, isNotRepoPathOrDirectory),
			"harness %q: primary_indicators holds a value that is not a repo path", harness.Name),
	)
}

func isNotRepoPathOrDirectory(p string) bool { return !isRepoPathOrDirectory(p) }

func (s specData) hasHarness(name string) bool {
	return slices.ContainsFunc(s.Harnesses, func(h harnessFootprint) bool { return h.Name == name })
}
