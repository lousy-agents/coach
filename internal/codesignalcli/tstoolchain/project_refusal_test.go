package tstoolchain

import (
	"strings"
	"testing"

	"github.com/lousy-agents/coach/internal/codesignalcli/projectreadiness"
)

func TestARefusalIsSaidWithItsPathMadeSafeToShow(t *testing.T) {
	got := ProjectRefusal{Path: "node_modules\n[x]", Cause: RefusalLeavesRepository}.Sentence()

	if strings.ContainsAny(got, "\n\r\x1b") {
		t.Fatalf("Sentence = %q, want a single line", got)
	}
	if !strings.HasSuffix(got, "leads outside the repository, so Coach did not run it") {
		t.Fatalf("Sentence = %q, want the cause in words", got)
	}
}

func TestRefusalsAreCarriedToTheReadinessCheckWithTheirCauses(t *testing.T) {
	got := refusalsOf([]ProjectRefusal{{Path: "a", Cause: RefusalLeavesRepository}, {Path: "b", Cause: "other"}})

	want := []projectreadiness.Refusal{{Path: "a", Cause: "leaves_repository"}, {Path: "b", Cause: "other"}}
	if len(got) != 2 || got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("refusalsOf = %#v, want %#v", got, want)
	}
}
