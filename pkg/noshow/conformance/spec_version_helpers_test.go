package conformance

import (
	"cmp"
	"errors"
	"regexp"
	"strconv"
)

var specVersionPattern = regexp.MustCompile(`^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$`)

// parseSpecVersion reads MAJOR.MINOR.PATCH, the only form spec_version takes.
func parseSpecVersion(version string) ([3]int, error) {
	match := specVersionPattern.FindStringSubmatch(version)
	if match == nil {
		return [3]int{}, errors.New("want MAJOR.MINOR.PATCH")
	}
	var parts [3]int
	for i := range parts {
		part, err := strconv.Atoi(match[i+1])
		if err != nil {
			return [3]int{}, err
		}
		parts[i] = part
	}
	return parts, nil
}

// specVersionBefore reports whether version a is older than b. Both have been parsed already.
func specVersionBefore(a, b [3]int) bool {
	for i := range a {
		if c := cmp.Compare(a[i], b[i]); c != 0 {
			return c < 0
		}
	}
	return false
}
