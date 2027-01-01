package tstoolchain

import (
	"regexp"
	"slices"
	"strings"

	"github.com/Masterminds/semver/v3"
)

// SupportedTypescriptVersions is the compiled-in set of exact TypeScript
// compiler versions this build will load, ascending. TypeScript does not
// follow semantic versioning and the analyzer depends on API subpaths that a
// release can rename or change, as 7.1 did, so no range is promised.
var SupportedTypescriptVersions = []string{"7.0.2", "7.1.2"}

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

// TargetTypescriptVersion is the one version Coach tells a project to use, given the range each of its roots declares: the
// newest supported version that every range admitting any supported version admits, or the newest supported version when
// there is no such version. A range that admits none, cannot be read or is absent has no say.
func TargetTypescriptVersion(declared ...string) string {
	var constraints []*semver.Constraints
	for _, value := range declared {
		constraint, err := semver.NewConstraint(value)
		if err == nil && slices.ContainsFunc(SupportedTypescriptVersions, func(v string) bool { return admits(constraint, v) }) {
			constraints = append(constraints, constraint)
		}
	}
	for _, supported := range slices.Backward(SupportedTypescriptVersions) {
		if !slices.ContainsFunc(constraints, func(c *semver.Constraints) bool { return !admits(c, supported) }) {
			return supported
		}
	}
	return NewestSupportedTypescriptVersion()
}

// DeclarationExcludesVersion is whether declared is a range that can be read and does not admit version.
func DeclarationExcludesVersion(declared, version string) bool {
	constraint, err := semver.NewConstraint(declared)
	return err == nil && !admits(constraint, version)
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
