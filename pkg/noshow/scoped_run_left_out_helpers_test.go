package noshow_test

import (
	"maps"
	"strings"

	"github.com/lousy-agents/coach/pkg/noshow"
)

// leaveWordsOut drops from both what a scoped run cannot tell of an import that it says may be a path alias.
func leaveWordsOut(scoped noshow.Report, reports ...map[string]noshow.Finding) {
	mayBeAlias := map[string]bool{}
	for _, notice := range scoped.Notices {
		mayBeAlias[notice.Path] = mayBeAlias[notice.Path] || notice.Detail.Reason == noshow.ReasonPathAlias
	}
	for _, findings := range reports {
		maps.Copy(findings, withoutWords(findings, mayBeAlias))
	}
}

// leaveLoadersOut drops from both which import loads a file that some text only names, since a scoped run may not have read the
// first one.
func leaveLoadersOut(reports ...map[string]noshow.Finding) {
	changeEach(reports, func(finding *noshow.Finding) {
		if strings.Contains(finding.Problem, "is loaded all the same") {
			finding.Problem, finding.RelatedLocations = "", nil
		}
	})
}

// leaveCountsOut drops the fingerprints at the paths of open: they count the equal findings above, and one of those may be open.
func leaveCountsOut(open map[string][]string, reports ...map[string]noshow.Finding) {
	changeEach(reports, func(finding *noshow.Finding) {
		if open[finding.Path] != nil {
			finding.Fingerprint = ""
		}
	})
}

func changeEach(reports []map[string]noshow.Finding, change func(*noshow.Finding)) {
	for _, findings := range reports {
		for id, finding := range findings {
			change(&finding)
			findings[id] = finding
		}
	}
}

func withoutWords(findings map[string]noshow.Finding, mayBeAlias map[string]bool) map[string]noshow.Finding {
	bare := map[string]noshow.Finding{}
	for id, finding := range findings {
		if mayBeAlias[finding.Path] && finding.RuleID == "noshow/external-claude-import" {
			finding.Problem, finding.Remediation, finding.Confidence, finding.Basis = "", "", "", ""
			bare[id] = finding
		}
	}
	return bare
}
