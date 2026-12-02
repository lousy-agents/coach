package main

import (
	"fmt"
	"os"

	"github.com/lousy-agents/coach/internal/codesignalcli/tstoolchain"
)

func userInstallWithLockfile(manager string) string {
	return fmt.Sprintf("Coach cannot install TypeScript for this project. Run %s install, then rerun this command to see which TypeScript version it installed.", manager)
}

func userInstallViteApp(lockfile, contents string) string {
	repo := newTempGitRepo()
	commitFile(repo, "package.json", `{"name":"app","private":true,"type":"module","devDependencies":{"typescript":"~7.0.2"}}`+"\n")
	commitFile(repo, "tsconfig.json", `{"compilerOptions":{}}`+"\n")
	commitFile(repo, "project.json", `{"schema_version":"1","roots":["."]}`+"\n")
	if lockfile != "" {
		commitFile(repo, lockfile, contents)
	}
	return repo
}

func userInstallRepoDeclaring(declared, installed, lockfile string) string {
	repo := newTempGitRepo()
	devDependencies := "{}"
	if declared != "" {
		devDependencies = fmt.Sprintf(`{"typescript":%q}`, declared)
	}
	commitFile(repo, "package.json", fmt.Sprintf(`{"name":"app","private":true,"devDependencies":%s}`+"\n", devDependencies))
	commitFile(repo, "tsconfig.json", `{"compilerOptions":{}}`+"\n")
	commitFile(repo, "project.json", `{"schema_version":"1","roots":["."]}`+"\n")
	if lockfile != "" {
		commitFile(repo, lockfile, `{"name":"app","lockfileVersion":3}`+"\n")
	}
	if installed != "" {
		writeInstalledTypescript(repo, tstoolchain.SupportedTypescriptVersions[0])
		writeWorktreeFile(repo, "node_modules/typescript/package.json", fmt.Sprintf(`{"name":"typescript","version":%q}`+"\n", installed))
	}
	return repo
}

func userInstallPathWith(manager, version string) string {
	path := writeStubNodeScript("v24.9.9") + string(os.PathListSeparator) + pathExcludingToolchain()
	if manager == "" {
		return path
	}
	return writeStubNodeScript("v24.9.9") + string(os.PathListSeparator) + writeRecordingStubPackageManagerScript(manager, version) + string(os.PathListSeparator) + pathExcludingToolchain()
}

func userInstallPrepareCompiler(doc readinessResultDoc) (readinessNextActionDoc, bool) {
	for _, action := range doc.NextActions {
		if action.Kind == "prepare_compiler" {
			return action, true
		}
	}
	return readinessNextActionDoc{}, false
}
