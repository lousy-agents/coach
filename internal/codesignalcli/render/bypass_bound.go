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

// headBypassIncompleteDiagnostic is the diagnostic a search that left a handler unsearched, or was cut short, raises on the
// head side. A base-side one carries a "base_" prefix and does not match.
const headBypassIncompleteDiagnostic = "project_layer_bypass_coverage_incomplete"

// bypassRanToEnd is whether the search read every handler in scope: the provenance says complete or bounded, and no head-side
// diagnostic says a handler went unsearched. A search cut short, or one that skipped a handler, has found nothing it can name.
func bypassRanToEnd(report *codesignal.Report) bool {
	if report == nil || report.ProjectProvenance == nil {
		return false
	}
	switch report.ProjectProvenance.Head.Coverage.Bypass {
	case "complete", codesignal.ProvenanceBounded:
	default:
		return false
	}
	for _, diagnostic := range report.Diagnostics {
		if diagnostic.Kind == headBypassIncompleteDiagnostic {
			return false
		}
	}
	return true
}

// noDirectBypassFound is the claim a clean report may make about the bypass search: it ran to the end and reported nothing.
func noDirectBypassFound(report *codesignal.Report) bool {
	return bypassRanToEnd(report) && !hasBypassFinding(report)
}

// bypassVerdictClause is what a clean verdict adds: no direct bypass was found, which is all a search bounded to the
// handler's own body can say.
func bypassVerdictClause(report *codesignal.Report) string {
	if !noDirectBypassFound(report) {
		return ""
	}
	return "no direct layer bypass found (calls through helper functions are not searched)"
}

// bypassBoundLine is the one line the first screen carries whenever a bypass search ran, even one cut short: what it covers,
// what the bound left unsearched when a call was left unfollowed, and no direct bypass found only where the search backs it.
func bypassBoundLine(report *codesignal.Report) string {
	if !bypassSearchRan(report) {
		return ""
	}
	line := "  layer bypass: " + bypassBoundClause
	if bypassBounded(report) {
		line += "; " + bypassNotSearchedClause
	}
	if noDirectBypassFound(report) {
		line += "; no direct bypass found"
	}
	return line
}
