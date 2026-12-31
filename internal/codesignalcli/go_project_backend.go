package codesignalcli

import (
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"time"

	"github.com/lousy-agents/coach/internal/codesignalcli/projectconfig"
	"github.com/lousy-agents/coach/internal/codesignalcli/revisionfs"
	"github.com/lousy-agents/coach/pkg/codesignal"
	"github.com/lousy-agents/coach/pkg/projectmodel"
)

// goProjectBuildWallTime bounds one BuildGoModel/BuildGoLayerBypass call's
// WallTime budget field. Matches epic #208's frozen "Snapshot/import facts"
// phase row in the "Initial resource defaults" table (60s). BuildGoModel
// does not enforce WallTime itself; BuildGoLayerBypass does, as a hard
// context.WithTimeout wall-clock deadline over its witness search (see
// pkg/projectmodel/go_layer_bypass.go's BuildGoLayerBypass).
const goProjectBuildWallTime = 60 * time.Second

// goProjectMaxInputBytes bounds the cumulative analyzed source bytes
// BuildGoModel reads across all files. It is a dedicated constant, not a
// reuse of revisionfs.MaxListBytes (revisionfs's `git ls-tree -r`
// path-listing cap), because the two bound different dimensions: changing
// the ls-tree cap must not silently change this model-build budget. Set to
// 50 MiB per revision per epic #208's frozen "Snapshot/import facts" row;
// callers must not change this value without a versioned contract update
// (see that issue's "Initial resource defaults" table).
const goProjectMaxInputBytes = 50 << 20

// Identity constants for architecture.layer_violation ProjectChanges emitted
// by goProjectBackend. goLayerRuleVersion tracks EvaluateGoLayerViolations'
// own evaluation semantics (pkg/codesignal); goLayerBackendVersion tracks
// this backend's own build/wiring, independent of the evaluator. Both are
// part of a ProjectChange's lifecycle identity (see project_fingerprint.go)
// and must only change when the corresponding logic changes.
const (
	goLayerRuleVersion    = "1"
	goLayerBackendVersion = "go-layer-policy@1"
)

// Identity constants for architecture.layer_bypass ProjectChanges emitted by
// goProjectBackend. goBypassRuleVersion tracks EvaluateGoLayerBypass's own
// evaluation semantics (pkg/codesignal); goBypassBackendVersion tracks this
// backend's own build/wiring, independent of the evaluator -- mirroring the
// goLayerRuleVersion/goLayerBackendVersion split above.
const (
	goBypassRuleVersion    = "1"
	goBypassBackendVersion = "go-layer-bypass@1"
)

// goProjectBudgets bounds every BuildGoModel call goProjectBackend issues,
// and is also passed as-is to every BuildGoLayerBypass call when the config
// declares required_layer. It is pinned to epic #208's frozen "Snapshot/
// import facts" phase row in the "Initial resource defaults" table -- that
// issue states corpus measurements "may revise them only through a
// versioned contract update", so these values must track that table, not be
// chosen independently. Repository-controlled input must never be read
// unboundedly (see revisionfs's
// revisionfs.MaxListBytes/maxSnapshotFileBytes and projectconfig's git-read
// budgets for the same convention). MaxInputFiles and MaxInputBytes are
// enforced by discoverGoProject (the snapshot walk both BuildGoModel and
// BuildGoLayerBypass perform before doing anything else); WallTime is
// additionally enforced by BuildGoLayerBypass only (see
// goProjectBuildWallTime); MaxGraphNodes and MaxGraphEdges are enforced by
// BuildGoLayerBypass's own call-graph construction (buildGoCallGraphFromLoaded)
// but not by BuildGoModel, which never builds a call graph. MaxWorkingSetBytes
// remains a reserved field with no truncating effect on either call yet, but
// is still set to the table's finite value here so Model.Coverage.Budgets
// never advertises "unbounded" for a dimension this backend intends to
// bound once enforcement lands. See goLayerBypassMaxSearchNodes for why
// LayerBypassOptions.MaxSearchNodes deliberately does not reuse
// MaxGraphNodes.
var goProjectBudgets = projectmodel.GoBudgets{
	WallTime:           goProjectBuildWallTime,
	MaxInputFiles:      5000,
	MaxInputBytes:      goProjectMaxInputBytes,
	MaxGraphNodes:      100000,
	MaxGraphEdges:      500000,
	MaxWorkingSetBytes: 512 << 20,
}

// GoProjectBudgets is what a scan's Go project analysis may read, for a caller that must see the same project.
func GoProjectBudgets() projectmodel.GoBudgets { return goProjectBudgets }

