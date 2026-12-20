package conformance

import (
	"fmt"
	"unicode/utf8"
)

const (
	// capabilitySymlinks marks a case that needs real symbolic links, which only some platforms can create.
	capabilitySymlinks = "symlinks"
	// capabilityNonUTF8Names marks a case that declares a name that is not UTF-8, which Linux file systems hold and
	// macOS and Windows file systems refuse.
	capabilityNonUTF8Names = "non_utf8_names"
	// capabilityPOSIXNames marks a case that declares a name or link text holding "\" or ":", which Linux and macOS
	// file systems hold and NTFS refuses (consensus panel Q17).
	capabilityPOSIXNames = "posix_names"
)

// knownCapabilities is closed: a case that needs anything else fails until the runner learns to provide it.
var knownCapabilities = map[string]bool{capabilitySymlinks: true, capabilityNonUTF8Names: true, capabilityPOSIXNames: true}

func validateCapabilities(spec caseSpec) error {
	seen := map[string]bool{}
	for _, capability := range spec.Requires {
		if !knownCapabilities[capability] {
			return fmt.Errorf("case.json requires unknown capability %q", capability)
		}
		if seen[capability] {
			return fmt.Errorf("case.json requires %q twice", capability)
		}
		seen[capability] = true
	}
	switch {
	case len(spec.Links) > 0 && !seen[capabilitySymlinks]:
		return fmt.Errorf("case.json declares links but does not require %q", capabilitySymlinks)
	case len(spec.Links) == 0 && seen[capabilitySymlinks]:
		return fmt.Errorf("case.json requires %q but declares no links", capabilitySymlinks)
	case spec.needsNonUTF8Names() && !seen[capabilityNonUTF8Names]:
		return fmt.Errorf("case.json declares a name that is not UTF-8 but does not require %q", capabilityNonUTF8Names)
	case !spec.needsNonUTF8Names() && seen[capabilityNonUTF8Names]:
		return fmt.Errorf("case.json requires %q but declares no name that is not UTF-8", capabilityNonUTF8Names)
	}
	return validatePOSIXNames(spec, seen[capabilityPOSIXNames])
}

func (spec caseSpec) needsSymlinks() bool {
	return len(spec.Links) > 0
}

func (spec caseSpec) needsNonUTF8Names() bool {
	for _, file := range spec.Files {
		if !utf8.ValidString(file.Path) {
			return true
		}
	}
	for _, link := range spec.Links {
		if !utf8.ValidString(link.Path) {
			return true
		}
	}
	return false
}
