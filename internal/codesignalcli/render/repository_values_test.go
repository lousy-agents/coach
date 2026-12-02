package render

import (
	"strconv"
	"strings"
	"testing"

	"github.com/lousy-agents/coach/pkg/codesignal"
	"github.com/lousy-agents/coach/pkg/domain"
)

// repositoryHostileValue is what a repository can plant in a name, a version or a message: a newline that would
// start a forged report line, and an escape sequence that a terminal acts on.
const repositoryHostileValue = "apps\n\x1b[2Jx"

// repositoryValueRow prints one repository-controlled value through one renderer of the text report.
type repositoryValueRow struct {
	surface  string
	freeText bool
	print    func(b *strings.Builder, value string)
}

func repositoryValueRows() []repositoryValueRow {
	return []repositoryValueRow{
		{"project provenance language", false, func(b *strings.Builder, v string) {
			renderProjectProvenanceSection(b, &codesignal.ProjectProvenance{Language: v})
		}},
		{"project provenance selected root", false, func(b *strings.Builder, v string) {
			renderProjectProvenanceSection(b, &codesignal.ProjectProvenance{SelectedRoots: []string{"apps", v}})
		}},
		{"project provenance runtime kind", false, func(b *strings.Builder, v string) {
			renderProjectProvenanceSection(b, &codesignal.ProjectProvenance{Runtime: codesignal.ProvenanceRuntime{Kind: v}})
		}},
		{"project provenance runtime version", false, func(b *strings.Builder, v string) {
			renderProjectProvenanceSection(b, &codesignal.ProjectProvenance{Runtime: codesignal.ProvenanceRuntime{Version: v}})
		}},
		{"project provenance runtime origin", false, func(b *strings.Builder, v string) {
			renderProjectProvenanceSection(b, &codesignal.ProjectProvenance{Runtime: codesignal.ProvenanceRuntime{Origin: v}})
		}},
		{"project provenance compiler version", false, func(b *strings.Builder, v string) {
			renderProjectProvenanceSection(b, &codesignal.ProjectProvenance{Runtime: codesignal.ProvenanceRuntime{CompilerVersion: v}})
		}},
		{"project provenance compiler origin", false, func(b *strings.Builder, v string) {
			renderProjectProvenanceSection(b, &codesignal.ProjectProvenance{Runtime: codesignal.ProvenanceRuntime{CompilerOrigin: v}})
		}},
		{"project provenance package manager kind", false, func(b *strings.Builder, v string) {
			renderProjectProvenanceSection(b, &codesignal.ProjectProvenance{PackageManager: &codesignal.ProvenancePackageManager{Kind: v}})
		}},
		{"project provenance package manager version", false, func(b *strings.Builder, v string) {
			renderProjectProvenanceSection(b, &codesignal.ProjectProvenance{PackageManager: &codesignal.ProvenancePackageManager{Kind: "pnpm", Version: v}})
		}},
		{"project provenance package manager origin", false, func(b *strings.Builder, v string) {
			renderProjectProvenanceSection(b, &codesignal.ProjectProvenance{PackageManager: &codesignal.ProvenancePackageManager{Kind: "pnpm", Origin: v}})
		}},
		{"project scope inclusion rule", false, func(b *strings.Builder, v string) {
			renderProjectScopeSection(b, &codesignal.ProjectScopeReport{InclusionRule: v})
		}},
		{"project scope root", false, func(b *strings.Builder, v string) {
			renderProjectScopeSection(b, &codesignal.ProjectScopeReport{Head: codesignal.ProjectScopeRevisionReport{
				Roots: []domain.ProjectScopeRoot{{Root: v}},
			}})
		}},
		{"project scope matched layer", false, func(b *strings.Builder, v string) {
			renderProjectScopeSection(b, &codesignal.ProjectScopeReport{Head: codesignal.ProjectScopeRevisionReport{
				MatchedLayers: []string{v},
			}})
		}},
		{"project scope unmatched layer", false, func(b *strings.Builder, v string) {
			renderProjectScopeSection(b, &codesignal.ProjectScopeReport{Head: codesignal.ProjectScopeRevisionReport{
				UnmatchedLayers: []string{v},
			}})
		}},
		{"worktree configuration file", false, func(b *strings.Builder, v string) {
			renderWorktreeLine(b, &codesignal.Report{Scope: codesignal.Scope{Worktree: &codesignal.WorktreeScope{
				Revision:    "0123456789abcdef",
				ConfigFiles: []string{v},
			}}})
		}},
		{"file-local signal path", false, func(b *strings.Builder, v string) {
			renderSignal(b, codesignal.Signal{Path: v})
		}},
		{"file-local signal evidence", true, func(b *strings.Builder, v string) {
			renderSignal(b, codesignal.Signal{Evidence: v})
		}},
		{"file-local signal why it matters", true, func(b *strings.Builder, v string) {
			renderSignal(b, codesignal.Signal{WhyItMatters: v})
		}},
		{"file-local signal recommendation", true, func(b *strings.Builder, v string) {
			renderSignal(b, codesignal.Signal{Recommendation: v})
		}},
		{"file-local signal machine evidence", true, func(b *strings.Builder, v string) {
			renderSignal(b, codesignal.Signal{MachineEvidence: map[string]string{"name": v}})
		}},
		{"file-local signal related location", false, func(b *strings.Builder, v string) {
			renderSignal(b, codesignal.Signal{RelatedLocations: []codesignal.ProjectLocation{{Path: v}}})
		}},
		{"diagnostic path", false, func(b *strings.Builder, v string) {
			renderDiagnostic(b, codesignal.Diagnostic{Path: v, Kind: "k"}, false)
		}},
		{"diagnostic message", true, func(b *strings.Builder, v string) {
			renderDiagnostic(b, codesignal.Diagnostic{Kind: "k", Message: v}, false)
		}},
		{"diagnostic side", false, func(b *strings.Builder, v string) {
			renderDiagnostic(b, codesignal.Diagnostic{Kind: "k", Side: v}, false)
		}},
		{"diagnostic revision", false, func(b *strings.Builder, v string) {
			renderDiagnostic(b, codesignal.Diagnostic{Kind: "k", Revision: v}, false)
		}},
		{"project change semantic key", false, func(b *strings.Builder, v string) {
			renderOneProjectChange(b, codesignal.ProjectChange{SemanticKey: v})
		}},
		{"project change primary anchor path", false, func(b *strings.Builder, v string) {
			renderOneProjectChange(b, codesignal.ProjectChange{PrimaryAnchor: codesignal.ProjectLocation{Path: v}})
		}},
		{"project change evidence", true, func(b *strings.Builder, v string) {
			renderOneProjectChange(b, codesignal.ProjectChange{Evidence: v})
		}},
		{"project change why it matters", true, func(b *strings.Builder, v string) {
			renderOneProjectChange(b, codesignal.ProjectChange{WhyItMatters: v})
		}},
		{"project change recommendation", true, func(b *strings.Builder, v string) {
			renderOneProjectChange(b, codesignal.ProjectChange{Recommendation: v})
		}},
		{"project change related location path", false, func(b *strings.Builder, v string) {
			renderOneProjectChange(b, codesignal.ProjectChange{RelatedLocations: []codesignal.ProjectLocation{{Path: v}}})
		}},
		{"project change coverage ref", false, func(b *strings.Builder, v string) {
			renderOneProjectChange(b, codesignal.ProjectChange{CoverageRefs: []string{v}})
		}},
		{"project change path step node", false, func(b *strings.Builder, v string) {
			renderOneProjectChange(b, codesignal.ProjectChange{PathSteps: []codesignal.ProjectPathStep{{NodeID: v}}})
		}},
		{"project change path step display name", false, func(b *strings.Builder, v string) {
			renderOneProjectChange(b, codesignal.ProjectChange{PathSteps: []codesignal.ProjectPathStep{{NodeID: "node", DisplayName: v}}})
		}},
		{"project change path step source path", false, func(b *strings.Builder, v string) {
			renderOneProjectChange(b, codesignal.ProjectChange{PathSteps: []codesignal.ProjectPathStep{{
				NodeID:          "node",
				SourceLocations: []codesignal.ProjectLocation{{Path: v}},
			}}})
		}},
		{"project fact semantic key", false, func(b *strings.Builder, v string) {
			renderOneProjectFact(b, codesignal.ProjectFact{SemanticKey: v})
		}},
		{"project fact evidence", true, func(b *strings.Builder, v string) {
			renderOneProjectFact(b, codesignal.ProjectFact{Evidence: v})
		}},
		{"project fact coverage ref", false, func(b *strings.Builder, v string) {
			renderOneProjectFact(b, codesignal.ProjectFact{CoverageRefs: []string{v}})
		}},
		{"project coverage cause", true, func(b *strings.Builder, v string) {
			renderProjectCoverageLine(b, &codesignal.Report{ProjectCoverage: &domain.Coverage{
				Diagnostics: []domain.Diagnostic{{Code: "project_root_incomplete", Message: v}},
			}})
		}},
		{"project coverage diagnostic", true, func(b *strings.Builder, v string) {
			renderProjectCoverageSection(b, &domain.Coverage{
				Diagnostics: []domain.Diagnostic{{Code: "project_root_incomplete", Message: v}},
			})
		}},
		{"coverage group language", false, func(b *strings.Builder, v string) {
			renderCoverageSection(b, &codesignal.Coverage{Unsupported: []codesignal.CoverageGroup{
				{Reason: "unsupported_language", Language: v, Count: 1},
			}})
		}},
		{"verdict worktree scan clause", false, func(b *strings.Builder, v string) {
			renderNoActiveFindingsVerdict(b, &codesignal.Report{Diagnostics: []codesignal.Diagnostic{{
				Kind:         codesignal.DiagKindWorktreeScanIncomplete,
				Reason:       "skip_worktree",
				HidesInScope: codesignal.HidesInScopeYes,
				Message:      v,
			}}})
		}},
	}
}