// buildGoLayerBypass is the BuildGoLayerBypass seam evaluateRevision calls.
// Tests may replace it to inject a deterministic LayerBypassResult (e.g. an
// incomplete Coverage) directly, mirroring the runProjectConfigGit seam
// convention of the git readers,
// instead of forcing the real search to truncate by giving
// goLayerBypassMaxSearchNodes a finite value.
var buildGoLayerBypass func(ctx context.Context, snapshot fs.FS, opts projectmodel.LayerBypassOptions) (projectmodel.LayerBypassResult, error) = projectmodel.BuildGoLayerBypass

// goLayerBypassMaxSearchNodes bounds the total call-graph nodes
// BuildGoLayerBypass's witness search visits across every source's BFS
// traversal *combined* (LayerBypassOptions.MaxSearchNodes shares one
// nodesVisited counter across all sources -- see
// pkg/projectmodel/go_layer_bypass.go's searchLayerBypassWitnesses), not
// per handler. This is deliberately 0 (unbounded): do not give it a finite
// default, and in particular do not reuse goProjectBudgets.MaxGraphNodes
// here -- that ceiling bounds one call graph's total size, not a search
// that revisits nodes once per source, so a repo with only a few dozen
// handler-shaped sources sharing one call graph would exhaust it and
// degrade every architecture.layer_bypass and architecture.layer_violation
// ProjectChange in the report to lifecycle "unknown" even though nothing
// pathological happened. The real production bound on this search's cost
// is goProjectBuildWallTime's hard context deadline (BuildGoLayerBypass
// checks ctx.Err() per BFS node/source), combined with the call graph's own
// finite size from MaxGraphNodes/MaxGraphEdges (enforced by
// buildGoCallGraphFromLoaded) -- so a single traversal can never exceed the
// graph's own capped size regardless of this value.
const goLayerBypassMaxSearchNodes = 0

// goProjectBackend is the ProjectBackend for --project-language go: it
// builds a projectmodel.Model from an immutable Git snapshot and evaluates
// it against the config's layer policy via
// codesignal.EvaluateGoLayerViolations. When the config declares
// required_layer, it additionally runs projectmodel.BuildGoLayerBypass over
// the same snapshot and evaluates the result via
// codesignal.EvaluateGoLayerBypass, appending any architecture.layer_bypass
// ProjectChanges alongside the layer-violation ones (issue #253).
type goProjectBackend struct{}

// NewGoProjectBackend returns the ProjectBackend registered for
// --project-language go. Analyze always builds the head-side model; when
// req.Baseline is false (diff mode) it additionally builds the base-side
// model and sets ProjectBackendResult.BaseAnalyzed. A revision that cannot
// be read as a Git snapshot (see revisionfs.New) is returned as a real
// error, not swallowed into an empty result.
// newGoAnalysisMemo makes the memo that both sides of one analysis share; a spec replaces it to see the memo it is given.
var newGoAnalysisMemo = projectmodel.NewGoAnalysisMemo

func NewGoProjectBackend() ProjectBackend {
	return &goProjectBackend{}
}

func (b *goProjectBackend) Analyze(ctx context.Context, req ProjectBackendRequest) (*ProjectBackendResult, error) {
	var config projectconfig.Config
	if err := json.Unmarshal(req.Config, &config); err != nil {
		return nil, fmt.Errorf("coach: decoding validated project config: %w", err)
	}
	policy := layerPolicyFromConfig(config)
	bypassLayer, hasBypassLayer := goBypassLayerFromConfig(config)

	memo := newGoAnalysisMemo()
	head, err := b.evaluateRevision(ctx, snapshotOpenerOrCommitted(req.HeadSnapshot), req.Dir, req.HeadRevision, config.Roots, policy, bypassLayer, hasBypassLayer, req.ConfigDigest, memo, req.TestOnly, req.IncludesTests)
	if err != nil {
		return nil, err
	}

	head.coverage = withEmptyRootsJudged(head.coverage, config.Roots, head.emptyRoots, req.HeadUnreadable)

	result := &ProjectBackendResult{
		HeadChanges:     head.changes,
		HeadDiagnostics: head.diagnostics,
		HeadCoverage:    &head.coverage,

		HeadBypassCoverage: head.bypassCoverage,

		HeadLayerMembership: head.membership,
	}
	if hasBypassLayer {
		result.BypassSearchBound = goLayerBypassSearchBound
	}
	if req.Baseline {
		return result, nil
	}

	base, err := b.evaluateRevision(ctx, committedSnapshot, req.Dir, req.BaseRevision, config.Roots, policy, bypassLayer, hasBypassLayer, req.ConfigDigest, memo, req.TestOnly, req.IncludesTests)
	if err != nil {
		return nil, err
	}
	result.BaseChanges = base.changes
	result.BaseDiagnostics = base.diagnostics
	result.BaseCoverage = &base.coverage
	result.BaseBypassCoverage = base.bypassCoverage
	result.BaseLayerMembership = base.membership
	result.BaseAnalyzed = true
	return result, nil
}

