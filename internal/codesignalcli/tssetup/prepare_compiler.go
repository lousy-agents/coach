package tssetup

import (
	"bufio"
	"context"
	"io"

	"github.com/lousy-agents/coach/internal/codesignalcli/invocation"
	"github.com/lousy-agents/coach/internal/codesignalcli/policyref"
	"github.com/lousy-agents/coach/internal/codesignalcli/projectcheck"
	"github.com/lousy-agents/coach/internal/codesignalcli/projectreadiness"
	"github.com/lousy-agents/coach/internal/codesignalcli/tstoolchain"
)

// PrepareCompilerMiseResult reports one interactive prepare_compiler mise
// setup session's outcome. NoChoicesOffered, Cancelled, and a completed
// install attempt (Trusted/Attempted/Succeeded) are three separate,
// non-overlapping outcomes: there was nothing to set up, the user declined
// to proceed, and an install actually ran, are distinct facts a caller must
// not conflate when deciding whether anything was mutated or reported.
type PrepareCompilerMiseResult struct {
	// PolicyRequired is true while checks.Policy has not passed: guided
	// policy authoring is the required first interactive action while a
	// policy gap and a compiler gap coexist, so compiler setup is never
	// offered -- no choice is ever listed and no prompt is ever shown.
	// aggregateReadiness itself still reports prepare_compiler as executable
	// in this case; this flow is the point that actually withholds the
	// choice.
	PolicyRequired bool

	// PolicyCode is readiness.Checks.Policy.Code while PolicyRequired is
	// true. The refusal prints it (policy_invalid, policy_missing) so the
	// customer sees which policy gap blocked setup.
	PolicyCode string

	// PolicyRemedy is the remedy readiness named for the failing policy while
	// PolicyRequired is true: restore it, author a new one, or neither.
	PolicyRemedy projectreadiness.PolicyRemedy

	// CauseText is why no remedy fixes the failing policy, in the words the
	// scan prints for it, while PolicyRequired is true and the remedy names none.
	CauseText string

	// PolicyCause is the same reason as a stable word.
	PolicyCause projectreadiness.PolicyCause

	// NoChoicesOffered is true when the prepare_compiler next action was
	// absent, not executable, or named no mise installation choice at all --
	// nothing was set up and the compiler gap stands. It is not a
	// cancellation: no prompt was ever shown.
	NoChoicesOffered bool

	// ScanRoute names the interactive terminal scan as the way to set up with the project package manager, when it is the
	// one choice that could: --prepare-compiler runs mise alone. Empty otherwise.
	ScanRoute string
	// CompilerGuidance is the unsupported-TypeScript wording the compiler check carries: a version mismatch, or a missing
	// compiler whose declaration an install cannot satisfy. It is empty for every other compiler state.
	CompilerGuidance string

	// Cancelled is true when the user declined an explicit choice selection
	// or the single-use install confirmation, including any unrecognized
	// answer: no default is ever assumed. No install was attempted when
	// this is true.
	Cancelled bool

	// Choice is the mise origin the user selected ("mise_project" or
	// "mise_global"), set once selection completed regardless of what
	// happened afterward.
	Choice string

	// Trusted, Attempted, Observed, Succeeded, Code, Origin, Class, and
	// NativePath mirror miseInstallResult's own fields for the install that
	// was actually run. They are all zero when Cancelled or NoChoicesOffered
	// is true. VerificationFailed, AttemptFailed, and NeverStarted classify
	// a !Succeeded outcome.
	Trusted    bool
	Attempted  bool
	Observed   bool
	Succeeded  bool
	Code       string
	Origin     string
	Class      string
	NativePath string

	// Version mirrors miseInstallResult.Version when an install outcome was
	// actually observed; otherwise it falls back to the requested
	// TypeScript version, so a failure message can always name the tool
	// spec that may have been partially written even when no installed
	// version was ever observed.
	Version string

	// PostInstallReadiness holds the rerun readiness result computed after a
	// successful install, nil otherwise.
	PostInstallReadiness *projectreadiness.Result

	// PostInstallReadinessError holds a failure rerunning readiness after an
	// otherwise-successful install. The install itself already succeeded and
	// is not rolled back; this only means the fresh readiness verdict could
	// not be computed.
	PostInstallReadinessError error

	// RuntimeGapCode is set when readiness.Checks.Runtime independently fails
	// with a gap this flow has no setup command for (node_missing,
	// node_unsupported): a runtime-boundary gap takes priority over a
	// simultaneously offerable prepare_compiler action, mirroring the real
	// scan's own priority (PrepareTSRuntime resolves host Node before ever
	// attempting compiler resolution). No prompt is ever shown when this is
	// set.
	RuntimeGapCode string
}

// VerificationFailed reports whether the install subprocess itself exited
// 0, but the resulting TypeScript install did not classify as eligible.
func (r PrepareCompilerMiseResult) VerificationFailed() bool {
	return r.Observed && r.Class != ""
}

// AttemptFailed reports whether a just-run install was observed to time
// out, overflow its output budget, or exit non-zero.
func (r PrepareCompilerMiseResult) AttemptFailed() bool {
	return r.Attempted
}

// NeverStarted reports whether the install could not even be started (mise
// absent from PATH, or its own insulation could not be established).
func (r PrepareCompilerMiseResult) NeverStarted() bool {
	return r.Code != ""
}

