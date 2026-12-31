package tstoolchain

import (
	"regexp"
	"slices"
	"strings"

	"github.com/Masterminds/semver/v3"
)

// SupportedTypescriptVersions is the compiled-in set of exact TypeScript
// compiler versions this build will load, ascending. TypeScript does not
// follow semantic versioning and the analyzer depends on
// typescript/unstable/* subpaths, so no range is promised.
var SupportedTypescriptVersions = []string{"7.0.2"}

func NewestSupportedTypescriptVersion() string {
	return SupportedTypescriptVersions[len(SupportedTypescriptVersions)-1]
}

// SupportedTypescriptPhrase is the whole supported set as a message names it: "7.0.2", or "7.0.2 or 7.1.2".
func SupportedTypescriptPhrase() string {
	last := len(SupportedTypescriptVersions) - 1
	if last == 0 {
		return SupportedTypescriptVersions[0]
	}
	return strings.Join(SupportedTypescriptVersions[:last], ", ") + " or " + SupportedTypescriptVersions[last]
}

// TargetTypescriptVersion is the one version Coach tells a project to use: the newest supported version its declared
// range admits, or the newest supported version when the range admits none, cannot be read or is absent.
func TargetTypescriptVersion(declared string) string {
	constraint, err := semver.NewConstraint(declared)
	if err != nil {
		return NewestSupportedTypescriptVersion()
	}
	for _, supported := range slices.Backward(SupportedTypescriptVersions) {
		if admits(constraint, supported) {
			return supported
		}
	}
	return NewestSupportedTypescriptVersion()
}

func admits(constraint *semver.Constraints, version string) bool {
	parsed, err := semver.NewVersion(version)
	return err == nil && constraint.Check(parsed)
}

func IsSupportedTypescriptVersion(version string) bool {
	for _, candidate := range SupportedTypescriptVersions {
		if candidate == version {
			return true
		}
	}
	return false
}

func SupportedTypescriptVersionsCopy() []string {
	out := make([]string, len(SupportedTypescriptVersions))
	copy(out, SupportedTypescriptVersions)
	return out
}

var exactVersionPattern = regexp.MustCompile(`^\d+\.\d+\.\d+(-[0-9A-Za-z.-]+)?(\+[0-9A-Za-z.-]+)?$`)

func IsExactVersion(value string) bool {
	return exactVersionPattern.MatchString(strings.TrimSpace(value))
}

func DedupeStrings(values []string) []string {
	seen := make(map[string]struct{}, len(values))
	out := make([]string, 0, len(values))
	for _, value := range values {
		if _, exists := seen[value]; exists {
			continue
		}
		seen[value] = struct{}{}
		out = append(out, value)
	}
	return out
}
