package render

import (
	"strings"
	"testing"

	"github.com/lousy-agents/coach/pkg/codesignal"
	"github.com/lousy-agents/coach/pkg/projectmodel"
	"github.com/lousy-agents/coach/pkg/semantics"
)

func TestRenderTextNoActiveFindingsVerdict(t *testing.T) {
	tests := []struct {
		name         string
		report       *codesignal.Report
		wantContains []string
		wantAbsent   []string
	}{
		{
			name:   "prints the unqualified verdict when nothing is missing",
			report: &codesignal.Report{Summary: codesignal.Summary{FilesAnalyzed: 1}},
			wantContains: []string{
				"No active CodeSignal findings.\n",
			},
			wantAbsent: []string{"incomplete"},
		},
		{
			name: "a scan-incomplete reason that hides no in-scope source keeps the all-clear",
			report: &codesignal.Report{
				Diagnostics: []codesignal.Diagnostic{
					{Kind: codesignal.DiagKindWorktreeScanIncomplete, Reason: "skip_worktree", Root: "docs", HidesInScope: codesignal.HidesInScopeNo, Message: "skip-worktree keeps docs out"},
				},
			},
			wantContains: []string{"No active CodeSignal findings.\n", "reason: skip_worktree, root: docs/, hides_in_scope: no"},
			wantAbsent:   []string{"analysis is incomplete"},
		},
		{
			name: "a qualifying reason is named once however many roots it hides",
			report: &codesignal.Report{
				Diagnostics: []codesignal.Diagnostic{
					{Kind: codesignal.DiagKindWorktreeScanIncomplete, Reason: "skip_worktree", Root: "a", HidesInScope: codesignal.HidesInScopeYes, Message: "skip cause"},
					{Kind: codesignal.DiagKindWorktreeScanIncomplete, Reason: "skip_worktree", Root: "b", HidesInScope: codesignal.HidesInScopeYes, Message: "skip cause"},
					{Kind: codesignal.DiagKindWorktreeScanIncomplete, Reason: "assume_unchanged", Root: "c", HidesInScope: codesignal.HidesInScopeNo, Message: "assume disclosure"},
				},
			},
			wantContains: []string{"the analysis is incomplete: skip cause."},
			wantAbsent:   []string{"skip cause; skip cause"},
		},
		{
			name: "unsupported-only dirty trees keep the all-clear and do not say analysis is incomplete",
			report: &codesignal.Report{
				Diagnostics: []codesignal.Diagnostic{
					{Kind: codesignal.DiagKindWorktreeNotClean, Message: "working tree is not clean: notes.md"},
				},
			},
			wantContains: []string{
				"No active CodeSignal findings.\n",
				"working tree is not clean: notes.md",
			},
			wantAbsent: []string{"incomplete", "not analyzed"},
		},
		{
			name: "worktree cleanliness plus provenance still avoid the incomplete headline",
			report: &codesignal.Report{
				Diagnostics: []codesignal.Diagnostic{
					{Kind: codesignal.DiagKindWorktreeNotClean, Message: "working tree is not clean: notes.md"},
					{Kind: codesignal.DiagKindWorktreeReportReflectsCommittedHEAD, Message: "report reflects committed HEAD"},
				},
			},
			wantContains: []string{
				"No active CodeSignal findings.\n",
				"working tree is not clean: notes.md",
				"report reflects committed HEAD",
			},
			wantAbsent: []string{"incomplete", "not analyzed"},
		},
		{
			name: "prints the unqualified verdict when project coverage is non-nil but complete",
			report: &codesignal.Report{
				Summary:         codesignal.Summary{FilesAnalyzed: 1},
				ProjectCoverage: &projectmodel.Coverage{Phase: "final", Complete: true},
			},
			wantContains: []string{"No active CodeSignal findings.\n"},
			wantAbsent:   []string{"incomplete"},
		},
		{
			name: "names the unanalyzed count from Summary, not every diagnostic path",
			report: &codesignal.Report{
				Summary: codesignal.Summary{FilesUnanalyzed: 1},
				Diagnostics: []codesignal.Diagnostic{
					{Path: "a.go", Kind: "unsupported_change_type", Message: "m"},
				},
			},
			wantContains: []string{
				"No active CodeSignal findings, but the analysis is incomplete",
				"1 path was not analyzed",
			},
		},
		{

			name: "states project analysis did not complete when project coverage alone is incomplete",
			report: &codesignal.Report{
				Diagnostics: []codesignal.Diagnostic{
					{Kind: "project_coverage_incomplete", Message: "project analysis coverage is incomplete; project observations may be partial"},
				},
				ProjectCoverage: &projectmodel.Coverage{Phase: "partial", Complete: false},
			},
			wantContains: []string{
				"No active CodeSignal findings, but the analysis is incomplete",
				"project analysis did not complete",
			},
			wantAbsent: []string{"not analyzed"},
		},
		{
			name: "states project analysis did not complete when only an indeterminate lifecycle diagnostic shows it",
			report: &codesignal.Report{
				Diagnostics: []codesignal.Diagnostic{
					{Kind: codesignal.DiagKindProjectLifecycleIndeterminate, Message: "base coverage incomplete"},
				},
				ProjectCoverage: &projectmodel.Coverage{Phase: "complete", Complete: true},
			},
			wantContains: []string{
				"No active CodeSignal findings, but the analysis is incomplete",
				"project analysis did not complete",
			},
		},
		{
			name: "states project analysis did not complete when only a coverage-incomplete diagnostic shows it",
			report: &codesignal.Report{
				Diagnostics: []codesignal.Diagnostic{
					{Kind: codesignal.DiagKindProjectCoverageIncomplete, Message: "project analysis coverage is incomplete; project observations may be partial"},
				},
				ProjectCoverage: &projectmodel.Coverage{Phase: "complete", Complete: true},
			},
			wantContains: []string{
				"No active CodeSignal findings, but the analysis is incomplete",
				"project analysis did not complete",
			},
		},
		{
			name: "does not call an analyzed diagnostic path unanalyzed when FilesUnanalyzed is zero",
			report: &codesignal.Report{
				Diagnostics: []codesignal.Diagnostic{
					{Path: "moved.go", Kind: "syntax_errors", Message: "m"},
				},
			},
			wantContains: []string{
				"No active CodeSignal findings, but the analysis is incomplete: 1 file has a syntax error and was analyzed only in part (moved.go)",
			},
			wantAbsent: []string{"not analyzed", "additional diagnostics were recorded"},
		},
		{
			name: "a file in a language Coach does not analyse keeps the all-clear and is told on a line of its own",
			report: &codesignal.Report{
				Summary:     codesignal.Summary{FilesUnanalyzed: 1},
				Diagnostics: []codesignal.Diagnostic{{Path: "README.md", Kind: "unsupported_language", Message: "m"}},
			},
			wantContains: []string{
				"No active CodeSignal findings.\n1 changed file is not in a language Coach analyzes: README.md\n",
			},
			wantAbsent: []string{"incomplete", "not analyzed"},
		},
		{
			name: "two files in languages Coach does not analyse are counted and named",
			report: &codesignal.Report{
				Summary: codesignal.Summary{FilesUnanalyzed: 2},
				Diagnostics: []codesignal.Diagnostic{
					{Path: "notes.txt", Kind: "unsupported_language"}, {Path: "README.md", Kind: "unsupported_language"},
				},
			},
			wantContains: []string{"2 changed files are not in a language Coach analyzes: README.md, notes.txt"},
			wantAbsent:   []string{"incomplete"},
		},
		{
			name: "a counted path that no diagnostic names still qualifies the verdict",
			report: &codesignal.Report{
				Summary:     codesignal.Summary{FilesUnanalyzed: 1},
				Diagnostics: []codesignal.Diagnostic{{Kind: codesignal.DiagKindWorktreeNotClean, Message: "m"}},
			},
			wantContains: []string{"No active CodeSignal findings, but the analysis is incomplete: 1 path was not analyzed"},
		},
		{
			name: "a base-side unsupported language is told the same way",
			report: &codesignal.Report{
				Summary:     codesignal.Summary{FilesUnanalyzed: 1},
				Diagnostics: []codesignal.Diagnostic{{Path: "notes.txt", Kind: "base_unsupported_language", Message: "m"}},
			},
			wantContains: []string{"No active CodeSignal findings.", "1 changed file is not in a language Coach analyzes: notes.txt"},
			wantAbsent:   []string{"incomplete"},
		},
		{
			name: "five paths of one kind are named and the rest are counted",
			report: &codesignal.Report{
				Summary: codesignal.Summary{FilesUnanalyzed: 6},
				Diagnostics: []codesignal.Diagnostic{
					{Path: "a.go", Kind: "empty_content"}, {Path: "b.go", Kind: "empty_content"}, {Path: "c.go", Kind: "empty_content"},
					{Path: "d.go", Kind: "empty_content"}, {Path: "e.go", Kind: "empty_content"}, {Path: "f.go", Kind: "empty_content"},
				},
			},
			wantContains: []string{"6 empty files were not analyzed (a.go, b.go, c.go, d.go, e.go and 1 more)"},
		},
		{
			name: "an unsupported file and a supported file that was too large are not mixed up",
			report: &codesignal.Report{
				Summary: codesignal.Summary{FilesUnanalyzed: 2},
				Diagnostics: []codesignal.Diagnostic{
					{Path: "README.md", Kind: "unsupported_language"}, {Path: "big.go", Kind: "file_too_large"},
				},
			},
			wantContains: []string{"the analysis is incomplete: 1 file was too large to analyze (big.go).\n", "1 changed file is not in a language Coach analyzes: README.md"},
			wantAbsent:   []string{"path was not analyzed", "paths were not analyzed"},
		},
		{
			name: "a path with another reason keeps the generic count beside the named kinds",
			report: &codesignal.Report{
				Summary: codesignal.Summary{FilesUnanalyzed: 2},
				Diagnostics: []codesignal.Diagnostic{
					{Path: "a.go", Kind: "empty_content"}, {Path: "b.go", Kind: "analysis_failed"},
				},
			},
			wantContains: []string{"1 empty file was not analyzed (a.go): add content to it or delete it; 1 path was not analyzed"},
		},
		{
			name: "counts one affected path when four diagnostics share it",
			report: &codesignal.Report{
				Summary: codesignal.Summary{FilesUnanalyzed: 1},
				Diagnostics: []codesignal.Diagnostic{
					{Path: "a.go", Kind: "base_syntax_errors", Message: "m1"},
					{Path: "a.go", Kind: "base_syntax_errors", Message: "m2"},
					{Path: "a.go", Kind: "base_syntax_errors", Message: "m3"},
					{Path: "a.go", Kind: "base_syntax_errors", Message: "m4"},
				},
			},
			wantContains: []string{
				"No active CodeSignal findings, but the analysis is incomplete",
				"1 path was not analyzed",
			},
			wantAbsent: []string{"4 paths were not analyzed"},
		},
		{
			name: "words a syntax error of the base revision as a fact about the base, never about the head",
			report: &codesignal.Report{
				Summary: codesignal.Summary{FilesUnanalyzed: 0},
				Diagnostics: []codesignal.Diagnostic{
					{Path: "a.go", Kind: "base_syntax_errors"},
				},
			},
			wantContains: []string{"the analysis is incomplete: the base revision of 1 file had a syntax error (a.go)"},
			wantAbsent:   []string{"analyzed only in part", "was not analyzed"},
		},
		{
			name: "names several files whose base revision had a syntax error",
			report: &codesignal.Report{
				Summary: codesignal.Summary{FilesUnanalyzed: 0},
				Diagnostics: []codesignal.Diagnostic{
					{Path: "a.go", Kind: "base_syntax_errors"},
					{Path: "b.go", Kind: "base_syntax_errors"},
				},
			},
			wantContains: []string{"the base revision of 2 files had a syntax error (a.go, b.go)"},
			wantAbsent:   []string{"analyzed only in part"},
		},
		{
			name: "words an empty base revision as a fact about the base",
			report: &codesignal.Report{
				Summary: codesignal.Summary{FilesUnanalyzed: 0},
				Diagnostics: []codesignal.Diagnostic{
					{Path: "a.go", Kind: "base_empty_content"},
				},
			},
			wantContains: []string{"the base revision of 1 file was empty (a.go)"},
			wantAbsent:   []string{"empty file was not analyzed"},
		},
		{
			name: "words several empty base revisions in the plural",
			report: &codesignal.Report{
				Summary: codesignal.Summary{FilesUnanalyzed: 0},
				Diagnostics: []codesignal.Diagnostic{
					{Path: "a.go", Kind: "base_empty_content"},
					{Path: "b.go", Kind: "base_empty_content"},
				},
			},
			wantContains: []string{"the base revision of 2 files were empty (a.go, b.go)"},
		},
		{
			name: "words a binary base revision as a fact about the base",
			report: &codesignal.Report{
				Summary: codesignal.Summary{FilesUnanalyzed: 0},
				Diagnostics: []codesignal.Diagnostic{
					{Path: "a.go", Kind: "base_binary_content"},
				},
			},
			wantContains: []string{"the base revision of 1 file was binary (a.go)"},
			wantAbsent:   []string{"binary file was not analyzed"},
		},
		{
			name: "words several binary base revisions in the plural",
			report: &codesignal.Report{
				Summary: codesignal.Summary{FilesUnanalyzed: 0},
				Diagnostics: []codesignal.Diagnostic{
					{Path: "a.go", Kind: "base_binary_content"},
					{Path: "b.go", Kind: "base_binary_content"},
				},
			},
			wantContains: []string{"the base revision of 2 files were binary (a.go, b.go)"},
		},
		{
			name: "words a base revision that was too large as a fact about the base",
			report: &codesignal.Report{
				Summary: codesignal.Summary{FilesUnanalyzed: 0},
				Diagnostics: []codesignal.Diagnostic{
					{Path: "a.go", Kind: "base_file_too_large"},
				},
			},
			wantContains: []string{"the base revision of 1 file was too large to analyze (a.go)"},
			wantAbsent:   []string{"was too large to analyze (a.go); "},
		},
		{
			name: "words several base revisions that were too large in the plural",
			report: &codesignal.Report{
				Summary: codesignal.Summary{FilesUnanalyzed: 0},
				Diagnostics: []codesignal.Diagnostic{
					{Path: "a.go", Kind: "base_file_too_large"},
					{Path: "b.go", Kind: "base_file_too_large"},
				},
			},
			wantContains: []string{"the base revision of 2 files were too large to analyze (a.go, b.go)"},
		},
		{
			name: "keeps a head syntax error and a base syntax error of different files in their own sentences",
			report: &codesignal.Report{
				Summary: codesignal.Summary{FilesUnanalyzed: 0},
				Diagnostics: []codesignal.Diagnostic{
					{Path: "head.go", Kind: "syntax_errors"},
					{Path: "old.go", Kind: "base_syntax_errors"},
				},
			},
			wantContains: []string{"1 file has a syntax error and was analyzed only in part (head.go); the base revision of 1 file had a syntax error (old.go)"},
		},
		{
			name: "gives several empty files the same next step in the plural",
			report: &codesignal.Report{
				Summary: codesignal.Summary{FilesUnanalyzed: 2},
				Diagnostics: []codesignal.Diagnostic{
					{Path: "a.go", Kind: "empty_content"},
					{Path: "b.go", Kind: "empty_content"},
				},
			},
			wantContains: []string{"2 empty files were not analyzed (a.go, b.go): add content to them or delete them"},
		},
		{
			name: "gives no next step to a binary file, which has none the same way",
			report: &codesignal.Report{
				Summary:     codesignal.Summary{FilesUnanalyzed: 1},
				Diagnostics: []codesignal.Diagnostic{{Path: "a.go", Kind: "binary_content"}},
			},
			wantContains: []string{"1 binary file was not analyzed (a.go).\n"},
			wantAbsent:   []string{"add content", "path was not analyzed"},
		},
		{
			name: "an empty file is the whole of the cause and adds no generic count",
			report: &codesignal.Report{
				Summary:     codesignal.Summary{FilesUnanalyzed: 1},
				Diagnostics: []codesignal.Diagnostic{{Path: "a.go", Kind: "empty_content"}},
			},
			wantContains: []string{"the analysis is incomplete: 1 empty file was not analyzed (a.go): add content to it or delete it.\n"},
			wantAbsent:   []string{"path was not analyzed", "paths were not analyzed"},
		},
		{
			name: "a file that was too large is the whole of the cause and adds no generic count",
			report: &codesignal.Report{
				Summary:     codesignal.Summary{FilesUnanalyzed: 1},
				Diagnostics: []codesignal.Diagnostic{{Path: "a.go", Kind: "file_too_large"}},
			},
			wantContains: []string{"the analysis is incomplete: 1 file was too large to analyze (a.go).\n"},
			wantAbsent:   []string{"path was not analyzed", "paths were not analyzed"},
		},
		{
			name: "every named kind is taken off the count, so none leaves a generic one behind",
			report: &codesignal.Report{
				Summary: codesignal.Summary{FilesUnanalyzed: 4},
				Diagnostics: []codesignal.Diagnostic{
					{Path: "README.md", Kind: "unsupported_language"}, {Path: "e.go", Kind: "empty_content"},
					{Path: "b.go", Kind: "binary_content"}, {Path: "t.go", Kind: "file_too_large"},
				},
			},
			wantContains: []string{
				"1 empty file was not analyzed (e.go): add content to it or delete it; 1 binary file was not analyzed (b.go); 1 file was too large to analyze (t.go).\n",
			},
			wantAbsent: []string{"path was not analyzed", "paths were not analyzed"},
		},
		{

			name: "falls back to a generic incomplete-analysis clause for a pathless diagnostic unrelated to project coverage",
			report: &codesignal.Report{
				Diagnostics: []codesignal.Diagnostic{
					{Kind: "project_observation_missing_primary_path", Message: "m"},
				},
				ProjectCoverage: &projectmodel.Coverage{Phase: "final", Complete: true},
			},
			wantContains: []string{
				"No active CodeSignal findings, but the analysis is incomplete",
				"additional diagnostics were recorded",
			},
			wantAbsent: []string{"not analyzed", "project analysis did not complete"},
		},
		{
			name: "keeps the unqualified verdict when the only diagnostic is the informational external-package count",
			report: &codesignal.Report{
				Summary: codesignal.Summary{FilesAnalyzed: 1},
				Diagnostics: []codesignal.Diagnostic{
					{Path: ".", Kind: codesignal.DiagKindProjectExternalImportsNotEvaluated, Message: "2 import edges to external packages were not evaluated by layer rules"},
				},
				ProjectCoverage: &projectmodel.Coverage{Phase: "final", Complete: true},
			},
			wantContains: []string{"No active CodeSignal findings."},
			wantAbsent:   []string{"incomplete", "additional diagnostics were recorded"},
		},
		{
			name: "keeps the unqualified verdict for the informational count recorded on the base side",
			report: &codesignal.Report{
				Summary: codesignal.Summary{FilesAnalyzed: 1},
				Diagnostics: []codesignal.Diagnostic{
					{Path: ".", Kind: "base_" + codesignal.DiagKindProjectExternalImportsNotEvaluated, Message: "1 import edge to an external package was not evaluated by layer rules", Side: "base"},
				},
				ProjectCoverage: &projectmodel.Coverage{Phase: "final", Complete: true},
			},
			wantContains: []string{"No active CodeSignal findings."},
			wantAbsent:   []string{"incomplete"},
		},
		{
			name: "still qualifies the verdict for an unknown diagnostic that sits beside the informational count",
			report: &codesignal.Report{
				Summary: codesignal.Summary{FilesAnalyzed: 1},
				Diagnostics: []codesignal.Diagnostic{
					{Path: ".", Kind: codesignal.DiagKindProjectExternalImportsNotEvaluated, Message: "1 import edge to an external package was not evaluated by layer rules"},
					{Path: "a.ts", Kind: "some_future_diagnostic_kind", Message: "m"},
				},
				ProjectCoverage: &projectmodel.Coverage{Phase: "final", Complete: true},
			},
			wantContains: []string{
				"No active CodeSignal findings, but the analysis is incomplete",
				"additional diagnostics were recorded",
			},
		},
		{
			name: "qualifies the verdict and says why when an import did not resolve",
			report: &codesignal.Report{
				Summary: codesignal.Summary{FilesAnalyzed: 1},
				Diagnostics: []codesignal.Diagnostic{
					{Path: "pkg/handlers/h.ts", Kind: codesignal.DiagKindProjectImportUnresolved, Message: "m"},
				},
				ProjectCoverage: &projectmodel.Coverage{Phase: "final", Complete: true},
			},
			wantContains: []string{
				"No active CodeSignal findings, but the analysis is incomplete",
				"1 import did not resolve, so layer rules cannot tell whether it crosses a layer",
			},
			wantAbsent: []string{"additional diagnostics were recorded"},
		},
		{
			name: "does not call a no-match scan complete when an import did not resolve",
			report: &codesignal.Report{
				Summary: codesignal.Summary{FilesAnalyzed: 2},
				Diagnostics: []codesignal.Diagnostic{
					{Path: "pkg/handlers/h.ts", Kind: codesignal.DiagKindProjectImportUnresolved, Message: "m"},
				},
				ProjectNextActions: []codesignal.ProjectNextAction{{Kind: "inspect_diagnostics"}},
				ProjectCoverage:    &projectmodel.Coverage{Phase: "final", Complete: true},
			},
			wantContains: []string{
				"found no configured covered match, but the analysis is incomplete",
				"1 import did not resolve, so layer rules cannot tell whether it crosses a layer",
			},
			wantAbsent: []string{"Complete scan"},
		},
		{
			name: "keeps calling a no-match scan complete when the only diagnostic is the informational count",
			report: &codesignal.Report{
				Summary: codesignal.Summary{FilesAnalyzed: 2},
				Diagnostics: []codesignal.Diagnostic{
					{Path: ".", Kind: codesignal.DiagKindProjectExternalImportsNotEvaluated, Message: "m"},
				},
				ProjectNextActions: []codesignal.ProjectNextAction{{Kind: "inspect_diagnostics"}},
				ProjectCoverage:    &projectmodel.Coverage{Phase: "final", Complete: true},
			},
			wantContains: []string{"Complete scan found no configured covered match."},
			wantAbsent:   []string{"incomplete"},
		},
		{
			name: "counts several unresolved imports across both sides of a diff",
			report: &codesignal.Report{
				Summary: codesignal.Summary{FilesAnalyzed: 1},
				Diagnostics: []codesignal.Diagnostic{
					{Path: "a.ts", Kind: codesignal.DiagKindProjectImportUnresolved, Message: "m"},
					{Path: "b.ts", Kind: codesignal.DiagKindProjectImportUnresolved, Message: "m"},
					{Path: "c.ts", Kind: "base_" + codesignal.DiagKindProjectImportUnresolved, Message: "m", Side: "base"},
				},
				ProjectCoverage: &projectmodel.Coverage{Phase: "final", Complete: true},
			},
			wantContains: []string{
				"No active CodeSignal findings, but the analysis is incomplete",
				"3 imports did not resolve, so layer rules cannot tell whether they cross a layer",
			},
		},
		{
			name: "counts one unresolved import once when the same edge is unresolved on both sides of a diff",
			report: &codesignal.Report{
				Summary: codesignal.Summary{FilesAnalyzed: 1},
				Diagnostics: []codesignal.Diagnostic{
					{Path: "a.ts", Kind: codesignal.DiagKindProjectImportUnresolved, Message: "import of \"../x\" from a.ts did not resolve", Location: &semantics.Location{StartRow: 2}, Side: "head"},
					{Path: "a.ts", Kind: "base_" + codesignal.DiagKindProjectImportUnresolved, Message: "import of \"../x\" from a.ts did not resolve", Location: &semantics.Location{StartRow: 2}, Side: "base"},
				},
				ProjectCoverage: &projectmodel.Coverage{Phase: "final", Complete: true},
			},
			wantContains: []string{"1 import did not resolve, so layer rules cannot tell whether it crosses a layer"},
			wantAbsent:   []string{"2 imports did not resolve"},
		},
		{
			name: "counts two unresolved imports when the same specifier is unresolved on different lines of one file",
			report: &codesignal.Report{
				Summary: codesignal.Summary{FilesAnalyzed: 1},
				Diagnostics: []codesignal.Diagnostic{
					{Path: "a.ts", Kind: codesignal.DiagKindProjectImportUnresolved, Message: "import of \"../x\" from a.ts did not resolve", Location: &semantics.Location{StartRow: 2}},
					{Path: "a.ts", Kind: codesignal.DiagKindProjectImportUnresolved, Message: "import of \"../x\" from a.ts did not resolve", Location: &semantics.Location{StartRow: 7}},
				},
				ProjectCoverage: &projectmodel.Coverage{Phase: "final", Complete: true},
			},
			wantContains: []string{"2 imports did not resolve, so layer rules cannot tell whether they cross a layer"},
		},
		{
			name: "qualifies the verdict and says why when a dynamic load has a non-literal specifier",
			report: &codesignal.Report{
				Summary: codesignal.Summary{FilesAnalyzed: 1},
				Diagnostics: []codesignal.Diagnostic{
					{Path: "pkg/handlers/h.ts", Kind: codesignal.DiagKindProjectImportNonLiteral, Message: "m", Location: &semantics.Location{StartRow: 1}},
				},
				ProjectCoverage: &projectmodel.Coverage{Phase: "final", Complete: true},
			},
			wantContains: []string{
				"No active CodeSignal findings, but the analysis is incomplete",
				"1 dynamic load with a non-literal specifier was not evaluated, so layer rules cannot tell whether it crosses a layer",
			},
			wantAbsent: []string{"additional diagnostics were recorded"},
		},
		{
			name: "does not call a no-match scan complete when a dynamic load has a non-literal specifier",
			report: &codesignal.Report{
				Summary: codesignal.Summary{FilesAnalyzed: 2},
				Diagnostics: []codesignal.Diagnostic{
					{Path: "pkg/handlers/h.ts", Kind: codesignal.DiagKindProjectImportNonLiteral, Message: "m"},
				},
				ProjectNextActions: []codesignal.ProjectNextAction{{Kind: "inspect_diagnostics"}},
				ProjectCoverage:    &projectmodel.Coverage{Phase: "final", Complete: true},
			},
			wantContains: []string{
				"found no configured covered match, but the analysis is incomplete",
				"1 dynamic load with a non-literal specifier was not evaluated",
			},
			wantAbsent: []string{"Complete scan"},
		},
		{
			name: "counts one load once when it is reported on both sides of a diff and several loads separately",
			report: &codesignal.Report{
				Summary: codesignal.Summary{FilesAnalyzed: 1},
				Diagnostics: []codesignal.Diagnostic{
					{Path: "a.ts", Kind: codesignal.DiagKindProjectImportNonLiteral, Message: "import() in a.ts takes (x)", Location: &semantics.Location{StartRow: 2}},
					{Path: "a.ts", Kind: "base_" + codesignal.DiagKindProjectImportNonLiteral, Message: "import() in a.ts takes (x)", Location: &semantics.Location{StartRow: 2}, Side: "base"},
					{Path: "a.ts", Kind: codesignal.DiagKindProjectImportNonLiteral, Message: "require() in a.ts takes (y)", Location: &semantics.Location{StartRow: 2}},
				},
				ProjectCoverage: &projectmodel.Coverage{Phase: "final", Complete: true},
			},
			wantContains: []string{"2 dynamic loads with a non-literal specifier were not evaluated, so layer rules cannot tell whether they cross a layer"},
			wantAbsent:   []string{"3 dynamic loads"},
		},
		{
			name: "counts two identical non-literal loads on one line as two, because only the two sides of a diff are deduplicated",
			report: &codesignal.Report{
				Summary: codesignal.Summary{FilesAnalyzed: 1},
				Diagnostics: []codesignal.Diagnostic{
					{Path: "a.ts", Kind: codesignal.DiagKindProjectImportNonLiteral, Message: "require() in a.ts takes (name)", Location: &semantics.Location{StartRow: 0}},
					{Path: "a.ts", Kind: codesignal.DiagKindProjectImportNonLiteral, Message: "require() in a.ts takes (name)", Location: &semantics.Location{StartRow: 0}},
				},
				ProjectCoverage: &projectmodel.Coverage{Phase: "final", Complete: true},
			},
			wantContains: []string{"2 dynamic loads with a non-literal specifier were not evaluated"},
			wantAbsent:   []string{"1 dynamic load with"},
		},
		{
			name: "counts two identical unresolved imports on one line as two",
			report: &codesignal.Report{
				Summary: codesignal.Summary{FilesAnalyzed: 1},
				Diagnostics: []codesignal.Diagnostic{
					{Path: "a.ts", Kind: codesignal.DiagKindProjectImportUnresolved, Message: "import of \"../x\" from a.ts did not resolve", Location: &semantics.Location{StartRow: 4}},
					{Path: "a.ts", Kind: codesignal.DiagKindProjectImportUnresolved, Message: "import of \"../x\" from a.ts did not resolve", Location: &semantics.Location{StartRow: 4}},
				},
				ProjectCoverage: &projectmodel.Coverage{Phase: "final", Complete: true},
			},
			wantContains: []string{"2 imports did not resolve"},
		},
		{
			name: "states both causes when an import did not resolve and a load is non-literal",
			report: &codesignal.Report{
				Summary: codesignal.Summary{FilesAnalyzed: 1},
				Diagnostics: []codesignal.Diagnostic{
					{Path: "a.ts", Kind: codesignal.DiagKindProjectImportUnresolved, Message: "m"},
					{Path: "b.ts", Kind: codesignal.DiagKindProjectImportNonLiteral, Message: "m"},
				},
				ProjectCoverage: &projectmodel.Coverage{Phase: "final", Complete: true},
			},
			wantContains: []string{
				"1 import did not resolve, so layer rules cannot tell whether it crosses a layer; 1 dynamic load with a non-literal specifier was not evaluated",
			},
		},
		{
			name: "states both causes when diagnostics and incomplete project coverage co-occur",
			report: &codesignal.Report{
				Summary: codesignal.Summary{FilesUnanalyzed: 2},
				Diagnostics: []codesignal.Diagnostic{
					{Path: "a.go", Kind: "unsupported_change_type", Message: "m"},
					{Path: "b.go", Kind: "unsupported_change_type", Message: "m"},
				},
				ProjectCoverage: &projectmodel.Coverage{Phase: "partial", Complete: false},
			},
			wantContains: []string{
				"No active CodeSignal findings, but the analysis is incomplete",
				"2 paths were not analyzed",
				"project analysis did not complete",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkRenderTextNoActiveFindingsVerdict(t, tt)
		})
	}
}