// goLayerBypassSearchBound is what projectmodel.BuildGoLayerBypass's call graph follows: a call through a function value
// has no statically known callee, so a bypass through one is not found (#1208).
const goLayerBypassSearchBound = "follows direct calls, method calls and interface calls with a single implementation; calls through an interface with several implementations, a function value (a method value passed as a callback, or a func-typed field), reflection, or a framework that runs a registered handler are not followed"

// goRevisionEvaluation is what evaluateRevision observes at one revision.
type goRevisionEvaluation struct {
	changes     []codesignal.ProjectChange
	diagnostics []codesignal.Diagnostic
	coverage    projectmodel.Coverage
	// bypassCoverage is the layer-bypass search's own coverage, nil when the policy sets no required_layer.
	bypassCoverage *projectmodel.Coverage
	membership     *projectmodel.LayerMembership
	// emptyRoots is what the message of project_roots_empty names when no file was seen (see observeEmptyGoRoots).
	emptyRoots goEmptyRootsObservation
}

// evaluateRevision builds a Go project model at revision and evaluates it
// against policy, returning one architecture.layer_violation ProjectChange
// per violating package pair plus the model's own Coverage. When
// hasBypassLayer is true, it additionally runs BuildGoLayerBypass over the
// same snapshot and appends one architecture.layer_bypass ProjectChange per
// high-confidence witness EvaluateGoLayerBypass returns.
//
// Diagnostics returned alongside EvaluateGoLayerViolations' ProjectChanges
// are discarded, matching that evaluator's existing convention here.
// EvaluateGoLayerBypass's diagnostics are not discarded: its
// project_layer_bypass_coverage_incomplete diagnostic must reach the
// report, so it is returned alongside the ProjectChanges.
// LayerBypassResult.Coverage is returned whole as the bypass phase's own
// coverage, which degrades the lifecycle of layer-bypass witnesses and the
// reported coverage, and is folded into the returned Coverage through
// bypassCoverageForFold, so only a cause the layer rules share degrades
// every finding's lifecycle (#1211).
func (b *goProjectBackend) evaluateRevision(ctx context.Context, open SnapshotOpener, dir, revision string, roots []string, policy codesignal.LayerPolicy, bypassLayer projectmodel.BypassLayer, hasBypassLayer bool, configDigest string, memo *projectmodel.GoAnalysisMemo, testOnly func(path string) bool, includesTests bool) (goRevisionEvaluation, error) {
	snapshot, err := open(dir, revision)
	if err != nil {
		return goRevisionEvaluation{}, fmt.Errorf("coach: building Go snapshot at revision %q: %w", revision, err)
	}
	defer revisionfs.Release(snapshot)

	model, err := projectmodel.BuildGoModel(snapshot, projectmodel.SnapshotMeta{
		Revision:     revision,
		ConfigDigest: configDigest,
	}, projectmodel.GoBuildOptions{
		Roots:         roots,
		Budgets:       goProjectBudgets,
		Memo:          memo,
		TestOnly:      testOnly,
		IncludesTests: includesTests,
	})
	if err != nil {
		return goRevisionEvaluation{}, fmt.Errorf("coach: building Go project model at revision %q: %w", revision, err)
	}

	model = projectmodel.ModelInScope(model, testOnly, includesTests)
	policy.TestOnly = testOnly

	changes, _ := codesignal.EvaluateGoLayerViolations(model, policy, goLayerRuleVersion, goLayerBackendVersion, configDigest)
	coverage := model.Coverage
	var diagnostics []codesignal.Diagnostic
	var bypassCoverage *projectmodel.Coverage

	if hasBypassLayer {
		bypassResult, err := buildGoLayerBypass(ctx, snapshot, projectmodel.LayerBypassOptions{
			RequiredLayer:  bypassLayer,
			Roots:          roots,
			Budgets:        goProjectBudgets,
			MaxSearchNodes: goLayerBypassMaxSearchNodes,
		})
		if err != nil {
			return goRevisionEvaluation{}, fmt.Errorf("coach: building Go layer-bypass model at revision %q: %w", revision, err)
		}
		bypassChanges, bypassDiagnostics := codesignal.EvaluateGoLayerBypass(bypassResult, goBypassRuleVersion, goBypassBackendVersion, configDigest)
		changes = append(changes, bypassChanges...)
		diagnostics = append(diagnostics, bypassDiagnostics...)
		coverage = combineProjectCoverage(coverage, bypassCoverageForFold(bypassResult.Coverage))
		bypassCoverage = &bypassResult.Coverage
	}

	return goRevisionEvaluation{
		changes:        changes,
		diagnostics:    diagnostics,
		coverage:       coverage,
		bypassCoverage: bypassCoverage,
		membership:     projectmodel.GoLayerMembership(model, roots, projectScopePolicyFromConfig(nil, policy).Layers),

		emptyRoots: observeEmptyGoRoots(snapshot, coverage, roots),
	}, nil
}
