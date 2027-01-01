package noshow

import (
	"cmp"
	"context"
	"io/fs"
	"slices"

	"github.com/lousy-agents/coach/pkg/noshow/internal/overlay"
)

const (
	toolName    = "noshow"
	toolVersion = "0.1.0"
)

// analyzer runs checks. Run wraps it so that state reused between runs can be added later without changing the
// public API (DR-25).
type analyzer struct{}

func (a *analyzer) run(ctx context.Context, in Input) (Report, error) {
	report, _, err := a.runCounting(ctx, in)
	return report, err
}

// runCounting is run that also returns the walk's count of work beyond its FS calls (walker.work).
func (a *analyzer) runCounting(ctx context.Context, in Input) (Report, int, error) {
	return a.runHearing(ctx, in, nil)
}

// runHearing is runCounting that passes each link a copy judges quiet to onQuiet (walker.onQuiet).
func (a *analyzer) runHearing(ctx context.Context, in Input, onQuiet func(path, target string)) (Report, int, error) {
	return a.runListening(ctx, in, hearing{onQuiet: onQuiet})
}

// hearing holds what a spec listens to during a run.
type hearing struct {
	onQuiet   func(path, target string)
	onVerdict func(path string, isDir, ignored bool)
	onHold    func(count int)
	// folder is where the spec has the repository lie, for claudeMdExcludes; "" is a folder that no pattern names.
	folder string
	// onChecked hears the walker once the built-in checks have run.
	onChecked func(w *walker)
	// onWalked runs once the walk has finished, while the walker still holds what it built, so a spec can measure the
	// memory the run keeps.
	onWalked func()
}

// runListening is runCounting that passes what the walk decides to the spec's hearing.
func (a *analyzer) runListening(ctx context.Context, in Input, hear hearing) (Report, int, error) {
	rules, err := validateInput(in)
	if err != nil {
		return Report{}, 0, err
	}
	spec := mustBuiltinSpec()
	report := newReport(in, spec)
	w := newWalker(ctx, in.FS, report.Inputs.Limits, spec)
	w.scope = newRunScope(in.Paths)
	rules, report.Scope = w.rulesInScope(rules)
	if err := ctx.Err(); err != nil {
		report.Notices = append(report.Notices, w.rules.notices...)
		return withNotice(report, cancelledNotice(err)), 0, err
	}
	w.parallelReads = in.ParallelReads
	w.onQuiet = hear.onQuiet
	w.folder = cmp.Or(hear.folder, unknownFolder)
	w.ignore = newIgnoreState(in.Ignore, w.step, w.spendOnIgnore)
	w.ignore.onVerdict = hear.onVerdict
	w.references.held.onHold = hear.onHold
	if err := w.makeOverlay(); err != nil {
		return Report{}, 0, err
	}
	switch {
	case w.err != nil:
	case w.scope == nil:
		w.walkTree()
	default:
		w.walkScope()
	}
	w.walkNotices = len(w.notices)
	w.walkEnded = w.err != nil
	if w.err == nil {
		w.checkAgentFiles()
	}
	if hear.onChecked != nil {
		hear.onChecked(w)
	}
	if hear.onWalked != nil {
		hear.onWalked()
	}
	if w.err == nil {
		w.runRules(rules)
	}
	report, err = finishReport(report, w, in.ListFiles)
	return report, w.work, publicError(err, w.contextEnded)
}

// finishReport fills the report from the walk. A run the caller's FS broke has no report; a cancelled one keeps what
// it found, with a cancelled notice last.
func finishReport(report Report, w *walker, listFiles bool) (Report, error) {
	if isInvalidInput(w.err) {
		return Report{}, w.err
	}
	report.Facts = w.facts(listFiles)
	report.Findings = w.findings()
	report.Notices = append(report.Notices, w.notices...)
	report.Notices = append(report.Notices, w.ignoreWork.notices...)
	report.Notices = append(report.Notices, w.imports.notices...)
	report.Notices = append(report.Notices, w.mentions.notices...)
	report.Notices = append(report.Notices, w.scope.undecided()...)
	report.Notices = append(report.Notices, w.references.notices...)
	report.Notices = append(report.Notices, w.keyProblems.notices...)
	report.Notices = append(report.Notices, w.rules.notices...)
	if w.err != nil {
		report.Notices = append(report.Notices, cancelledNotice(w.err))
	}
	report.Scope.FullScanAdvised = w.scope.advisesFullScan()
	return withCompleteness(report), w.err
}

// newReport returns the report of a run that has found nothing yet. Every list is empty rather than nil, so its
// JSON reads [] and two equal runs marshal to the same bytes.
func newReport(in Input, spec specData) Report {
	_, linkFacts := in.FS.(fs.ReadLinkFS)
	isOverlay := overlay.Is(in.FS)
	return Report{
		SpecVersion:      spec.Version,
		Tool:             Tool{Name: toolName, Version: toolVersion},
		Complete:         true,
		IncompleteCauses: []IncompleteCause{},
		Scope:            Scope{Mode: ScopeFull, Paths: []string{}, RulesSkipped: []string{}},
		Findings:         []Finding{},
		Notices:          []Notice{},
		Facts:            Facts{AgentFiles: []string{}, ApplyTo: []PathPatterns{}, RulePaths: []PathPatterns{}, Edges: []Edge{}},
		Inputs: Inputs{
			IgnoreSources:      ignoreSources(in.Ignore),
			Limits:             appliedLimits(in.Limits, spec.Limits.Defaults),
			LinkFacts:          linkFacts,
			Overlay:            isOverlay,
			HarnessAssumptions: slices.Clone(spec.Assumptions),
		},
	}
}
