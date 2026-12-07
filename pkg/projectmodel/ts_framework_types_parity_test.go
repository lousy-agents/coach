package projectmodel

import (
	"regexp"
	"testing"
)

var frameworkTypesConstPattern = regexp.MustCompile(`(?m)^export const FRAMEWORK_TYPES_UNAVAILABLE = "([a-z0-9_]+)";$`)

func TestFrameworkTypesUnavailableCodeParity(t *testing.T) {
	match := frameworkTypesConstPattern.FindSubmatch(readReachabilityRegistryTSSource(t))
	if match == nil {
		t.Fatal("reachability-registry.ts: no FRAMEWORK_TYPES_UNAVAILABLE constant found; frameworkTypesConstPattern likely no longer matches the source")
	}
	if got := string(match[1]); got != DiagTSFrameworkTypesUnavailable {
		t.Errorf("reachability-registry.ts FRAMEWORK_TYPES_UNAVAILABLE = %q, DiagTSFrameworkTypesUnavailable = %q", got, DiagTSFrameworkTypesUnavailable)
	}
	if tsReachabilityGapDiagnosticCodes[DiagTSFrameworkTypesUnavailable] {
		t.Errorf("%q is a per-package cause, not a per-hop gap; it must stay out of tsReachabilityGapDiagnosticCodes", DiagTSFrameworkTypesUnavailable)
	}
}
