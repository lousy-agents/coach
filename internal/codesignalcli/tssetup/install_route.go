package tssetup

import (
	"github.com/lousy-agents/coach/internal/codesignalcli/projectreadiness"
	"github.com/lousy-agents/coach/internal/codesignalcli/shellword"
)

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
	return "coach codesignal: the TypeScript project analysis did not run. " + declarationClause(checks.Compiler) + ", and mise is not installed.\n1) Install and activate mise: https://mise.jdx.dev/getting-started.html\n2) Pin TypeScript 7.0.2 in your global mise config. That changes tsc for every directory without its own mise pin, including this one. Coach changes no files in this project. Once the project's dependencies are installed, its npm scripts and npx use the project's own TypeScript; until then they also resolve to 7.0.2. Undo with mise unuse -g npm:typescript. Run:\n   mise use -g npm:typescript@7.0.2\n3) Rerun in this directory: " + rerun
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
