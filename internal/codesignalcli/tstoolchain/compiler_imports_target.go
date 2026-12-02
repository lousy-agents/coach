package tstoolchain

import "encoding/json"

// importsLeavePackage is whether any target of the package.json "imports" field, at any depth of conditions and fallbacks, is not
// a file under the package. An imports target may name another package, which Node then looks for in node_modules, so a target
// that does not start with "./" is refused whatever it names. A pattern target ("./dist/enums/*.js") is judged by its form, and
// a literal target also by where it really is.
func importsLeavePackage(realDir string, raw json.RawMessage) bool {
	for _, target := range importTargets(raw) {
		if !isPackageTarget(target) || (!containsWildcard(target) && targetOutsidePackage(realDir, target)) {
			return true
		}
	}
	return false
}

// importTargets are every string that an imports value names: the value itself, each member of an array of fallbacks, and the
// values of a condition map, recursively.
func importTargets(raw json.RawMessage) []string {
	var single string
	if json.Unmarshal(raw, &single) == nil {
		return []string{single}
	}
	var fallbacks []json.RawMessage
	if json.Unmarshal(raw, &fallbacks) == nil {
		return importTargetsOfAll(fallbacks)
	}
	var entries map[string]json.RawMessage
	if json.Unmarshal(raw, &entries) != nil {
		return nil
	}
	values := make([]json.RawMessage, 0, len(entries))
	for _, value := range entries {
		values = append(values, value)
	}
	return importTargetsOfAll(values)
}

func importTargetsOfAll(values []json.RawMessage) []string {
	var targets []string
	for _, value := range values {
		targets = append(targets, importTargets(value)...)
	}
	return targets
}

func containsWildcard(target string) bool {
	for _, r := range target {
		if r == '*' {
			return true
		}
	}
	return false
}
