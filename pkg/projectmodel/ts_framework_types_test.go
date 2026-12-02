package projectmodel

import (
	"reflect"
	"testing"
)

func TestTypeScriptFrameworkTypesCausesKeepsOnePerPackageOnlyWhenABypassSearchWasRequested(t *testing.T) {
	express := Diagnostic{Code: DiagTSFrameworkTypesUnavailable, Message: "types for express were not available to the scan (imported by a.ts); routes registered on it were not searched", Path: "a.ts"}
	expressAgain := Diagnostic{Code: DiagTSFrameworkTypesUnavailable, Message: "types for express were not available to the scan (imported by b.ts); routes registered on it were not searched", Path: "b.ts"}
	gap := Diagnostic{Code: "ts_reachability_local_call_not_followed_gap"}
	diagnostics := []Diagnostic{express, gap, expressAgain}

	if got := TypeScriptFrameworkTypesCauses(diagnostics, true); !reflect.DeepEqual(got, []Diagnostic{express, gap}) {
		t.Errorf("with a bypass search: %+v, want the first express cause and the gap", got)
	}
	if got := TypeScriptFrameworkTypesCauses(diagnostics, false); !reflect.DeepEqual(got, []Diagnostic{gap}) {
		t.Errorf("without a bypass search: %+v, want the gap alone", got)
	}
}
