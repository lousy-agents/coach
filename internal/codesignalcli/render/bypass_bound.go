package render

import "github.com/lousy-agents/coach/pkg/codesignal"

// The TypeScript layer-bypass search follows direct calls from a route handler's own body and no further, on every scan
// with a required_layer (#1136). These helpers say so wherever a reader could take "no bypass" for more than that.

const bypassBoundClause = "checks only calls in the handler's own body"

const bypassNotSearchedClause = "calls through helper functions were not searched"

// bypassSearchRan is whether a TypeScript required_layer rule ran on the head side: its provenance bypass value is
// anything but not_requested and not_run.
func bypassSearchRan(report *codesignal.Report) bool {
	if report == nil || report.ProjectProvenance == nil {
		return false
	}
	switch report.ProjectProvenance.Head.Coverage.Bypass {
	case "complete", codesignal.ProvenanceBounded, "incomplete":
		return true
	}
	return false
}

func bypassBounded(report *codesignal.Report) bool {
	return report != nil && report.ProjectProvenance != nil && report.ProjectProvenance.Head.Coverage.Bypass == codesignal.ProvenanceBounded
}

func hasBypassFinding(report *codesignal.Report) bool {
	for _, change := range report.ProjectChanges {
		if change.RuleID == "architecture.layer_bypass" {
			return true
		}
	}
	return false
}

// bypassVerdictClause is what a clean verdict adds when the bypass search ran: it found no direct bypass, which is all a
// search bounded to the handler's own body can say.
func bypassVerdictClause(report *codesignal.Report) string {
	if !bypassSearchRan(report) || hasBypassFinding(report) {
		return ""
	}
	return "no direct layer bypass found (calls through helper functions are not searched)"
}

// bypassBoundLine is the one line the first screen carries whenever the bypass search ran: what it covered, what the bound
// left unsearched when a call was left unfollowed, and no direct bypass found when it found none.
func bypassBoundLine(report *codesignal.Report) string {
	if !bypassSearchRan(report) {
		return ""
	}
	line := "  layer bypass: " + bypassBoundClause
	if bypassBounded(report) {
		line += "; " + bypassNotSearchedClause
	}
	if !hasBypassFinding(report) {
		line += "; no direct bypass found"
	}
	return line
}
