package doctor_test

import (
	"encoding/json"
	"strings"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/gomega"
)

func ownershipProbes(spec doctor.SpecData) []string {
	probes := []string{"probe-dir/.claude/rules/probe.md"}
	for _, nested := range spec.Catalog.NestedInstructionFiles {
		probes = append(probes, "probe-dir/"+nested.Name)
	}
	for _, harness := range spec.Harnesses {
		for _, indicator := range harness.PrimaryIndicators {
			probes = append(probes, indicatorProbe(spec, indicator))
		}
	}
	return probes
}

// indicatorProbe is a file the indicator claims: the indicator itself, or a file in the directory with the suffix
// the directory's location requires.
func indicatorProbe(spec doctor.SpecData, indicator string) string {
	if !strings.HasSuffix(indicator, "/") {
		return indicator
	}
	suffix := ".md"
	for _, location := range spec.Catalog.Locations {
		if location.Path+"/" == indicator && location.FileSuffix != "" {
			suffix = location.FileSuffix
		}
	}
	return indicator + "probe" + suffix
}

// presenceHarnessMismatches lists the presence rules whose check_args name a harness other than applies_to_harness.
func presenceHarnessMismatches(spec doctor.SpecData) []string {
	var mismatched []string
	for _, criterion := range spec.Criteria {
		if criterion.CheckMethod != presenceMethod {
			continue
		}
		var args presenceArgs
		Expect(json.Unmarshal(criterion.CheckArgs, &args)).To(Succeed())
		if args.Harness != criterion.AppliesToHarness {
			mismatched = append(mismatched, criterion.ID)
		}
	}
	return mismatched
}
