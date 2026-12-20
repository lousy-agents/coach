package doctor

import (
	"fmt"
	"strconv"
	"strings"
)

type versionFile struct {
	SpecVersion string `json:"spec_version"`
}

func decodeVersionFile(name string, body []byte, data specData) (specData, error) {
	var file versionFile
	if err := decodeStrict(name, body, &file); err != nil {
		return data, err
	}
	if _, err := parseSpecVersion(file.SpecVersion); err != nil {
		return data, fmt.Errorf("%s: spec_version: %w", name, err)
	}
	data.Version = file.SpecVersion
	return data, nil
}

// parseSpecVersion reads MAJOR.MINOR.PATCH: three decimal numbers with no leading zeros, and no pre-release or build
// suffix, since a report carries the one version its spec data has (AC-8.5).
func parseSpecVersion(version string) ([3]uint64, error) {
	var parts [3]uint64
	fields := strings.Split(version, ".")
	if len(fields) != len(parts) {
		return parts, fmt.Errorf("%q is not MAJOR.MINOR.PATCH", version)
	}
	for i, field := range fields {
		number, err := parseVersionNumber(field)
		if err != nil {
			return parts, fmt.Errorf("%q is not MAJOR.MINOR.PATCH: %w", version, err)
		}
		parts[i] = number
	}
	return parts, nil
}

func parseVersionNumber(field string) (uint64, error) {
	if !isDecimal(field) {
		return 0, fmt.Errorf("%q is not a decimal number", field)
	}
	if len(field) > 1 && field[0] == '0' {
		return 0, fmt.Errorf("%q has a leading zero", field)
	}
	return strconv.ParseUint(field, 10, 64)
}
