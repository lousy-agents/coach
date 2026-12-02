package main

import (
	"strings"
	"testing"

	"github.com/lousy-agents/coach/internal/codesignalcli/tssetup"
)

func TestSetupResidueDisclosureShowsChangedPathsEscaped(t *testing.T) {
	const hostile = "node_modules/pk\x1b[2Jg\u0085x"
	for _, unknown := range []bool{false, true} {
		got := setupResidueDisclosure(tssetup.CompilerSetupOfferResult{ResidueUnknown: unknown, ChangedPaths: []string{hostile}})
		if strings.Contains(got, "\x1b") || strings.Contains(got, "\u0085") {
			t.Errorf("residue unknown=%v: a raw escape or NEL reaches the disclosure: %q", unknown, got)
		}
		if !strings.Contains(got, `pk\x1b[2Jg\u0085x`) {
			t.Errorf("residue unknown=%v: the changed path is not shown escaped: %q", unknown, got)
		}
	}
}
