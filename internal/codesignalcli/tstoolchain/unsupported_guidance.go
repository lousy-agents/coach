package tstoolchain

import (
	"strings"

	"github.com/Masterminds/semver/v3"

	"github.com/lousy-agents/coach/internal/codesignalcli/projectreadiness"
	"github.com/lousy-agents/coach/internal/codesignalcli/shellword"
)

// unsupportedGlobalPin is the closing paragraph of every unsupported-TypeScript wording: what the pin is, and how to undo it.
const unsupportedGlobalPin = "That is a global mise pin: a bare tsc in any directory without its own mise pin, including this project, becomes 7.0.2; undo with mise unuse -g npm:typescript." + miseInstallHint

const miseInstallHint = " If mise is not installed, install and activate it first: https://mise.jdx.dev/getting-started.html"

// ForUserWithMise is the wording for a user who has mise: without the sentence about installing it, and ending with the scan
// to rerun, because the scan that printed it exited 2.
func ForUserWithMise(guidance, rerun string) string {
	guidance = strings.Replace(guidance, "Then rerun this scan. ", "", 1)
	return strings.TrimSuffix(guidance, miseInstallHint) + "\nThen rerun: " + rerun
}

// UnsupportedTypescriptGuidance is what Coach tells a user whose installed TypeScript is outside the supported set and
// who has no supported compiler to scan with. declared is the project's declared range, or "" when the project declares
// no TypeScript at all, which takes the variant wording. installed is the version the mismatch found.
func UnsupportedTypescriptGuidance(declared, installed string, reason manifestReason) string {
	if declared == "" {
		return undeclaredTypescriptGuidance(reason)
	}
	return declaredTypescriptGuidance(declared, "(installed "+escapedValue(installed)+")")
}

// MissingCompilerGuidance is the wording for a missing compiler that an install cannot fix. found is the version of an
// install Coach found but cannot use, or "" when none was found, so the wording names what is there.
func MissingCompilerGuidance(declared, found string, reason manifestReason) string {
	if declared == "" {
		return undeclaredTypescriptGuidance(reason)
	}
	clause := "(no TypeScript installed)"
	if found != "" {
		clause = "(installed " + escapedValue(found) + ", which cannot be used)"
	}
	return declaredTypescriptGuidance(declared, clause)
}

func declaredTypescriptGuidance(declared, clause string) string {
	return "Coach analyses with TypeScript 7.0.2. This project declares " + escapedValue(declared) + " " + clause + ". To scan it without changing the project, make 7.0.2 available through mise, with this command:\n  mise use -g npm:typescript@7.0.2\n" + unsupportedGlobalPin
}

func undeclaredTypescriptGuidance(reason manifestReason) string {
	return undeclaredGuidancePrefix + reason.lead() + undeclaredGuidanceRemedy + ", the lockfile or node_modules, run this command:\n  mise use -g npm:typescript@7.0.2\nThen rerun this scan. " + unsupportedGlobalPin
}

// DeclarationExcludesSupportedTypescript reports whether a declared range can never admit the supported compiler. A
// declaration the constraint parser cannot read keeps its own reasons rather than taking the wording.
func DeclarationExcludesSupportedTypescript(declared string) bool {
	constraint, err := semver.NewConstraint(declared)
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

const (
	undeclaredGuidancePrefix = "Coach analyses with TypeScript 7.0.2; "
	undeclaredGuidanceRemedy = ". To scan it without changing package.json"
)

// UnreadableProjectLead is the sentence that names why the project's files could not be used, taken from the undeclared
// wording a compiler check carries, or "" when the wording says only that no TypeScript is declared or the file is absent.
func UnreadableProjectLead(detail string) string {
	rest, ok := strings.CutPrefix(detail, undeclaredGuidancePrefix)
	if !ok {
		return ""
	}
	lead, _, _ := strings.Cut(rest, undeclaredGuidanceRemedy)
	for _, prefix := range []string{couldNotReadLead, leavesRepositoryLead, tooManyFilesLead, exportsOutsideLead} {
		if strings.HasPrefix(lead, prefix) {
			return lead
		}
	}
	return ""
}

// IsUnsupportedTypescriptGuidance is whether a detail is the wording, so a caller can carry it without carrying any other
// detail a missing compiler has.
func IsUnsupportedTypescriptGuidance(detail string) bool {
	return strings.HasPrefix(detail, "Coach analyses with TypeScript 7.0.2")
}

// escapedValue is a value the repository or its install supplies, escaped for the wording. A printable value is returned as
// it is. Any other is quoted as Go quotes it, so a newline, a carriage return or an escape shows as \n, \r or \x1b and
// cannot start a line of its own or reach the terminal.
func escapedValue(value string) string {
	return shellword.Display(shownValue(value))
}
