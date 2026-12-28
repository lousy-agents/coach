package conformance

import (
	"maps"
	"slices"
	"strconv"
	"strings"
)

func valueDifferences(pointer string, want, got any) []string {
	switch wantValue := want.(type) {
	case map[string]any:
		if gotValue, ok := got.(map[string]any); ok {
			return objectDifferences(pointer, wantValue, gotValue)
		}
	case []any:
		if gotValue, ok := got.([]any); ok {
			return arrayDifferences(pointer, wantValue, gotValue)
		}
	default:
		if want == got {
			return nil
		}
	}
	return []string{difference(pointer, shown(want), shown(got))}
}

func objectDifferences(pointer string, want, got map[string]any) []string {
	keys := slices.Collect(maps.Keys(want))
	for key := range got {
		if _, found := want[key]; !found {
			keys = append(keys, key)
		}
	}
	slices.Sort(keys)
	var differences []string
	for _, key := range keys {
		wantValue, inWant := want[key]
		gotValue, inGot := got[key]
		differences = append(differences, memberDifferences(pointer+"/"+escapePointerToken(key), wantValue, inWant, gotValue, inGot)...)
	}
	return differences
}

func arrayDifferences(pointer string, want, got []any) []string {
	var differences []string
	for i := range max(len(want), len(got)) {
		inWant, inGot := i < len(want), i < len(got)
		var wantValue, gotValue any
		if inWant {
			wantValue = want[i]
		}
		if inGot {
			gotValue = got[i]
		}
		differences = append(differences, memberDifferences(pointer+"/"+strconv.Itoa(i), wantValue, inWant, gotValue, inGot)...)
	}
	return differences
}

func memberDifferences(pointer string, want any, inWant bool, got any, inGot bool) []string {
	switch {
	case !inGot:
		return []string{difference(pointer, shown(want), "nothing")}
	case !inWant:
		return []string{difference(pointer, "nothing", shown(got))}
	}
	return valueDifferences(pointer, want, got)
}

// escapePointerToken escapes a member name for a JSON pointer, "~" before "/" as RFC 6901 section 3 requires.
func escapePointerToken(token string) string {
	return strings.ReplaceAll(strings.ReplaceAll(token, "~", "~0"), "/", "~1")
}
