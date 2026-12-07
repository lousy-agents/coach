package codesignal

import (
	"testing"

	"github.com/lousy-agents/coach/pkg/domain"
)

func TestLayerBypassEvidenceNamesAtMostFiveSinkImplementations(t *testing.T) {
	tests := []struct {
		name            string
		implementations []string
		want            string
	}{
		{"five are all named", []string{"a", "b", "c", "d", "e"}, "a, b, c, d, e"},
		{"the sixth and later are counted", []string{"a", "b", "c", "d", "e", "f", "g"}, "a, b, c, d, e, and 2 more"},
	}
	for _, tt := range tests {
		change := layerBypassChange(domain.LayerBypassWitness{Source: "s", Sink: "(p.I).M", SinkImplementations: tt.implementations}, "1", "b", "d", "")
		if got := change.MachineEvidence["sink_implementations"]; got != tt.want {
			t.Errorf("%s: sink_implementations = %q, want %q", tt.name, got, tt.want)
		}
	}
}

func TestLayerBypassEvidenceOfAPinnedSinkHasNoImplementationList(t *testing.T) {
	change := layerBypassChange(domain.LayerBypassWitness{Source: "s", Sink: "(*database/sql.DB).Query"}, "1", "b", "d", "")
	if _, ok := change.MachineEvidence["sink_implementations"]; ok {
		t.Fatalf("a pinned sink carries sink_implementations: %+v", change.MachineEvidence)
	}
}