// repositoryForgedValue is free text a repository message can carry: a newline, a carriage return and an escape, with a
// second line that would read as a report line of its own if it were printed at its owner's column.
const repositoryForgedValue = "apps\n\rFORGED\x1b[2Jx"

// TestRepositoryValueIsEscapedWhereTheReportPrintsIt checks each identifier-like surface against the escaped form of the
// hostile value, and each free-text surface against the no-forged-line property.
func TestRepositoryValueIsEscapedWhereTheReportPrintsIt(t *testing.T) {
	quoted := strconv.Quote(repositoryHostileValue)
	escaped := quoted[1 : len(quoted)-1]
	for _, row := range repositoryValueRows() {
		t.Run(row.surface, func(t *testing.T) {
			if row.freeText {
				checkFreeTextLayout(t, row)
				return
			}
			var b strings.Builder
			row.print(&b, repositoryHostileValue)
			got := b.String()
			if strings.Contains(got, "\x1b") {
				t.Errorf("a raw escape byte reached the text output:\n%q", got)
			}
			if strings.Contains(got, "apps\n") {
				t.Errorf("the value's newline reached the text output unescaped:\n%q", got)
			}
			if !strings.Contains(got, escaped) {
				t.Errorf("want the value in Go syntax, containing %s; got:\n%q", escaped, got)
			}
		})
	}
}

