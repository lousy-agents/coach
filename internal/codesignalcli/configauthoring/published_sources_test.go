package configauthoring

import "github.com/lousy-agents/coach/internal/codesignalcli/tstoolchain"

// publishedSources are the compiler sources of the command a user runs: mise as it is installed, and the published packages.
func publishedSources() tstoolchain.CompilerSources {
	return tstoolchain.CompilerSources{Locate: tstoolchain.LocateMiseTypescriptInstall, Digests: tstoolchain.PublishedDigests}
}
