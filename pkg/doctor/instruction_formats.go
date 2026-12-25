package doctor

import (
	"slices"
	"strings"
)

// instructionFormatOf returns the format of the instructions a harness loads from file, or "" when file is not an
// instruction file (docs/doctor/spec.md, "Which files are instructions").
func (s specData) instructionFormatOf(file string) string {
	if format := s.locationFormat(file); format != "" {
		return format
	}
	if isNestedClaudeRule(file) {
		return "claude-md"
	}
	if !strings.Contains(file, "/") {
		return ""
	}
	format := s.nestedFormat(baseName(file))
	if format != "claude-md" && s.inLocation(file) {
		return ""
	}
	return format
}

// locationFormat returns the format of the catalog location that loads file as instructions, or "" when none does.
func (s specData) locationFormat(file string) string {
	at := slices.IndexFunc(s.Catalog.Locations, func(location catalogLocation) bool {
		return location.InstructionFormat != "" && locationLoads(location, file)
	})
	if at < 0 {
		return ""
	}
	return s.Catalog.Locations[at].InstructionFormat
}
