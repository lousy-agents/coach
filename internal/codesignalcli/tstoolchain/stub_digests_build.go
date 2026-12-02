//go:build coachstubcompilers

package tstoolchain

// PublishedAndStubDigests is the digests the build for the acceptance suite accepts: the published packages, and the stubs and
// variants that its specs install. Only that suite builds with the tag, into a temporary directory of its own, and only the
// composition root of the command chooses between this and PublishedDigests.
func PublishedAndStubDigests(name, version string) []string {
	return append(PublishedDigests(name, version), stubCompilerDigests[name+"@"+version]...)
}
