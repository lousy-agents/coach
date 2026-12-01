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
	surface string
	print   func(b *strings.Builder, value string)
}

func repositoryValueRows() []repositoryValueRow {
	return []repositoryValueRow{
		{"project provenance language", func(b *strings.Builder, v string) {
			renderProjectProvenanceSection(b, &codesignal.ProjectProvenance{Language: v})
		}},
		{"project provenance selected root", func(b *strings.Builder, v string) {
			renderProjectProvenanceSection(b, &codesignal.ProjectProvenance{SelectedRoots: []string{"apps", v}})
		}},
		{"project provenance runtime kind", func(b *strings.Builder, v string) {
			renderProjectProvenanceSection(b, &codesignal.ProjectProvenance{Runtime: codesignal.ProvenanceRuntime{Kind: v}})
		}},
		{"project provenance runtime version", func(b *strings.Builder, v string) {
			renderProjectProvenanceSection(b, &codesignal.ProjectProvenance{Runtime: codesignal.ProvenanceRuntime{Version: v}})
		}},
		{"project provenance runtime origin", func(b *strings.Builder, v string) {
			renderProjectProvenanceSection(b, &codesignal.ProjectProvenance{Runtime: codesignal.ProvenanceRuntime{Origin: v}})
		}},
		{"project provenance compiler version", func(b *strings.Builder, v string) {
			renderProjectProvenanceSection(b, &codesignal.ProjectProvenance{Runtime: codesignal.ProvenanceRuntime{CompilerVersion: v}})
		}},
		{"project provenance compiler origin", func(b *strings.Builder, v string) {
			renderProjectProvenanceSection(b, &codesignal.ProjectProvenance{Runtime: codesignal.ProvenanceRuntime{CompilerOrigin: v}})
		}},
		{"project provenance package manager kind", func(b *strings.Builder, v string) {
			renderProjectProvenanceSection(b, &codesignal.ProjectProvenance{PackageManager: &codesignal.ProvenancePackageManager{Kind: v}})
		}},
		{"project provenance package manager version", func(b *strings.Builder, v string) {
			renderProjectProvenanceSection(b, &codesignal.ProjectProvenance{PackageManager: &codesignal.ProvenancePackageManager{Kind: "pnpm", Version: v}})
		}},
		{"project provenance package manager origin", func(b *strings.Builder, v string) {
			renderProjectProvenanceSection(b, &codesignal.ProjectProvenance{PackageManager: &codesignal.ProvenancePackageManager{Kind: "pnpm", Origin: v}})
		}},
		{"project scope inclusion rule", func(b *strings.Builder, v string) {
			renderProjectScopeSection(b, &codesignal.ProjectScopeReport{InclusionRule: v})
		}},
		{"project scope root", func(b *strings.Builder, v string) {
			renderProjectScopeSection(b, &codesignal.ProjectScopeReport{Head: codesignal.ProjectScopeRevisionReport{
				Roots: []domain.ProjectScopeRoot{{Root: v}},
			}})
		}},
		{"project scope matched layer", func(b *strings.Builder, v string) {
			renderProjectScopeSection(b, &codesignal.ProjectScopeReport{Head: codesignal.ProjectScopeRevisionReport{
				MatchedLayers: []string{v},
			}})
		}},
		{"project scope unmatched layer", func(b *strings.Builder, v string) {
			renderProjectScopeSection(b, &codesignal.ProjectScopeReport{Head: codesignal.ProjectScopeRevisionReport{
				UnmatchedLayers: []string{v},
			}})
		}},
		{"worktree configuration file", func(b *strings.Builder, v string) {
			renderWorktreeLine(b, &codesignal.Report{Scope: codesignal.Scope{Worktree: &codesignal.WorktreeScope{
				Revision:    "0123456789abcdef",
				ConfigFiles: []string{v},
			}}})
		}},
		{"file-local signal path", func(b *strings.Builder, v string) {
			renderSignal(b, codesignal.Signal{Path: v})
		}},
		{"file-local signal evidence", func(b *strings.Builder, v string) {
			renderSignal(b, codesignal.Signal{Evidence: v})
		}},
		{"file-local signal why it matters", func(b *strings.Builder, v string) {
			renderSignal(b, codesignal.Signal{WhyItMatters: v})
		}},
		{"file-local signal recommendation", func(b *strings.Builder, v string) {
			renderSignal(b, codesignal.Signal{Recommendation: v})
		}},
		{"file-local signal machine evidence", func(b *strings.Builder, v string) {
			renderSignal(b, codesignal.Signal{MachineEvidence: map[string]string{"name": v}})
		}},
		{"file-local signal related location", func(b *strings.Builder, v string) {
			renderSignal(b, codesignal.Signal{RelatedLocations: []codesignal.ProjectLocation{{Path: v}}})
		}},
		{"diagnostic path", func(b *strings.Builder, v string) {
			renderDiagnostic(b, codesignal.Diagnostic{Path: v, Kind: "k"}, false)
		}},
		{"diagnostic message", func(b *strings.Builder, v string) {
			renderDiagnostic(b, codesignal.Diagnostic{Kind: "k", Message: v}, false)
		}},
		{"diagnostic side", func(b *strings.Builder, v string) {
			renderDiagnostic(b, codesignal.Diagnostic{Kind: "k", Side: v}, false)
		}},
		{"diagnostic revision", func(b *strings.Builder, v string) {
			renderDiagnostic(b, codesignal.Diagnostic{Kind: "k", Revision: v}, false)
		}},
		{"project change semantic key", func(b *strings.Builder, v string) {
			renderOneProjectChange(b, codesignal.ProjectChange{SemanticKey: v})
		}},
		{"project change primary anchor path", func(b *strings.Builder, v string) {
			renderOneProjectChange(b, codesignal.ProjectChange{PrimaryAnchor: codesignal.ProjectLocation{Path: v}})
		}},
		{"project change evidence", func(b *strings.Builder, v string) {
			renderOneProjectChange(b, codesignal.ProjectChange{Evidence: v})
		}},
		{"project change why it matters", func(b *strings.Builder, v string) {
			renderOneProjectChange(b, codesignal.ProjectChange{WhyItMatters: v})
		}},
		{"project change recommendation", func(b *strings.Builder, v string) {
			renderOneProjectChange(b, codesignal.ProjectChange{Recommendation: v})
		}},
		{"project change related location path", func(b *strings.Builder, v string) {
			renderOneProjectChange(b, codesignal.ProjectChange{RelatedLocations: []codesignal.ProjectLocation{{Path: v}}})
		}},
		{"project change coverage ref", func(b *strings.Builder, v string) {
			renderOneProjectChange(b, codesignal.ProjectChange{CoverageRefs: []string{v}})
		}},
		{"project change path step node", func(b *strings.Builder, v string) {
			renderOneProjectChange(b, codesignal.ProjectChange{PathSteps: []codesignal.ProjectPathStep{{NodeID: v}}})
		}},
		{"project change path step display name", func(b *strings.Builder, v string) {
			renderOneProjectChange(b, codesignal.ProjectChange{PathSteps: []codesignal.ProjectPathStep{{NodeID: "node", DisplayName: v}}})
		}},
		{"project change path step source path", func(b *strings.Builder, v string) {
			renderOneProjectChange(b, codesignal.ProjectChange{PathSteps: []codesignal.ProjectPathStep{{
				NodeID:          "node",
				SourceLocations: []codesignal.ProjectLocation{{Path: v}},
			}}})
		}},
		{"project fact semantic key", func(b *strings.Builder, v string) {
			renderOneProjectFact(b, codesignal.ProjectFact{SemanticKey: v})
		}},
		{"project fact evidence", func(b *strings.Builder, v string) {
			renderOneProjectFact(b, codesignal.ProjectFact{Evidence: v})
		}},
		{"project fact coverage ref", func(b *strings.Builder, v string) {
			renderOneProjectFact(b, codesignal.ProjectFact{CoverageRefs: []string{v}})
		}},
		{"project coverage cause", func(b *strings.Builder, v string) {
			renderProjectCoverageLine(b, &codesignal.Report{ProjectCoverage: &domain.Coverage{
				Diagnostics: []domain.Diagnostic{{Code: "project_root_incomplete", Message: v}},
			}})
		}},
		{"project coverage diagnostic", func(b *strings.Builder, v string) {
			renderProjectCoverageSection(b, &domain.Coverage{
				Diagnostics: []domain.Diagnostic{{Code: "project_root_incomplete", Message: v}},
			})
		}},
		{"coverage group language", func(b *strings.Builder, v string) {
			renderCoverageSection(b, &codesignal.Coverage{Unsupported: []codesignal.CoverageGroup{
				{Reason: "unsupported_language", Language: v, Count: 1},
			}})
		}},
		{"verdict worktree scan clause", func(b *strings.Builder, v string) {
			renderNoActiveFindingsVerdict(b, &codesignal.Report{Diagnostics: []codesignal.Diagnostic{{
				Kind:         codesignal.DiagKindWorktreeScanIncomplete,
				Reason:       "skip_worktree",
				HidesInScope: codesignal.HidesInScopeYes,
				Message:      v,
			}}})
		}},
	}
}

// TestRepositoryValueIsEscapedWhereTheReportPrintsIt checks each surface against the escaped form of the hostile
// value without its surrounding quotes, because a value quoted inside a longer line has none of its own.
func TestRepositoryValueIsEscapedWhereTheReportPrintsIt(t *testing.T) {
	quoted := strconv.Quote(repositoryHostileValue)
	escaped := quoted[1 : len(quoted)-1]
	for _, row := range repositoryValueRows() {
		t.Run(row.surface, func(t *testing.T) {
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
