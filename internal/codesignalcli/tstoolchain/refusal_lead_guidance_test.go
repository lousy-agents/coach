package tstoolchain

import (
	"testing"

	"github.com/lousy-agents/coach/internal/codesignalcli/projectreadiness"
)

func TestUnreadableProjectLeadCarriesEveryRefusalCause(t *testing.T) {
	causes := []string{
		projectreadiness.RefusalCauseTooManyFiles,
		projectreadiness.RefusalCauseUnreadable,
		projectreadiness.RefusalCauseExportsOutsidePackage,
		"",
	}
	for _, cause := range causes {
		reason := manifestReason{kind: manifestLeavesRepository.kind, file: "node_modules/typescript", cause: cause}
		guidance := undeclaredTypescriptGuidance(reason)
		if got := UnreadableProjectLead(guidance); got != reason.lead() {
			t.Errorf("cause %q: UnreadableProjectLead = %q, want %q", cause, got, reason.lead())
		}
	}
}
