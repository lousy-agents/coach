package tstoolchain

// DigestSource is the tree digests an installed package may have: the digests of the package npm publishes under name at
// version, and nothing else in a shipped build. Every compiler Coach would run is compared against it before anything from the
// tree is executed, whatever origin it was found at.
type DigestSource func(name, version string) []string

// PublishedDigests is the digests of the packages npm publishes, which is all that the build every user runs accepts.
func PublishedDigests(name, version string) []string {
	if want, known := publishedCompilerDigests[name+"@"+version]; known {
		return []string{want}
	}
	return nil
}
