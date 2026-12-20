package doctor

import (
	"context"
	"io/fs"
)

const (
	toolName    = "doctor"
	toolVersion = "0.1.0"
)

// analyzer runs checks. Run wraps it so that state reused between runs can be added later without changing the
// public API (DR-25).
type analyzer struct{}

func (a *analyzer) run(ctx context.Context, in Input) (Report, error) {
	if err := validateInput(in); err != nil {
		return Report{}, err
	}
	report := newReport(in, mustBuiltinSpec())
	if err := ctx.Err(); err != nil {
		return withNotice(report, cancelledNotice(err)), err
	}
	notice, found, err := rootNotice(in.FS)
	if err != nil {
		return Report{}, err
	}
	if found {
		report = withNotice(report, notice)
	}
	if err := ctx.Err(); err != nil {
		return withNotice(report, cancelledNotice(err)), err
	}
	return report, nil
}

// newReport returns the report of a run that has found nothing yet. Every list is empty rather than nil, so its
// JSON reads [] and two equal runs marshal to the same bytes.
func newReport(in Input, spec specData) Report {
	_, linkFacts := in.FS.(fs.ReadLinkFS)
	return Report{
		SpecVersion:      spec.Version,
		Tool:             Tool{Name: toolName, Version: toolVersion},
		Complete:         true,
		IncompleteCauses: []IncompleteCause{},
		Scope:            Scope{Mode: ScopeFull, Paths: []string{}, RulesSkipped: []string{}},
		Findings:         []Finding{},
		Notices:          []Notice{},
		Facts:            Facts{Files: []string{}},
		Inputs: Inputs{
			IgnoreSources: []string{},
			Limits:        appliedLimits(in.Limits, spec.Limits.Defaults),
			LinkFacts:     linkFacts,
		},
	}
}