func TestRenderTextQualifiedVerdictPrecedesDiagnostics(t *testing.T) {
	report := &codesignal.Report{
		Diagnostics: []codesignal.Diagnostic{{Path: "a.go", Kind: "unsupported_change_type", Message: "m"}},
	}

	got := ReportText(report)

	verdictIdx := strings.Index(got, "the analysis is incomplete")
	diagnosticsIdx := strings.Index(got, "Diagnostics:")
	if verdictIdx < 0 || diagnosticsIdx < 0 {
		t.Fatalf("expected both the qualified verdict and a Diagnostics section; got:\n%s", got)
	}
	if !(verdictIdx < diagnosticsIdx) {
		t.Errorf("expected qualified verdict before Diagnostics section; got:\n%s", got)
	}
}

func checkRenderTextNoActiveFindingsVerdict(t *testing.T, tt struct {
	name         string
	report       *codesignal.Report
	wantContains []string
	wantAbsent   []string
}) {
	got := ReportText(tt.report)
	for _, want := range tt.wantContains {
		if !strings.Contains(got, want) {
			t.Errorf("rendered text missing %q; got:\n%s", want, got)
		}
	}
	for _, absent := range tt.wantAbsent {
		if strings.Contains(got, absent) {
			t.Errorf("rendered text must not contain %q; got:\n%s", absent, got)
		}
	}
}
