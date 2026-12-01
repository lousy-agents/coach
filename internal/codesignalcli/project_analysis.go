// Package codesignalcli is the scan use case behind `coach codesignal`: it
// analyzes the selected files of a diff or a repository baseline, hands a
// validated project policy to its language's project backend (Go or
// TypeScript), and discloses worktree state the committed report cannot see.
// The adapters and other use cases it builds on live in its sub-packages.
package codesignalcli

import (
	"context"
	"encoding/json"

	"github.com/lousy-agents/coach/internal/codesignalcli/policyref"
	"github.com/lousy-agents/coach/internal/codesignalcli/projectconfig"
	"github.com/lousy-agents/coach/internal/projectbridge"
	"github.com/lousy-agents/coach/pkg/codesignal"
	"github.com/lousy-agents/coach/pkg/projectmodel"
)

// ProjectAnalysis is the typed handoff from a validated --project-config
// selection into AnalyzeBaseline/AnalyzeChanges. A nil *ProjectAnalysis means
// project mode is disabled (legacy schema-1 path). When non-nil, Backend must
// be non-nil; config/backend failures stay on the CLI composition root so
// file-local reports remain available with stable diagnostics.
type ProjectAnalysis struct {
	// Policy is the policy the analysis used, however it was selected, and whether
	// the user named it with --project-config, which is what decides how later
	// checks judge it: a named policy must be on disk.
	Policy   policyref.Ref
	Language string
	// LanguageScope is what the report discloses about Language: the language and what chose it.
	LanguageScope codesignal.ProjectLanguageScope
	Config        json.RawMessage
	ConfigDigest  string
	// PolicyScope is what the report discloses about the policy used: where it came
	// from and whether it is the one committed at HEAD.
	PolicyScope codesignal.PolicyScope
	Backend     ProjectBackend
	// TestOnly says whether a repository-relative path is a test_only source. nil means no file is a test.
	TestOnly func(path string) bool
	// IncludesTests is --scope all. Under the default scope a test file is out of scope, so the backend does not read its
	// absence from the model as a skipped source.
	IncludesTests bool
	// AbsentPolicyPath is the policy the revision selects that the working tree does not hold; empty when there is none.
	AbsentPolicyPath string
	// Worktree, when set, lays the working tree over the head revision
	// (--worktree).
	Worktree *WorktreeView
	// Status is the working-tree status the scan read once, for the diagnostic
	// a committed project scan adds when relevant files are dirty.
	Status WorktreeStatus
}

// ProjectBackend builds project observations for one analysis request.
// Downstream language backends (#210/#214) implement this seam.
type ProjectBackend interface {
	Analyze(ctx context.Context, req ProjectBackendRequest) (*ProjectBackendResult, error)
}

// ProjectBackendRequest carries the immutable revision and config identity a
// backend needs. Absolute checkout roots must not leak into lifecycle identity.
type ProjectBackendRequest struct {
	Dir          string
	HeadRevision string
	BaseRevision string
	Baseline     bool
	Policy       policyref.Ref
	Config       json.RawMessage
	ConfigDigest string
	Language     string
	// HeadSnapshot opens the head revision's file view; nil reads the
	// committed revision. The base revision is always committed.
	HeadSnapshot SnapshotOpener
	// TestOnly and IncludesTests are ProjectAnalysis's.
	TestOnly      func(path string) bool
	IncludesTests bool
	// HeadUnparsed is the head files the per-file analysis could not parse.
	HeadUnparsed []string
	// HeadUnreadable is the changed files the head's working-tree view could not read, absent from HeadSnapshot.
	HeadUnreadable []UnreadableSource
}

