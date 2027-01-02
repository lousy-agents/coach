package initrepo

import (
	"errors"
	"fmt"
	"strings"

	"github.com/lousy-agents/coach/internal/codesignalcli/projectreadiness"
	"github.com/lousy-agents/coach/internal/codesignalcli/shellword"
	"github.com/lousy-agents/coach/internal/codesignalcli/tstoolchain"
	"github.com/lousy-agents/coach/internal/codesignalcli/tstoolchain/verifiedcompiler"
	"github.com/lousy-agents/coach/internal/policyproposal"
)

func missingTSConfig() policyproposal.Prerequisite {
	return policyproposal.Prerequisite{
		Action:      policyproposal.ActionAddTSConfig,
		Reason:      "no tsconfig.json was found in the committed files outside test and generated directories",
		Instruction: "add a tsconfig.json that lists your source files and commit it",
	}
}

// missingToolchain is the prerequisite a failure to start the analysis names, and whether it names one.
func (r *Repository) missingToolchain(err error, roots []string) (policyproposal.Prerequisite, bool) {
	var runtime *tstoolchain.RuntimeUnresolvedError
	var compiler *tstoolchain.CompilerUnresolvedError
	var fetch *verifiedcompiler.FetchError
	switch {
	case errors.As(err, &runtime):
		return missingNode(), true
	case errors.As(err, &compiler):
		return missingCompiler(tstoolchain.ResolveCompiler(r.root, roots), compiler.Code), true
	case errors.As(err, &fetch):
		return policyproposal.Prerequisite{
			Action:      policyproposal.ActionFetchCompiler,
			Reason:      "coach could not get its copy of TypeScript",
			Instruction: strings.TrimSuffix(fetch.Message, ", then rerun"),
		}, true
	}
	return policyproposal.Prerequisite{}, false
}

func missingNode() policyproposal.Prerequisite {
	majors := strings.Join(tstoolchain.SupportedNodeMajorsCopy(), " or ")
	found := tstoolchain.CheckNode().Version
	if found == "" {
		found = "none on PATH"
	}
	return policyproposal.Prerequisite{
		Action:      policyproposal.ActionInstallNode,
		Reason:      "reading TypeScript imports needs Node " + majors + "; found " + shellword.Display(found),
		Instruction: "install Node " + majors,
	}
}

// missingCompiler names an install where one is enough, and otherwise the readiness check, which has the route for
// each other case.
func missingCompiler(check projectreadiness.Check, code string) policyproposal.Prerequisite {
	version := tstoolchain.NewestSupportedTypescriptVersion()
	missing := policyproposal.Prerequisite{
		Action: policyproposal.ActionAddCompiler,
		Reason: fmt.Sprintf("%s: coach reads the version to use from the TypeScript your project installed, %s",
			code, tstoolchain.SupportedTypescriptPhrase()),
		Instruction: "run coach codesignal --baseline --check-project --project-language typescript and do what it says about TypeScript",
	}
	declared := check.DeclaredVersion
	switch {
	case code != projectreadiness.GapTypescriptCompilerMissing:
	case declared == "":
		missing.Instruction = "install TypeScript " + version + " in this project, for example with npm install -D typescript@" + version
	case !tstoolchain.DeclarationExcludesSupportedTypescript(declared):
		missing.Instruction = "install this project's dependencies, which declare TypeScript " + shellword.Display(declared)
	}
	return missing
}
