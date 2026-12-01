package tstoolchain

import (
	"strconv"
	"strings"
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

// DeclarationExcludesSupportedTypescript reports whether a declared range can never admit the supported compiler: a caret
// or tilde range, or an exact version, whose bounds leave out 7.0.2. Any other form is not judged, so it keeps its own
// reasons rather than taking the wording.
func DeclarationExcludesSupportedTypescript(declared string) bool {
	operator, version := "", strings.TrimSpace(declared)
	if strings.HasPrefix(version, "^") || strings.HasPrefix(version, "~") {
		operator, version = version[:1], version[1:]
	}
	low, ok := parseTypescriptVersion(version)
	if !ok {
		return false
	}
	return !rangeAdmitsSupportedTypescript(operator, low)
}

// rangeAdmitsSupportedTypescript is whether the range (operator, low bound) admits the supported compiler.
func rangeAdmitsSupportedTypescript(operator string, low [3]int) bool {
	supported, _ := parseTypescriptVersion(NewestSupportedTypescriptVersion())
	if compareTypescriptVersions(supported, low) < 0 {
		return false
	}
	switch {
	case operator == "~":
		return supported[0] == low[0] && supported[1] == low[1]
	case operator == "^" && low[0] > 0:
		return supported[0] == low[0]
	case operator == "^" && low[1] > 0:
		return supported[0] == 0 && supported[1] == low[1]
	default:
		return compareTypescriptVersions(supported, low) == 0
	}
}

func parseTypescriptVersion(version string) ([3]int, bool) {
	var parsed [3]int
	parts := strings.Split(version, ".")
	if len(parts) != 3 {
		return parsed, false
	}
	for i, part := range parts {
		n, err := strconv.Atoi(part)
		if err != nil || n < 0 {
			return parsed, false
		}
		parsed[i] = n
	}
	return parsed, true
}

func compareTypescriptVersions(a, b [3]int) int {
	for i := range a {
		if a[i] != b[i] {
			if a[i] < b[i] {
				return -1
			}
			return 1
		}
	}
	return 0
}

// IsUnsupportedTypescriptGuidance is whether a detail is the wording, so a caller can carry it without carrying any other
// detail a missing compiler has.
func IsUnsupportedTypescriptGuidance(detail string) bool {
	return strings.HasPrefix(detail, "Coach analyses with TypeScript 7.0.2")
}
