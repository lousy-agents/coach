package tstoolchain

func resolveProjectRoot(worktreeRoot, root string) projectRootOutcome {
	outcome := projectRootOutcome{root: root}
	selected := SelectedRootAbs(worktreeRoot, root)
	if finding := rootLeavingRepository(worktreeRoot, selected); finding.found() {
		return outcome.refused(finding)
	}
	manifestDir, ok := NearestPackageJSONDir(selected, worktreeRoot)
	if !ok {
		return outcome
	}
	outcome.manifestDir = manifestDir
	if finding := compilerLeavingRepository(worktreeRoot, manifestDir); finding.found() {
		return outcome.refused(finding)
	}
	return readProjectRoot(outcome, worktreeRoot)
}

// readProjectRoot reads the manifest and the installed compiler of the root's manifest directory, which are inside the
// repository.
func readProjectRoot(outcome projectRootOutcome, worktreeRoot string) projectRootOutcome {
	manifestDir := outcome.manifestDir
	manifestFields, manifestUnreadable := readPackageJSONTypescriptFields(manifestDir)
	if manifestUnreadable {
		outcome.unreadable = true
		outcome.manifestUnreadable = true
		outcome.unreadableFile = unreadableFileOf(worktreeRoot, manifestDir, "package.json")
		return outcome
	}
	installedVersion, installedExists, installedUnreadable := readInstalledTypescriptVersion(manifestDir)
	if installedUnreadable {
		outcome.unreadable = true
		outcome.installedUnreadable = true
		outcome.unreadableFile = unreadableFileOf(worktreeRoot, manifestDir, "node_modules/typescript/package.json")
		return outcome
	}

	declaration, ambiguous := declaredTypescriptVersion(manifestFields)
	if ambiguous {
		outcome.ambiguous = true
		return outcome
	}
	// The installed compiler is this root's candidate, classed by its probed
	// version alone; the declaration governs setup choices and warnings only
	// (epic #280, owner decision D4). A declaration with nothing installed
	// beside it therefore resolves nothing, whatever it declares.
	outcome.declaration = declaration
	outcome.installed = installedExists
	if installedExists {
		outcome.finding = installedVersion
		outcome.candidate = installedVersion
	}
	outcome.disqualified = disqualifyingDeclaration(declaration)
	return outcome
}

// compilerPathIn is the repository path of the installed compiler of a root's manifest directory.
func compilerPathIn(worktreeRoot, manifestDir string) string {
	if path := unreadableFileOf(worktreeRoot, manifestDir, "node_modules/typescript"); path != "" {
		return path
	}
	return "node_modules/typescript"
}
