package tssetup

import (
	"fmt"
	"slices"
	"strings"

	"github.com/lousy-agents/coach/internal/codesignalcli/policyref"
	"github.com/lousy-agents/coach/internal/codesignalcli/projectreadiness"
	"github.com/lousy-agents/coach/internal/codesignalcli/shellword"
	"github.com/lousy-agents/coach/internal/codesignalcli/tstoolchain"
)

// WithSetupRoute makes --check-project's prepare_compiler step agree with the scan's setup menu, the one that decides
// whether a consented Coach flow can run the step ("executable" means one can). The menu is the readiness snapshot's
// choices with project_package decided by the manifest context it would install in (withProjectPackageResolution), which
// the snapshot alone cannot say (#1091).
//
// When the menu offers nothing, the step is not executable and its detail says what the user does themselves: run their
// own install and rerun the check, naming the manager a lockfile names. Where several manifest contexts are why
// project_package is withheld, a single install would not help, and the detail says what was ruled out instead. When
// project_package is the only executable choice, the detail names the interactive terminal scan as the route, because
// --prepare-compiler runs mise alone. Package managers are not listed among the choices when project_package is
// withheld. A result with no prepare_compiler step is returned as it was.
func WithSetupRoute(result *projectreadiness.Result, dir string, policy policyref.Ref) *projectreadiness.Result {
	if result == nil {
		return nil
	}
	readiness := *result
	index := slices.IndexFunc(readiness.NextActions, func(action projectreadiness.NextAction) bool {
		return action.Kind == projectreadiness.NextActionPrepareCompiler
	})
	if index < 0 {
		return result
	}
	actions := slices.Clone(readiness.NextActions)
	actions[index] = routedPrepareCompiler(actions[index], readiness, ResolvedMenu(readiness, dir, policy), policy)
	readiness.NextActions = actions
	return &readiness
}

// ResolvedMenu is the setup menu the scan offers for readiness: the choices readiness allows, with project_package
// withheld where the manifest context it would install in cannot be resolved to one.
func ResolvedMenu(readiness projectreadiness.Result, dir string, policy policyref.Ref) Menu {
	menu, _, _ := withProjectPackageResolution(AvailableChoices(readiness), dir, readiness.Revision, policy)
	return menu
}

// routedPrepareCompiler keeps the step's own detail when the compiler check carries the unsupported-TypeScript wording: that
// wording is the way out, and the scan prints it in place of any setup route. Otherwise the detail is the reasons nothing
// can run, or the route the scan offers.
func routedPrepareCompiler(action projectreadiness.NextAction, readiness projectreadiness.Result, menu Menu, policy policyref.Ref) projectreadiness.NextAction {
	if !menuOffersChoice(menu, ChoiceProjectPackage) {
		action.Choices = withoutPackageManagerKind(action.Choices, readiness.Checks.PackageManager.Kind)
	}
	nothingToRun := !menuOffersExecutableChoice(menu)
	if nothingToRun {
		action.Executable = false
		action.Choices = nil
	}
	if tstoolchain.GuidanceOf(readiness.Checks.Compiler) != "" {
		return action
	}
	if nothingToRun {
		action.Detail = noSetupChoiceDetail(menu, readiness.Checks)
	} else {
		action.Detail = ScanSetupOfferRemediation(readiness.Checks.Compiler.Code, menu, policy)
	}
	return action
}

// noSetupChoiceDetail is what a step with nothing to run says. Ambiguous manifest contexts, a package manager that failed
// its own check (a lockfile for one Coach does not support), and a declaration an install cannot change the outcome of
// get the reasons, because installing is not what they need; otherwise the user installs their dependencies themselves
// and reruns the check, as the lockfile (or its absence) allows.
func noSetupChoiceDetail(menu Menu, checks projectreadiness.Checks) string {
	const rerun = ", then rerun this command to see which TypeScript version it installed."
	if install, ok := installInstruction(menu, checks); ok {
		return install + rerun
	}
	return WithheldChoicesSummary(menu.Withheld)
}

// ScanInstallRoute is the line a scan prints when nothing can be set up for it and the user's own install is the way
// forward: the same instruction --check-project gives, ending in the scan to rerun. It reports false when the reasons are what
// the user needs instead.
func ScanInstallRoute(menu Menu, checks projectreadiness.Checks, rerun string) (string, bool) {
	install, ok := installInstruction(menu, checks)
	if !ok {
		return "", false
	}
	return "coach codesignal: " + install + ", then rerun: " + rerun, true
}

