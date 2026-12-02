package main

import "github.com/lousy-agents/coach/internal/codesignalcli/tstoolchain"

// productionCompilerSources is the only place that says where the compiler of a scan may come from outside the repository and
// which digests it may have. Everything below receives it; nothing below makes its own.
func productionCompilerSources() tstoolchain.CompilerSources {
	return tstoolchain.CompilerSources{Locate: tstoolchain.LocateMiseTypescriptInstall, Digests: compilerDigests()}
}
