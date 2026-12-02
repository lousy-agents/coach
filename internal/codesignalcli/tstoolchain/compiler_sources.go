package tstoolchain

// CompilerSources is what the compiler resolution consults outside the repository it judges: where mise put a compiler, and
// which tree digests an installed compiler may have. The composition root of the command wires the real ones, and tests give
// their own where a fake install stands in for a compiler. A source with no digests accepts no compiler: there is no value of
// it that means "anything".
type CompilerSources struct {
	Locate  MiseLocator
	Digests DigestSource
}
