package tstoolchain

import (
	"strings"

	"github.com/Masterminds/semver/v3"

	"github.com/lousy-agents/coach/internal/codesignalcli/projectreadiness"
)

// UnsupportedTypescriptGuidance is what Coach tells a user whose installed TypeScript is outside the supported set and
// who has no supported compiler to scan with. declared is the project's declared range, or "" when the project declares
// no TypeScript at all, which takes the variant wording.
func UnsupportedTypescriptGuidance(declared, installed string) string {
	const globalPin = "That is a global mise pin: a bare tsc outside projects with their own pin becomes 7.0.2; undo with mise unuse -g npm:typescript. If mise is not installed: https://mise.jdx.dev/getting-started.html"
	if declared == "" {
		return "Coach analyses with TypeScript 7.0.2; this project does not declare typescript. To scan it without changing package.json, the lockfile or node_modules, run: mise use -g npm:typescript@7.0.2, then rerun this scan. " + globalPin
	}
	installedClause := "(installed " + installed + ")"
	if installed == "" {
		installedClause = "(no TypeScript installed)"
	}
	return "Coach analyses with TypeScript 7.0.2. This project declares " + declared + " " + installedClause + ". To scan it without changing the project, make 7.0.2 available through mise: mise use -g npm:typescript@7.0.2. " + globalPin
}

// DeclarationExcludesSupportedTypescript reports whether a declared range can never admit the supported compiler. A
// declaration the constraint parser cannot read keeps its own reasons rather than taking the wording.
func DeclarationExcludesSupportedTypescript(declared string) bool {
	constraint, err := semver.NewConstraint(strings.TrimSpace(declared))
	if err != nil {
		return false
	}
	supported, err := semver.NewVersion(NewestSupportedTypescriptVersion())
	return err == nil && !constraint.Check(supported)
}

// CarriesUnsupportedGuidance is whether a readiness compiler check carries the unsupported-TypeScript wording: a version
// mismatch, or a missing compiler whose declaration an install cannot satisfy. Every surface that shows the wording asks
// this one question, so the surfaces cannot disagree.
func CarriesUnsupportedGuidance(check projectreadiness.Check) bool {
	return check.Code == projectreadiness.GapTypescriptVersionMismatch || IsUnsupportedTypescriptGuidance(check.Detail)
}

// GuidanceOf is the wording a readiness compiler check carries, or "" when it carries none.
func GuidanceOf(check projectreadiness.Check) string {
	if !CarriesUnsupportedGuidance(check) {
		return ""
	}
	return check.Detail
}

// GuidanceOfResult is the wording a readiness result's compiler check carries, or "" when there is no result or it carries none.
func GuidanceOfResult(result *projectreadiness.Result) string {
	if result == nil {
		return ""
	}
	return GuidanceOf(result.Checks.Compiler)
}

// IsUnsupportedTypescriptGuidance is whether a detail is the wording, so a caller can carry it without carrying any other
// detail a missing compiler has.
func IsUnsupportedTypescriptGuidance(detail string) bool {
	return strings.HasPrefix(detail, "Coach analyses with TypeScript 7.0.2")
}