// checkFreeTextLayout fails when a continuation of repository text starts at its owner's column or shallower, where it
// would read as a report line Coach printed, or when a carriage return, an escape or a NEL reaches the output.
func checkFreeTextLayout(t *testing.T, row repositoryValueRow) {
	t.Helper()
	var b strings.Builder
	row.print(&b, repositoryForgedValue)
	got := b.String()
	if strings.ContainsAny(got, "\r\x1b\u0085") {
		t.Errorf("a raw carriage return, escape or NEL reached the text output:\n%q", got)
	}
	lines := strings.Split(got, "\n")
	owner, forged := indexLineContaining(lines, "apps"), indexLineContaining(lines, "FORGED")
	if owner < 0 || forged < 0 {
		t.Errorf("the free text's first line or its continuation is missing:\n%q", got)
		return
	}
	if indentWidth(lines[forged]) <= indentWidth(lines[owner]) {
		t.Errorf("a continuation of repository text starts at its owner's column, where it reads as a report line:\n%q", got)
	}
}

func indexLineContaining(lines []string, text string) int {
	for i, line := range lines {
		if strings.Contains(line, text) {
			return i
		}
	}
	return -1
}

func indentWidth(line string) int {
	return len(line) - len(strings.TrimLeft(line, " "))
}

func TestRepositoryValueOrdinaryTextIsPrintedAsItWas(t *testing.T) {
	const ordinary = "apps/web"
	for _, row := range repositoryValueRows() {
		t.Run(row.surface, func(t *testing.T) {
			var b strings.Builder
			row.print(&b, ordinary)
			got := b.String()
			if !strings.Contains(got, ordinary) {
				t.Errorf("ordinary text is missing from the output:\n%q", got)
			}
			if strings.Contains(got, strconv.Quote(ordinary)) {
				t.Errorf("ordinary text was quoted:\n%q", got)
			}
		})
	}
}