// installInstruction is the "run your package manager's install" instruction, without what follows it, or false when the
// withheld reasons say more than an install would.
func installInstruction(menu Menu, checks projectreadiness.Checks) (string, bool) {
	const cannotInstall = "Coach cannot install TypeScript for this project. "
	packageManager := checks.PackageManager
	switch {
	case withheldForManifestContext(menu) || !installCanChange(checks.Compiler):
		return "", false
	case packageManager.State == projectreadiness.Pass && packageManager.Kind != "":
		return cannotInstall + "Run " + packageManager.Kind + " install", true
	case packageManager.State == projectreadiness.NotChecked:
		return cannotInstall + "Run your package manager's install (npm, pnpm, or Bun)", true
	}
	return "", false
}

// MiseNotInstalled is whether the setup menu ruled out both mise scopes because no mise could be run, as opposed to mise
// being installed and holding no pin.
func MiseNotInstalled(withheld []WithheldChoice) bool {
	for _, entry := range withheld {
		if (entry.Kind == ChoiceGlobalMise || entry.Kind == ChoiceProjectMise) && entry.Reason == projectreadiness.ReasonMiseUnverifiable {
			return true
		}
	}
	return false
}

// MiseRoute is the numbered route for a project whose declaration cannot supply the supported TypeScript, when mise is not
// installed: install and activate it, pin the compiler, rerun the scan. Each step is one thing a person types or does.
func MiseRoute(checks projectreadiness.Checks, rerun string) string {
	return "coach codesignal: the TypeScript project analysis did not run. " + declarationClause(checks.Compiler) + ", and mise is not installed. 1) Install and activate mise: https://mise.jdx.dev/getting-started.html  2) mise use -g npm:typescript@7.0.2  3) Rerun in this directory: " + rerun
}

func declarationClause(compiler projectreadiness.Check) string {
	if compiler.DeclaredVersion == "" {
		return "This project does not declare TypeScript"
	}
	return "This project declares TypeScript " + shellword.Display(compiler.DeclaredVersion) + installedClause(compiler) + ", which cannot supply 7.0.2"
}

// installedClause says which TypeScript the project has when it has one Coach cannot use: a mismatch names the version, and
// a broken install says it cannot be used. Nothing installed says nothing.
func installedClause(compiler projectreadiness.Check) string {
	switch {
	case compiler.FoundVersion == "":
		return ""
	case compiler.Code == projectreadiness.GapTypescriptVersionMismatch:
		return " (installed " + shellword.Display(compiler.FoundVersion) + ")"
	}
	return " (installed " + shellword.Display(compiler.FoundVersion) + ", which cannot be used)"
}

func withheldForManifestContext(menu Menu) bool {
	return slices.ContainsFunc(menu.Withheld, func(entry WithheldChoice) bool {
		return entry.Kind == ChoiceProjectPackage && (entry.Reason == setupChoiceReasonManifestContextAmbiguous || entry.Reason == setupChoiceReasonManifestContextUnresolved)
	})
}

func withoutPackageManagerKind(choices []string, kind string) []string {
	if choices == nil {
		return nil
	}
	return slices.DeleteFunc(slices.Clone(choices), func(choice string) bool { return choice == kind })
}

// WithheldChoicesSummary says why the setup menu offers nothing: every candidate it ruled out, with its reason. It is
// the sentence the scan prints when the same menu leaves the customer without a next step.
func WithheldChoicesSummary(withheld []WithheldChoice) string {
	if len(withheld) == 0 {
		return ""
	}
	reasons := make([]string, 0, len(withheld))
	for _, entry := range withheld {
		reasons = append(reasons, fmt.Sprintf("%s (%s)", entry.Kind, entry.Reason))
	}
	return "no compiler-setup choice is executable here: " + strings.Join(reasons, ", ") + "."
}

// scanRouteFor is the terminal scan's route when the menu that scan opens offers project_package and no mise scope.
func scanRouteFor(readiness *projectreadiness.Result, dir string, policy policyref.Ref) string {
	if readiness == nil {
		return ""
	}
	return ScanSetupOfferRemediation(readiness.Checks.Compiler.Code, ResolvedMenu(*readiness, dir, policy), policy)
}
