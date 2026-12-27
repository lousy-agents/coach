package doctor_test

import (
	"fmt"
	"io/fs"
	"maps"
	"slices"
	"strings"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var presenceRules = []string{"doctor/missing-agents-md", "doctor/missing-claude-md", "doctor/missing-copilot-instructions"}

// findingsAt returns what report finds at paths, by finding id, without the rules on whole repositories.
func findingsAt(report doctor.Report, paths []string) map[string]doctor.Finding {
	found := map[string]doctor.Finding{}
	for _, finding := range report.Findings {
		if slices.Contains(paths, finding.Path) && !slices.Contains(presenceRules, finding.RuleID) {
			found[finding.ID] = finding
		}
	}
	return found
}

// openAt returns the rules that report leaves open at each path.
func openAt(report doctor.Report) map[string][]string {
	rules := map[string][]string{}
	for _, notice := range report.Notices {
		if notice.Code == doctor.NoticeScopeUndecided {
			rules[notice.Path] = append(rules[notice.Path], notice.Detail.RuleIDs...)
		}
	}
	return rules
}

func describeTree(tree fstest.MapFS) string {
	text := ""
	for _, path := range slices.Sorted(maps.Keys(tree)) {
		arrow := ""
		if tree[path].Mode&fs.ModeSymlink != 0 {
			arrow = "-> "
		}
		text += fmt.Sprintf("%s: %s%q\n", path, arrow, tree[path].Data)
	}
	return text
}

func filesOf(tree fstest.MapFS) []string {
	return slices.DeleteFunc(slices.Sorted(maps.Keys(tree)), func(path string) bool { return !strings.HasSuffix(path, ".md") })
}

// expectScopedAsFull expects the scoped run over paths to find there what the full run does. It may leave out what a rule
// that it says it leaves open finds, and then advises a full scan.
func expectScopedAsFull(tree fstest.MapFS, full doctor.Report, paths []string) {
	GinkgoHelper()
	scoped := scopedTo(tree, paths...)
	open := openAt(scoped)
	about := func() string { return fmt.Sprintf("%q in\n%s%v", paths, describeTree(tree), scoped.Notices) }
	found, expected := findingsAt(scoped, paths), findingsAt(full, paths)
	leaveWordsOut(scoped, found, expected)

	Expect(scoped.Findings).To(HaveLen(len(found)), about)
	Expect(scoped.Scope.FullScanAdvised).To(Equal(len(open) > 0 || slices.ContainsFunc(paths, func(path string) bool { return isDeadLink(tree, path) })), about)
	for id, finding := range expected {
		if _, isFound := found[id]; isFound || !slices.Contains(open[finding.Path], finding.RuleID) {
			continue
		}
		delete(expected, id)
	}
	Expect(slices.Sorted(maps.Keys(found))).To(Equal(slices.Sorted(maps.Keys(expected))), about)
	Expect(found).To(Equal(expected), about)
	decided := slices.DeleteFunc(slices.Clone(paths), func(path string) bool { return open[path] != nil })
	Expect(noticesAt(scoped, decided)).To(Equal(noticesAt(full, decided)), about)
}

// leaveWordsOut drops from both what a scoped run cannot tell of an import that it says may be a path alias.
func leaveWordsOut(scoped doctor.Report, reports ...map[string]doctor.Finding) {
	mayBeAlias := map[string]bool{}
	for _, notice := range scoped.Notices {
		mayBeAlias[notice.Path] = mayBeAlias[notice.Path] || notice.Detail.Reason == doctor.ReasonPathAlias
	}
	for _, findings := range reports {
		maps.Copy(findings, withoutWords(findings, mayBeAlias))
	}
}

func withoutWords(findings map[string]doctor.Finding, mayBeAlias map[string]bool) map[string]doctor.Finding {
	bare := map[string]doctor.Finding{}
	for id, finding := range findings {
		if mayBeAlias[finding.Path] && finding.RuleID == "doctor/external-claude-import" {
			finding.Problem, finding.Remediation, finding.Confidence, finding.Basis = "", "", "", ""
			bare[id] = finding
		}
	}
	return bare
}

// noticesAt returns the notices of report at paths, but for the ones that a scoped run gives of a path because it was asked
// about it. One of those is that the settings exclude an AGENTS.md: a full run says so only where nothing stands in for it.
func noticesAt(report doctor.Report, paths []string) []doctor.Notice {
	return slices.DeleteFunc(slices.Clone(report.Notices), func(notice doctor.Notice) bool {
		return !slices.Contains(paths, notice.Path) || notice.Code == doctor.NoticeIgnoredAgentFile || notice.Code == doctor.NoticePathNotChecked ||
			notice.Code == doctor.NoticeExcludedAgentFile && strings.HasSuffix(notice.Path, "AGENTS.md")
	})
}