// RunPrepareCompilerMiseSetup runs the interactive prepare_compiler mise
// setup session over in/out: present the offered mise installation choices,
// require an explicit selection with no default, show the full preview for
// that choice, require single-use explicit confirmation, then run the
// matching installMiseTypescriptProject/Global and, on success, rerun
// projectcheck.Run. readiness must be the caller's already-computed
// projectreadiness.Result for dir/revision/policy; it is never recomputed here
// except after a successful install.
//
// It never itself checks for a controlling terminal -- that gate belongs to
// the CLI caller, before readiness is even computed, mirroring
// runAuthorProjectConfigTypeScript/authorProjectConfigTypeScript's split.
func RunPrepareCompilerMiseSetup(ctx context.Context, dir, revision string, policy policyref.Ref, readiness *projectreadiness.Result, in io.Reader, out io.Writer) PrepareCompilerMiseResult {
	return runPrepareCompilerMiseSetupWith(tstoolchain.LocateMiseTypescriptInstall, ctx, dir, revision, policy, readiness, in, out)
}

// runPrepareCompilerMiseSetupWith is RunPrepareCompilerMiseSetup with the locator that finds the compiler mise installed
// given by the caller. The install verifies the compiler through it, and the readiness recheck after the install looks
// through it as well, so a test hands in a locator that finds the compiler where its stand-in for mise put it.
func runPrepareCompilerMiseSetupWith(locate tstoolchain.MiseLocator, ctx context.Context, dir, revision string, policy policyref.Ref, readiness *projectreadiness.Result, in io.Reader, out io.Writer) PrepareCompilerMiseResult {
	if readiness != nil && readiness.Checks.Policy.State != projectreadiness.Pass {
		return PrepareCompilerMiseResult{PolicyRequired: true, PolicyCode: readiness.Checks.Policy.Code, PolicyRemedy: readiness.Checks.Policy.Remedy, CauseText: readiness.Checks.Policy.CauseText, PolicyCause: readiness.Checks.Policy.PolicyCause}
	}
	if code, blocking := readinessHasBlockingRuntimeGap(readiness); blocking {
		return PrepareCompilerMiseResult{RuntimeGapCode: code}
	}
	action, ok := prepareCompilerNextAction(readiness)
	if !ok || !action.Executable {
		return PrepareCompilerMiseResult{NoChoicesOffered: true, CompilerGuidance: prepareCompilerGuidance(readiness, policy)}
	}
	choices := miseChoicesForPrepareCompiler(action)
	if len(choices) == 0 {
		return PrepareCompilerMiseResult{NoChoicesOffered: true, ScanRoute: scanRouteFor(readiness, dir, policy), CompilerGuidance: prepareCompilerGuidance(readiness, policy)}
	}

	printPolicyDisclosure(out, readiness)
	reader := bufio.NewReader(in)
	choice, cancelled := promptForMiseSetupChoice(out, reader, choices)
	if cancelled {
		return PrepareCompilerMiseResult{Cancelled: true}
	}

	worktreeRoot := tstoolchain.WorktreeRoot(dir)
	version, ok := tstoolchain.MiseScopeDeclaresInstallableCompiler(choice, worktreeRoot)
	if !ok {
		return PrepareCompilerMiseResult{Choice: choice}
	}
	printMisePreparePreview(out, choice, version)
	printPinnedVersionDiffers(out, readiness, version)

	if !promptForMiseInstallConfirmation(out, reader) {
		return PrepareCompilerMiseResult{Cancelled: true, Choice: choice}
	}

	installed := runSelectedMiseInstall(locate, ctx, choice, worktreeRoot, version)
	resultVersion := installed.Version
	if resultVersion == "" {
		resultVersion = version
	}
	outcome := PrepareCompilerMiseResult{
		Choice:     choice,
		Trusted:    installed.Trusted,
		Attempted:  installed.Attempted,
		Observed:   installed.Observed,
		Succeeded:  installed.Succeeded,
		Code:       installed.Code,
		Origin:     installed.Origin,
		Class:      installed.Class,
		NativePath: installed.NativePath,
		Version:    resultVersion,
	}
	if !installed.Trusted || !installed.Succeeded {
		return outcome
	}

	postInstall, err := projectcheck.RunWithLocator(locate, dir, revision, policy)
	if err == nil {
		outcome.PostInstallReadiness = &postInstall
	}
	outcome.PostInstallReadinessError = err
	return outcome
}

func runSelectedMiseInstall(locate tstoolchain.MiseLocator, ctx context.Context, choice, worktreeRoot, version string) miseInstallResult {
	switch choice {
	case tstoolchain.OriginMiseProject:
		return installMiseTypescriptProject(locate, ctx, worktreeRoot, version)
	case tstoolchain.OriginMiseGlobal:
		return installMiseTypescriptGlobal(locate, ctx, version)
	default:
		return miseInstallResult{}
	}
}

// prepareCompilerGuidance is the wording --prepare-compiler prints, with this command as the one to rerun where the mise on
// PATH is refused.
func prepareCompilerGuidance(readiness *projectreadiness.Result, policy policyref.Ref) string {
	guidance := tstoolchain.GuidanceOfResult(readiness)
	if guidance == "" {
		return ""
	}
	rerun := invocation.Command{Mode: invocation.PrepareCompiler, Policy: policy}.Phrase("")
	guidance, _ = tstoolchain.RefusedMiseGuidance(guidance, tstoolchain.RefusedMiseVersion(readiness.MiseChoices), rerun)
	return guidance
}
