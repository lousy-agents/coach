package main

import (
	"github.com/lousy-agents/coach/internal/codesignalcli/invocation"
	"github.com/lousy-agents/coach/internal/codesignalcli/policyref"
	"github.com/lousy-agents/coach/internal/codesignalcli/projectreadiness"
	"github.com/lousy-agents/coach/internal/codesignalcli/tssetup"
	"github.com/lousy-agents/coach/internal/codesignalcli/tstoolchain"
)

// compilerGapRouteLine is the one line a scan prints for a compiler gap that Coach cannot set up, when the way forward is a
// route the user walks themselves, in order: with no mise, install it, pin the compiler and rerun the scan; with nothing
// but an install to do, run it and rerun. It is empty for every other gap, which keeps its own wording. It never says that
// nothing is executable above a command that works.
func compilerGapRouteLine(readiness *projectreadiness.Result, policy policyref.Ref, dir string) string {
	if readiness == nil {
		return ""
	}
	menu := tssetup.ResolvedMenu(*readiness, dir, policy)
	rerun := invocation.Command{Mode: invocation.Scan, Policy: policy}.Phrase("")
	if tstoolchain.GuidanceOfResult(readiness) != "" {
		if tssetup.MiseNotInstalled(menu.Withheld) && declarationCannotSupply(readiness.Checks.Compiler.DeclaredVersion) {
			return tssetup.MiseRoute(readiness.Checks, rerun)
		}
		return ""
	}
	if line, ok := tssetup.ScanInstallRoute(menu, readiness.Checks, rerun); ok {
		return line
	}
	return ""
}

// scanGuidance is the unsupported-TypeScript wording a scan prints for a compiler gap. A user whose mise is installed gets it
// without the sentence about installing mise, and with the scan to rerun after the pin.
func scanGuidance(readiness *projectreadiness.Result, policy policyref.Ref, dir string) string {
	guidance := tstoolchain.GuidanceOfResult(readiness)
	if guidance != "" {
		rerun := tssetup.ScanRerun(readiness.Checks.Runtime, invocation.Command{Mode: invocation.Scan, Policy: policy}.Phrase(""))
		if refused, ok := tstoolchain.RefusedMiseGuidance(guidance, tstoolchain.RefusedMiseVersion(readiness.MiseChoices), rerun); ok {
			return refused
		}
	}
	if guidance == "" || tssetup.MiseNotInstalled(tssetup.ResolvedMenu(*readiness, dir, policy).Withheld) {
		return guidance
	}
	return tstoolchain.ForUserWithMise(guidance, tssetup.ScanRerun(readiness.Checks.Runtime, invocation.Command{Mode: invocation.Scan, Policy: policy}.Phrase("")))
}

// declarationCannotSupply is whether the project's own declaration rules out the supported compiler, or declares none, so
// that no install of its dependencies could be what is missing.
func declarationCannotSupply(declared string) bool {
	return declared == "" || tstoolchain.DeclarationExcludesSupportedTypescript(declared)
}
