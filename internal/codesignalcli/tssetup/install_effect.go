package tssetup

import (
	"strings"

	"github.com/Masterminds/semver/v3"

	"github.com/lousy-agents/coach/internal/codesignalcli/projectreadiness"
	"github.com/lousy-agents/coach/internal/codesignalcli/tstoolchain"
)

// installCanChange is whether running the project's own install is the next step: nothing is installed
// (typescript_compiler_missing) and the declared range admits a supported version. Anything installed but unsupported is
// typescript_version_mismatch, which another route handles, and a declaration that is missing, or that is not a version
// range (a dist-tag, a workspace or git specifier), cannot be judged. Following the instruction where this is false would
// print the same report again (#1091).
func installCanChange(compiler projectreadiness.Check) bool {
	if compiler.Code != projectreadiness.GapTypescriptCompilerMissing {
		return false
	}
	declared := strings.TrimSpace(compiler.DeclaredVersion)
	if declared == "" {
		return false
	}
	constraint, err := semver.NewConstraint(declared)
	return err == nil && admitsSupportedVersion(constraint)
}

func admitsSupportedVersion(constraint *semver.Constraints) bool {
	for _, supported := range tstoolchain.SupportedTypescriptVersions {
		if version, err := semver.NewVersion(supported); err == nil && constraint.Check(version) {
			return true
		}
	}
	return false
}
