package conformance

import (
	"fmt"
	"strings"
)

func validatePOSIXNames(spec caseSpec, required bool) error {
	switch {
	case spec.needsPOSIXNames() && !required:
		return fmt.Errorf(`case.json declares a name or link text with "\" or ":" but does not require %q`, capabilityPOSIXNames)
	case !spec.needsPOSIXNames() && required:
		return fmt.Errorf(`case.json requires %q but declares no name or link text with "\" or ":"`, capabilityPOSIXNames)
	}
	return nil
}

// needsPOSIXNames reports a declared file or link whose path, or a link whose text, holds "\" or ":".
func (spec caseSpec) needsPOSIXNames() bool {
	for _, file := range spec.Files {
		if holdsPOSIXOnly(file.Path) {
			return true
		}
	}
	for _, link := range spec.Links {
		if holdsPOSIXOnly(link.Path) || holdsPOSIXOnly(link.Target) {
			return true
		}
	}
	return false
}

func holdsPOSIXOnly(name string) bool {
	return strings.ContainsAny(name, `\:`)
}