// ProjectBackendResult is the builder-facing project observation bundle.
type ProjectBackendResult struct {
	HeadChanges []codesignal.ProjectChange
	BaseChanges []codesignal.ProjectChange
	Facts       []codesignal.ProjectFact
	// HeadDiagnostics/BaseDiagnostics carry backend-produced diagnostics that
	// are not themselves ProjectChanges (e.g. a coverage-incomplete
	// diagnostic), reaching report.Diagnostics[] via applyProjectBackend
	// instead of being silently dropped alongside the ProjectChanges/Coverage
	// they describe. See baseProjectDiagnostics for how a base-side entry
	// stays distinguishable from a head-side one in diff mode.
	HeadDiagnostics []codesignal.Diagnostic
	BaseDiagnostics []codesignal.Diagnostic
	HeadCoverage    *projectmodel.Coverage
	BaseCoverage    *projectmodel.Coverage
	// HeadProjectScope/BaseProjectScope carry the per-revision
	// projectmodel.ProjectScopeFromModel result (candidate_files/
	// analyzed_files accounting per policy root, matched/unmatched layers).
	// Unlike HeadCoverage/BaseCoverage, a nil value here means no
	// project_scope could be derived for that revision (e.g. the analyzer
	// produced no root_scopes data at all), not that scope is unpopulated by
	// omission -- see tsProjectBackend.evaluateRevision.
	HeadProjectScope *projectmodel.ProjectScope
	BaseProjectScope *projectmodel.ProjectScope
	// HeadLayerMembership/BaseLayerMembership carry each revision's count of
	// project files under the configured roots outside every declared layer.
	// Nil means it was not computed (no layers declared, an incomplete project
	// model, a configured root that holds no analyzed file, or an analyzer
	// that reported counts without path lists), which a
	// report must not present as zero.
	HeadLayerMembership *projectmodel.LayerMembership
	BaseLayerMembership *projectmodel.LayerMembership
	// HeadModelCoverage/BaseModelCoverage, HeadBypassCoverage/
	// BaseBypassCoverage, and HeadReachabilityCoverage/BaseReachabilityCoverage
	// carry each analyzed revision's three phase-specific Coverage
	// observations independently of HeadCoverage/BaseCoverage's existing
	// combined fold: model (the project model's own
	// Coverage), bypass (the layer-bypass search's own completeness after
	// tsBypassCoverageForFold's reachability-gap exclusion, or Phase
	// "not_requested" -- never nil -- when the config has no required_layer),
	// and reachability (BuildTypeScriptReachabilityFromModel(model).Coverage).
	// None of the three replaces or alters HeadCoverage/BaseCoverage; they
	// are additive, read-only observations of the same single analyzer
	// response tsProjectBackend.evaluateRevision already builds. Currently
	// only populated by the TypeScript backend.
	HeadModelCoverage        *projectmodel.Coverage
	BaseModelCoverage        *projectmodel.Coverage
	HeadBypassCoverage       *projectmodel.Coverage
	BaseBypassCoverage       *projectmodel.Coverage
	HeadReachabilityCoverage *projectmodel.Coverage
	BaseReachabilityCoverage *projectmodel.Coverage
	BaseAnalyzed             bool
	RuntimeKind              string
	RuntimeVersion           string
	RuntimeOrigin            string
	CompilerVersion          string
	CompilerOrigin           string
	AnalyzerProtocolVersion  int
	AnalyzerVersion          string
	AnalyzerDigest           string
	PackageManagerKind       string
	PackageManagerVersion    string
	PackageManagerOrigin     string
}

// applyProjectBackend returns input/options with project observations applied.
// Callers pass values; results are new values (no in-place mutation).
func applyProjectBackend(ctx context.Context, input codesignal.Input, opts codesignal.Options, project *ProjectAnalysis, dir, headRevision, baseRevision string, baseline bool) (codesignal.Input, codesignal.Options, error) {
	if project == nil || project.Backend == nil {
		return withWorktree(input, project, dir, headRevision), opts, nil
	}
	request := ProjectBackendRequest{
		Dir:           dir,
		HeadRevision:  headRevision,
		BaseRevision:  baseRevision,
		Baseline:      baseline,
		Policy:        project.Policy,
		Config:        project.Config,
		ConfigDigest:  project.ConfigDigest,
		Language:      project.Language,
		TestOnly:      project.TestOnly,
		IncludesTests: project.IncludesTests,
		HeadUnparsed:  unparsedHeadPaths(input.Files),
	}
	if project.Worktree != nil {
		request.HeadSnapshot = project.Worktree.OpenHead
		request.HeadUnreadable = project.Worktree.unreadableSources()
	}
	result, err := project.Backend.Analyze(ctx, request)
	if err != nil {
		return input, opts, err
	}
	enabled := codesignal.Options{
		IncludeResolved: opts.IncludeResolved,
		Baseline:        opts.Baseline,
		ProjectEnabled:  true,
	}
	if result == nil {
		return withWorktree(input, project, dir, headRevision), enabled, nil
	}
	diagnostics := input.Diagnostics
	if len(result.HeadDiagnostics) > 0 || len(result.BaseDiagnostics) > 0 {
		diagnostics = append(append([]codesignal.Diagnostic(nil), input.Diagnostics...), headProjectDiagnostics(result.HeadDiagnostics, headRevision)...)
		diagnostics = append(diagnostics, baseProjectDiagnostics(result.BaseDiagnostics, baseRevision)...)
	}
	analyzerProtocolVersion := result.AnalyzerProtocolVersion
	if project.Language == "typescript" && analyzerProtocolVersion == 0 {
		analyzerProtocolVersion = projectbridge.ProtocolVersion
	}
	roots := selectedRootsFromConfig(project.Config)
	if project.Worktree == nil {
		diagnostics = appendProjectWorktreeDiagnostic(diagnostics, project.Status, roots, project.Policy, project.absentPolicyPaths()...)
	}

	merged := codesignal.Input{
		Scope:               input.Scope,
		Files:               input.Files,
		Diagnostics:         diagnostics,
		Coverage:            input.Coverage,
		ProjectChanges:      result.HeadChanges,
		BaseProjectChanges:  result.BaseChanges,
		ProjectFacts:        result.Facts,
		ProjectCoverage:     project.Worktree.coverageAfterDrops(result.HeadCoverage, roots),
		BaseProjectCoverage: result.BaseCoverage,
		ProjectBaseAnalyzed: result.BaseAnalyzed,
		RuntimeKind:         result.RuntimeKind,
		RuntimeVersion:      result.RuntimeVersion,
		RuntimeOrigin:       result.RuntimeOrigin,
		CompilerVersion:     result.CompilerVersion,
		CompilerOrigin:      result.CompilerOrigin,
		AnalyzerVersion:     result.AnalyzerVersion,
		AnalyzerDigest:      result.AnalyzerDigest,

		PackageManagerKind:    result.PackageManagerKind,
		PackageManagerVersion: result.PackageManagerVersion,
		PackageManagerOrigin:  result.PackageManagerOrigin,

		HeadProjectScope:         result.HeadProjectScope,
		BaseProjectScope:         result.BaseProjectScope,
		HeadLayerMembership:      result.HeadLayerMembership,
		BaseLayerMembership:      result.BaseLayerMembership,
		HeadModelCoverage:        result.HeadModelCoverage,
		BaseModelCoverage:        result.BaseModelCoverage,
		HeadBypassCoverage:       result.HeadBypassCoverage,
		BaseBypassCoverage:       result.BaseBypassCoverage,
		HeadReachabilityCoverage: result.HeadReachabilityCoverage,
		BaseReachabilityCoverage: result.BaseReachabilityCoverage,
		Language:                 project.Language,
		ConfigDigest:             project.ConfigDigest,
		SelectedRoots:            roots,
		AnalyzerProtocolVersion:  analyzerProtocolVersion,
		UndeterminedContinuity:   input.UndeterminedContinuity,

		LayerForbiddenImportsDeclared: forbiddenImportsDeclared(project.Config),
	}
	return withWorktree(merged, project, dir, headRevision), enabled, nil
}

