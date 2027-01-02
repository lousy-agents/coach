package tssetup

import (
	"cmp"
	"strings"

	"github.com/lousy-agents/coach/internal/codesignalcli/projectreadiness"
	"github.com/lousy-agents/coach/internal/codesignalcli/shellword"
	"github.com/lousy-agents/coach/internal/codesignalcli/tstoolchain"
)

// ScanInstallRoute is the line a scan prints when nothing can be set up for it and the user's own install is the way
// forward: the same instruction --check-project gives, ending in the scan to rerun. It reports false when the reasons are what
// the user needs instead.
func ScanInstallRoute(menu Menu, checks projectreadiness.Checks, rerun string) (string, bool) {
	install, ok := installInstruction(menu, checks)
	if !ok {
		return "", false
	}
	return "coach codesignal: " + install + ", then rerun: " + ScanRerun(checks.Runtime, rerun), true
}

// checkRerunSentence ends --check-project's install step: rerun the check, through `mise exec --` when Node comes from
// mise, for the reason ScanRerun gives. It names no coach command, as the step cannot name the person's policy.
func checkRerunSentence(runtime projectreadiness.Check) string {
	if runtime.MiseProvided {
		return ", then rerun this command (through `mise exec --` if you ran the install that way) to see which TypeScript version it installed."
	}
	return ", then rerun this command to see which TypeScript version it installed."
}

// ScanRerun is the scan rerun a route prints. When Node comes from mise, it runs through `mise exec --`: from a shell
// without mise activated a bare rerun finds no Node again, and `mise exec --` works in an activated shell too. A rerun
// withheld as a sentence (a policy name that cannot be printed) gets `mise exec --` as words, never as a command prefix.
func ScanRerun(runtime projectreadiness.Check, rerun string) string {
	switch {
	case !runtime.MiseProvided:
		return rerun
	case !strings.HasPrefix(rerun, "coach "):
		return rerun + ", with `mise exec --` in front of the coach command"
	}
	return "mise exec -- " + rerun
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
		return cannotInstall + "Run " + packageManager.Kind + " install" + miseExecInstallClause(checks.Runtime, packageManager.Kind), true
	case packageManager.State == projectreadiness.NotChecked:
		return cannotInstall + "Run your package manager's install (npm, pnpm, or Bun)" + miseExecInstallClause(checks.Runtime, ""), true
	}
	return "", false
}

// miseExecInstallClause names the `mise exec` form of the install when the Node Coach found is one mise installed: a
// person who runs Coach through `mise exec` has no npm on PATH for the bare install (gate 6, #282). It is empty for a
// Node from anywhere else, so that route reads as it always has. With no manager known (no lockfile) it names none, so a
// pnpm or Bun project is not told to run npm.
func miseExecInstallClause(runtime projectreadiness.Check, manager string) string {
	if !runtime.MiseProvided {
		return ""
	}
	if manager == "" {
		return "; if your Node comes from mise and mise is not activated, put `mise exec --` in front of that install command"
	}
	return "; if your Node comes from mise and mise is not activated, run the install through `mise exec --`, e.g. `mise exec -- " + manager + " install`"
}

// MiseNotInstalled is whether the setup menu ruled out both mise scopes because no mise could be run, as opposed to mise
// being installed and holding no pin.
func MiseNotInstalled(withheld []WithheldChoice) bool {
	if tstoolchain.MiseOnPath() {
		return false
	}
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
	version := cmp.Or(checks.Compiler.ExpectedVersion, tstoolchain.NewestSupportedTypescriptVersion())
	return "coach codesignal: the TypeScript project analysis did not run. " + declarationClause(checks.Compiler) + ", and mise is not installed.\n1) Install and activate mise: https://mise.jdx.dev/getting-started.html\n2) Pin TypeScript " + version + " in your global mise config. That changes tsc for every directory without its own mise pin, including this one. Coach changes no files in this project. Undo with mise unuse -g npm:typescript. Run:\n   mise use -g npm:typescript@" + version + "\n3) Rerun in this directory: " + rerun
}

func declarationClause(compiler projectreadiness.Check) string {
	if compiler.DeclaredVersion == "" {
		if fault := tstoolchain.ManifestFaultOf(compiler.Detail); fault != "" {
			return strings.ToUpper(fault[:1]) + fault[1:]
		}
		return "This project does not declare TypeScript"
	}
	return "This project declares TypeScript " + shellword.Display(compiler.DeclaredVersion) + installedClause(compiler) + ", which cannot supply " + tstoolchain.SupportedTypescriptPhrase()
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
