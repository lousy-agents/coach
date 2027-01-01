package tstoolchain

// The specs below compare where a finding is, so each reads the path of the finding the production function returns.

func linkLeavingPath(repoReal, dir string) string { return linkLeavingRepository(repoReal, dir).path }

func rootLeavingPath(repoRoot, selected string) string {
	return rootLeavingRepository(repoRoot, selected).path
}

func compilerLeavingPath(repoRoot, manifestDir string) string {
	return compilerLeavingRepository(repoRoot, manifestDir).path
}

func namedPartOf(repoReal, repoRoot, path string) string {
	return namedPart(repoReal, repoRoot, leavesRepository.at(path))
}
