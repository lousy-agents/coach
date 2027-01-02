package tstoolchain

import (
	"fmt"
	"os/exec"
	"slices"
	"strings"

	"github.com/lousy-agents/coach/internal/codesignalcli/projectreadiness"
)

const (
	unchangedRouteLead = ". To scan it without changing "
	miseRefusalLead    = ". Coach found mise "
)

// MiseOnPath is whether there is a mise to run at all. A mise that is there but refused, unreadable or hazardously
// configured is never reported as not installed.
func MiseOnPath() bool {
	_, err := exec.LookPath("mise")
	return err == nil
}

func acceptedMisePhrase() string {
	return "This Coach accepts mise " + strings.Join(miseSupportedYears, " and ")
}

// MiseRefusal is the message for a mise release Coach refuses: what was found, what is accepted, and the way out, ending
// with the command to rerun. No `mise use` step is part of it, because with that mise the step changes nothing.
func MiseRefusal(version, rerun string) string {
	found := fmt.Sprintf("Coach found mise %s. %s", escapedValue(version), acceptedMisePhrase())
	install := fmt.Sprintf("install mise %s, then rerun: `%s`", miseNamedRelease, rerun)
	way := ". I" + strings.TrimPrefix(install, "i")
	if year, ok := miseCalverYear(version); ok && year > slices.Max(miseSupportedYears) {
		way = fmt.Sprintf(", so `mise use` will not change this result. Upgrade Coach if a newer release accepts mise %s. Otherwise %s", year, install)
	}
	return found + way + fmt.Sprintf("\nWith the mise.run installer or a release binary, run `mise self-update %[1]s`. With a package manager, install that version with it. If it cannot, download it from https://github.com/jdx/mise/releases/tag/v%[1]s, check it against the published checksums, and put it first on `PATH`. This changes mise for all your projects.", miseNamedRelease)
}

// RefusedMiseGuidance replaces the mise route of a compiler check's wording with the refusal of the mise on PATH. It is
// false for a check with no such route, which has no mise step to replace.
func RefusedMiseGuidance(detail, version, rerun string) (string, bool) {
	head, _, found := strings.Cut(detail, unchangedRouteLead)
	if !found {
		head, _, found = strings.Cut(detail, miseRefusalLead)
	}
	if version == "" || !found || !IsUnsupportedTypescriptGuidance(detail) {
		return detail, false
	}
	return head + ". " + MiseRefusal(version, rerun), true
}

// RefusedMiseVersion is the mise release on PATH that a choice was refused for, or "" when none was.
func RefusedMiseVersion(choices []projectreadiness.MiseChoice) string {
	for _, choice := range choices {
		if choice.RefusedVersion != "" {
			return choice.RefusedVersion
		}
	}
	return ""
}

// refusedMiseScopeDetail says what a refused mise release means for one mise scope. wayOut is the refusal in full, for a
// result whose compiler check does not already carry it.
func refusedMiseScopeDetail(version, scope, wayOut string) string {
	if wayOut != "" {
		return "Coach did not read " + scope + " for TypeScript. " + wayOut
	}
	return fmt.Sprintf("Coach found mise %s. %s, so it did not read %s for TypeScript.", escapedValue(version), acceptedMisePhrase(), scope)
}
