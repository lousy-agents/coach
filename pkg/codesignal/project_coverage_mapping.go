package codesignal

import "github.com/lousy-agents/coach/pkg/domain"

// BypassPhaseBounded marks a bypass-phase coverage whose search read everything it was asked to and followed direct calls
// from the handler only, with at least one call left unfollowed. It maps to ProvenanceBounded when the phase is complete.
const BypassPhaseBounded = "bounded"

// ProvenanceBounded is the provenance value for a search that was limited by design and not cut short: distinct from
// "incomplete", which is a budget or a layer the search could not use, and which fails --fail-on-incomplete-coverage.
const ProvenanceBounded = "bounded"

// mapCoveragePhase converts a phase-specific Coverage observation to one of
// the five frozen D7 vocabulary strings: complete, incomplete, not_run,
// not_requested, and bounded for a TypeScript bypass search that read everything and followed only the handler's own body.
//
// scopeNil must be true when the corresponding side's ProjectScope is nil
// (the analyzer never produced root_scopes for that revision). When scopeNil
// is true and the coverage carries DiagBackendUnavailable, the outcome is
// "not_run" rather than "incomplete", distinguishing "never ran" from
// "ran but found coverage gaps".
func mapCoveragePhase(cov *domain.Coverage, scopeNil bool) string {
	if cov == nil {
		return "not_run"
	}
	if cov.Phase == "not_requested" {
		return "not_requested"
	}
	if cov.Phase == BypassPhaseBounded && cov.Complete {
		return ProvenanceBounded
	}
	if scopeNil && hasDiagCode(cov, domain.DiagBackendUnavailable) {
		return "not_run"
	}
	if cov.Complete {
		return "complete"
	}
	return "incomplete"
}

func hasDiagCode(cov *domain.Coverage, code string) bool {
	for _, d := range cov.Diagnostics {
		if d.Code == code {
			return true
		}
	}
	return false
}

// buildProjectProvenance constructs the ProjectProvenance for a report.
// Returns nil when Options.ProjectEnabled is false or input.Language is not
// "typescript" (Go schema-2 reports omit provenance).
func buildProjectProvenance(input Input, opts Options) *ProjectProvenance {
	if !opts.ProjectEnabled || input.Language != "typescript" {
		return nil
	}
	headScopeNil := input.HeadProjectScope == nil
	headCov := ProvenanceCoverage{
		Model:        mapCoveragePhase(input.HeadModelCoverage, headScopeNil),
		Bypass:       mapCoveragePhase(input.HeadBypassCoverage, headScopeNil),
		Reachability: mapCoveragePhase(input.HeadReachabilityCoverage, headScopeNil),
	}
	headCov.BypassStrictExempt = headCov.Bypass == "incomplete" && input.HeadBypassStrictExempt
	analyzerProtocolVersion := input.AnalyzerProtocolVersion
	if analyzerProtocolVersion == 0 {
		analyzerProtocolVersion = 1
	}
	var packageManager *ProvenancePackageManager
	if input.PackageManagerKind != "" {
		packageManager = &ProvenancePackageManager{
			Kind:    input.PackageManagerKind,
			Version: input.PackageManagerVersion,
			Origin:  input.PackageManagerOrigin,
		}
	}

	prov := &ProjectProvenance{
		Language:       "typescript",
		ConfigDigest:   input.ConfigDigest,
		SelectedRoots:  input.SelectedRoots,
		PackageManager: packageManager,
		Analyzer: ProvenanceAnalyzer{
			Version:         input.AnalyzerVersion,
			Digest:          input.AnalyzerDigest,
			ProtocolVersion: analyzerProtocolVersion,
		},
		Runtime: ProvenanceRuntime{
			Kind:            input.RuntimeKind,
			Version:         input.RuntimeVersion,
			Origin:          input.RuntimeOrigin,
			CompilerVersion: input.CompilerVersion,
			CompilerOrigin:  input.CompilerOrigin,
		},
		Head: ProvenanceRevision{
			Revision: input.Scope.Revision,
			Coverage: headCov,
		},
	}
	if input.ProjectBaseAnalyzed {
		baseScopeNil := input.BaseProjectScope == nil
		prov.Base = &ProvenanceRevision{
			Revision: input.Scope.Base,
			Coverage: ProvenanceCoverage{
				Model:        mapCoveragePhase(input.BaseModelCoverage, baseScopeNil),
				Bypass:       mapCoveragePhase(input.BaseBypassCoverage, baseScopeNil),
				Reachability: mapCoveragePhase(input.BaseReachabilityCoverage, baseScopeNil),
			},
		}
	}
	return prov
}
