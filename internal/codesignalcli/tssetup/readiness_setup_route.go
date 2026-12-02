package tssetup

import (
	"fmt"
	"slices"
	"strings"

	"github.com/lousy-agents/coach/internal/codesignalcli/policyref"
	"github.com/lousy-agents/coach/internal/codesignalcli/projectreadiness"
	"github.com/lousy-agents/coach/internal/codesignalcli/tstoolchain"
)

// WithSetupRoute makes --check-project's prepare_compiler step agree with the scan about project_package, the one choice
// whose eligibility the readiness snapshot cannot decide alone, because it depends on which manifest context the install
// would run in (withProjectPackageResolution). "Executable" means some consented Coach flow can run the step.
//
// When the scan would withhold project_package and nothing else is offered, the step is not executable and its detail says
// what was ruled out. When project_package is the only executable choice, the detail names the interactive terminal scan
// as the route, because --prepare-compiler runs mise alone (#1091). A step with no project_package choice to judge is
// returned as it was, and so is a result with no prepare_compiler step.
func WithSetupRoute(result *projectreadiness.Result, dir, revision string, policy policyref.Ref) *projectreadiness.Result {
	if result == nil {
		return nil
	}
	readiness := *result
	index := slices.IndexFunc(readiness.NextActions, func(action projectreadiness.NextAction) bool {
		return action.Kind == projectreadiness.NextActionPrepareCompiler
	})
	offered := AvailableChoices(readiness)
	if index < 0 || !menuOffersChoice(offered, ChoiceProjectPackage) {
		return result
	}
	menu, _, _ := withProjectPackageResolution(offered, dir, revision, policy)
	actions := slices.Clone(readiness.NextActions)
	actions[index] = routedPrepareCompiler(actions[index], readiness, menu, policy)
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
		action.Detail = WithheldChoicesSummary(menu.Withheld)
	} else {
		action.Detail = ScanSetupOfferRemediation(readiness.Checks.Compiler.Code, menu, policy)
	}
	return action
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