// parsedPolicy is the policy document when there is one that parses. An empty
// or invalid document yields ok=false, which both callers read as "declares
// nothing".
func parsedPolicy(config json.RawMessage) (cfg projectconfig.Config, ok bool) {
	if len(config) == 0 {
		return cfg, false
	}
	cfg, err := projectconfig.Parse(config)
	return cfg, err == nil
}

func selectedRootsFromConfig(config json.RawMessage) []string {
	cfg, ok := parsedPolicy(config)
	if !ok {
		return nil
	}
	return cfg.Roots
}

func forbiddenImportsDeclared(config json.RawMessage) bool {
	cfg, ok := parsedPolicy(config)
	return ok && len(cfg.ForbiddenImports) > 0
}

// headProjectDiagnostics stamps Side "head" and Revision headRevision onto
// each of result.HeadDiagnostics, mirroring baseProjectDiagnostics'
// Side/Revision stamping without its "base_" Kind prefix -- Kind stays
// unprefixed for a head-side diagnostic, matching the pre-existing
// convention that only base-side diagnostics get a marked Kind.
func headProjectDiagnostics(diagnostics []codesignal.Diagnostic, headRevision string) []codesignal.Diagnostic {
	return stampProjectDiagnostics(diagnostics, "head", headRevision, "")
}

// baseProjectDiagnostics prefixes each diagnostic's Kind with "base_",
// mirroring analyze_baseline.go's baseSyntaxDiagnostics ("syntax_errors" ->
// "base_syntax_errors"). Without this, a diff-mode run whose backend finds
// the same incompleteness on both revisions (e.g. two
// project_layer_bypass_coverage_incomplete diagnostics) would emit two
// byte-identical Diagnostic entries with no way to tell which revision each
// one describes. Side "base" and Revision baseRevision are additive,
// machine-readable versions of that same distinction (AC-VER-3).
func baseProjectDiagnostics(diagnostics []codesignal.Diagnostic, baseRevision string) []codesignal.Diagnostic {
	return stampProjectDiagnostics(diagnostics, "base", baseRevision, "base_")
}

// stampProjectDiagnostics copies diagnostics with Side and Revision set and
// Kind prefixed by kindPrefix, or returns nil when there are none.
func stampProjectDiagnostics(diagnostics []codesignal.Diagnostic, side, revision, kindPrefix string) []codesignal.Diagnostic {
	if len(diagnostics) == 0 {
		return nil
	}
	stamped := make([]codesignal.Diagnostic, len(diagnostics))
	for i, d := range diagnostics {
		d.Kind = kindPrefix + d.Kind
		d.Side = side
		d.Revision = revision
		stamped[i] = d
	}
	return stamped
}

// unparsedHeadPaths is the paths of the head files whose per-file analysis found a syntax error, in the input's order.
func unparsedHeadPaths(files []codesignal.FileChange) []string {
	var paths []string
	for _, f := range files {
		if f.Head != nil && f.Head.ParseStatus == "syntax_errors" {
			paths = append(paths, f.Path)
		}
	}
	return paths
}
