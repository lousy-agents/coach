package domain

import "testing"

func TestTheTwoDynamicImportGapsAreToldApartByTheirMessage(t *testing.T) {
	handler := Diagnostic{Code: TSGapDynamicImport, Message: "route handler is resolved through a dynamic import, so it cannot be statically added as a reachability source"}
	call := Diagnostic{Code: TSGapDynamicImport, Message: "call target is bound through a dynamic import, so it cannot be statically added as a reachability sink"}
	unresolved := Diagnostic{Code: TSGapUnresolvedHandler, Message: "route handler did not resolve to a locally declared named function"}
	other := Diagnostic{Code: "ts_reachability_local_call_not_followed_gap", Message: "m"}

	cases := []struct {
		name            string
		d               Diagnostic
		wantUnentered   bool
		wantDynamicCall bool
	}{
		{"a handler resolved through a dynamic import is never entered", handler, true, false},
		{"a call through a dynamic import inside an entered handler is not", call, false, true},
		{"an unresolved handler is never entered", unresolved, true, false},
		{"any other gap is neither", other, false, false},
	}
	for _, c := range cases {
		if got := IsUnenteredHandlerGap(c.d); got != c.wantUnentered {
			t.Errorf("%s: IsUnenteredHandlerGap = %v, want %v", c.name, got, c.wantUnentered)
		}
		if got := IsDynamicImportCallGap(c.d); got != c.wantDynamicCall {
			t.Errorf("%s: IsDynamicImportCallGap = %v, want %v", c.name, got, c.wantDynamicCall)
		}
	}
	if got := CountDiagnostics([]Diagnostic{handler, call, unresolved, other, call}, IsDynamicImportCallGap); got != 2 {
		t.Errorf("CountDiagnostics = %d, want 2", got)
	}
}
