package doctor_test

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("a report on a checkout git wrote to this machine (AC-1.3, plan §11.2)", func() {
	DescribeTable("is the same through osfs and fstest.MapFS, at two checkout paths, with HOME and XDG_CONFIG_HOME empty or a developer's",
		func(spec machineSpec) { spec()(checkThroughOSFS) },
		Entry("for a Claude, Codex and Copilot setup with imports, links, an ignored file and Unicode names", equivalenceSpec(claudeSetupTree)),
		Entry("for a repository with no agent file", equivalenceSpec(readmeTree)),
	)

	It("is the same in a checkout folder named proj and one named tests, which skips no top-level fixtures folder", func() {
		rootNameSpec()(checkThroughOSFS)
	})

	It("reads an absolute @import that names the first checkout as absolute, there and in a second checkout", func() {
		absoluteImportSpec()(checkThroughOSFS)
	})

	It("reports a directory a non-root user cannot list as an unreadable-directory notice, as it reports the same refusal from an fs.FS", func() {
		unreadableDirectorySpec()(checkThroughOSFS)
	})

	It("reads @docs\\a.md as the file named docs\\a.md, and @Design\\ Docs/x.md as Design Docs/x.md", func() {
		backslashSpec()(checkThroughOSFS)
	})

	It("is the same for LF and CRLF checkouts, with and without a BOM", func() {
		lineEndingsSpec()(checkThroughOSFS)
	})
})

var _ = Describe("each machine-independence spec (#1371)", func() {
	DescribeTable("fails against a deliberately machine-dependent stub, on the check that names its dependency",
		func(spec machineSpec, stub checker, failure string) {
			verify := spec()

			err := InterceptGomegaFailure(func() { verify(stub) })

			Expect(err).To(MatchError(ContainSubstring(failure)))
		},
		Entry("equivalence, against a stub that applies the user's global git excludes (audit 1)",
			equivalenceSpec(claudeSetupTree), checker(readsGlobalExcludes), "a developer's HOME"),
		Entry("equivalence, against a stub that names ignore sources by host path (audit 3)",
			equivalenceSpec(claudeSetupTree), checker(namesSourcesByHostPath), "a second checkout path"),
		Entry("root name, against a stub that skips fixtures in a checkout named tests (audit 2)",
			machineSpec(rootNameSpec), checker(skipsFixturesInTests), "named tests"),
		Entry("absolute import, against a stub that reads one inside the checkout (audit 4)",
			machineSpec(absoluteImportSpec), checker(readsAbsoluteImportsInsideCheckout), "is not external there"),
		Entry("unreadable directory, against a stub that empties a directory it cannot list (audit 5)",
			machineSpec(unreadableDirectorySpec), checker(emptiesRefusedDirectories), "is not reported"),
		Entry("backslash, against a stub that reads a backslash as a separator (audit 9)",
			machineSpec(backslashSpec), checker(readsBackslashAsSeparator), "read as a separator"),
		Entry("line endings, against a stub that keeps each CR (audit 11)",
			machineSpec(lineEndingsSpec), checker(keepsCarriageReturns), "CRLF line endings"),
		Entry("line endings, against a stub that keeps the BOM (audit 11)",
			machineSpec(lineEndingsSpec), checker(keepsBOM), "start with a BOM"),
	)
})
