package projectcheck

import (
	"github.com/lousy-agents/coach/internal/codesignalcli/projectreadiness"
	"github.com/lousy-agents/coach/internal/codesignalcli/tstoolchain"
)

// installableDeclaration is whether the project's own package manager could land a supported compiler: the manifest
// declares one of the supported versions, each of which is exact. A range, no declaration, or an unsupported version is
// a choice that would leave the compiler check failing as it was.
func installableDeclaration(declaration string) bool {
	return tstoolchain.IsSupportedTypescriptVersion(declaration)
}

// packageManagerGapEntries: the four package_manager_* codes are
// setup-scoped, reported only while checks.Compiler has not passed, and
// rejecting one installation choice (the project adapter, or a specific
// mise origin) never withholds a different, still-verified choice. It
// returns the package-manager gaps/next-actions to append, their worst
// status contribution, and the Kind of every choice verified as usable for
// compiler preparation.
func packageManagerGapEntries(checks projectreadiness.Checks, miseChoices []projectreadiness.MiseChoice) (gaps []projectreadiness.Gap, actions []projectreadiness.NextAction, status projectreadiness.Status, verified []string) {
	status = projectreadiness.StatusReady
	if checks.Compiler.State == projectreadiness.Pass {
		return nil, nil, status, nil
	}

	if checks.PackageManager.State == projectreadiness.Pass && checks.PackageManager.Kind != "" && installableDeclaration(checks.Compiler.DeclaredVersion) {
		verified = append(verified, checks.PackageManager.Kind)
	}
	if checks.PackageManager.State == projectreadiness.Fail && projectreadiness.IsPackageManagerGapCode(checks.PackageManager.Code) {
		gaps, actions, status = appendPackageManagerFinding(gaps, actions, status, checks.PackageManager.Code, checks.PackageManager.Kind, checks.PackageManager.FoundVersion, "")
	}

	for _, choice := range miseChoices {
		if choice.Verified {
			verified = append(verified, choice.Kind)
			continue
		}
		if !projectreadiness.IsPackageManagerGapCode(choice.Code) {
			continue
		}
		gaps, actions, status = appendPackageManagerFinding(gaps, actions, status, choice.Code, choice.Kind, "", miseScopeDetail(choice))
	}

	return gaps, actions, status, verified
}

// appendPackageManagerFinding's foundVersion is set only for the project
// adapter's own finding: it is a package manager's version, never mise's.
func appendPackageManagerFinding(gaps []projectreadiness.Gap, actions []projectreadiness.NextAction, status projectreadiness.Status, code, kind, foundVersion, detail string) ([]projectreadiness.Gap, []projectreadiness.NextAction, projectreadiness.Status) {
	gaps = append(gaps, projectreadiness.Gap{Code: code, PackageManagerKind: kind})
	if actionKind, ok := projectreadiness.NextActionForGapCode(code); ok {
		actions = append(actions, projectreadiness.NextAction{Kind: actionKind, Executable: projectreadiness.NextActionExecutable(actionKind), PackageManagerKind: kind, FoundVersion: foundVersion, Detail: detail})
	}
	status = raiseStatus(status, projectreadiness.StatusForGapCode(code))
	return gaps, actions, status
}

// miseScopeDetail says what a mise scope Coach could not check means for the scan: it is a setup route Coach could not
// verify, not a step the scan needs, and without mise the project's own TypeScript is used.
func miseScopeDetail(choice projectreadiness.MiseChoice) string {
	var scope string
	switch choice.Kind {
	case tstoolchain.OriginMiseProject:
		scope = "this project's mise config"
	case tstoolchain.OriginMiseGlobal:
		scope = "your global mise config"
	default:
		return ""
	}
	switch choice.Code {
	case projectreadiness.GapPackageManagerVersionUnsupported:
		return refusedScopeMarker
	case projectreadiness.GapPackageManagerVersionUnverifiable:
		return "Coach could not run mise, or read its version, to check " + scope + " for TypeScript; this only matters if you use mise for TypeScript. Without mise, Coach uses the TypeScript this project installs."
	}
	return ""
}
