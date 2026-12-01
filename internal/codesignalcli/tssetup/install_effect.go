package tssetup

import (
	"strings"

	"github.com/Masterminds/semver/v3"

	"github.com/lousy-agents/coach/internal/codesignalcli/projectreadiness"
	"github.com/lousy-agents/coach/internal/codesignalcli/tstoolchain"
)

// installCanChange is whether running the project's own install could change what the compiler check reports: the
// declared range admits a supported version, and the compiler already installed, if there is one, does not satisfy that
// range (an install of a range it already satisfies leaves it as it is). A declaration that is missing, or that is not a
// version range (a dist-tag, a workspace or git specifier), cannot be judged, so it is not asked for (#1091).
func installCanChange(compiler projectreadiness.Check) bool {
	declared := strings.TrimSpace(compiler.DeclaredVersion)
	if declared == "" {
		return false
	}
	constraint, err := semver.NewConstraint(declared)
	if err != nil || !admitsSupportedVersion(constraint) {
		return false
	}
	installed, err := semver.NewVersion(compiler.FoundVersion)
	return err != nil || !constraint.Check(installed)
}

func admitsSupportedVersion(constraint *semver.Constraints) bool {
	for _, supported := range tstoolchain.SupportedTypescriptVersions {
		if version, err := semver.NewVersion(supported); err == nil && constraint.Check(version) {
			return true
		}
	}
	return false
}
