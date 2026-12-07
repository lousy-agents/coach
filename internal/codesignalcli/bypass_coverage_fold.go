package codesignalcli

import (
	"github.com/lousy-agents/coach/pkg/codesignal"
	"github.com/lousy-agents/coach/pkg/projectmodel"
)

// bypassCoverageForFold is what a layer-bypass search adds to the project coverage every rule's lifecycle reads: all
// its diagnostics, and its incompleteness unless every cause is one that can change only layer-bypass findings
// (codesignal.ProjectCauseKindOf). Such a gap reaches the layer-bypass lifecycle and the reported coverage through the
// bypass phase's own coverage instead (#1211).
func bypassCoverageForFold(bypass projectmodel.Coverage) projectmodel.Coverage {
	folded := bypass
	folded.Complete = bypass.Complete || codesignal.OnlySearchCauses(bypass.Diagnostics)
	return folded
}
