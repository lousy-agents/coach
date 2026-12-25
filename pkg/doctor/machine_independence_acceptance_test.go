package doctor_test

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("a report on a checkout git wrote to this machine (AC-1.3, plan §11.2)", func() {
	DescribeTable("is the same through osfs and fstest.MapFS, at two checkout paths, with HOME and XDG_CONFIG_HOME empty or a developer's",
		func(spec machineSpec) { spec()(checkThroughOSFS) },
		Entry("for a Claude, Codex and Copilot setup with imports, links, an ignored file and a name outside the BMP", equivalenceSpec(claudeSetupTree)),
		Entry("for a repository with no agent file", equivalenceSpec(readmeTree)),
		Entry("for one name in NFC and NFD, kept as two files", equivalenceSpec(unicodeNamesTree, nfcName, nfdName)),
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

	It("reads @docs\\a.md and [x](docs\\a.md) as the file named docs\\a.md, and @Design\\ Docs/x.md as Design Docs/x.md", func() {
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
		Entry("equivalence, against a stub that reads a folder named ~ from the user's home (audit 7)",
			equivalenceSpec(claudeSetupTree), checker(readsTildeFromHome), "a developer's HOME"),
		Entry("equivalence, against a stub that reports each name in NFC (audit 8)",
			equivalenceSpec(unicodeNamesTree, nfcName, nfdName), checker(normalizesNames), "a name the checkout holds is missing"),
		Entry("root name, against a stub that skips fixtures in a checkout named tests (audit 2)",
			machineSpec(rootNameSpec), checker(skipsFixturesInTests), "named tests"),
		Entry("absolute import, against a stub that reads one inside the checkout (audit 4)",
			machineSpec(absoluteImportSpec), checker(readsAbsoluteImportsInsideCheckout), "is not external there"),
		Entry("unreadable directory, against a stub that empties a directory it cannot list (audit 5)",
			machineSpec(unreadableDirectorySpec), checker(emptiesRefusedDirectories), "is not reported"),
		Entry("backslash, against a stub that reads a backslash as a separator (audit 9)",
			machineSpec(backslashSpec), checker(readsBackslashAsSeparator), "a backslash in an import is read as a separator"),
		Entry("backslash, against a stub that reads a backslash in a Markdown link as a separator (#1432)",
			machineSpec(backslashSpec), checker(readsLinkBackslashAsSeparator), "a backslash in a link is read as a separator"),
		Entry("line endings, against a stub that keeps each CR (audit 11)",
			machineSpec(lineEndingsSpec), checker(keepsCarriageReturns), "gives another report than one with LF"),
		Entry("line endings, against a stub that keeps the BOM (audit 11)",
			machineSpec(lineEndingsSpec), checker(keepsBOM), "start with a BOM"),
		Entry("line endings, against a stub that counts the BOM in line 1's columns (audit 11)",
			machineSpec(lineEndingsSpec), checker(shiftsColumnsAfterBOM), "start with a BOM"),
	)
})

var _ = Describe("the line-ending spec's checks on what git wrote", func() {
	It("fail on an LF checkout that a gitattributes file made CRLF, so two CRLF checkouts cannot pass as LF and CRLF", func() {
		dir := newScriptedRepo().commit(crlfAttributesTree()).checkout(false, "first", "repo")

		err := InterceptGomegaFailure(func() { expectLFCheckout(dir) })

		Expect(err).To(MatchError(ContainSubstring("with a CR")))
	})

	It("fail on a CRLF checkout that git wrote with LF", func() {
		dir := newScriptedRepo().commit(lineEndingTree(false)).checkout(false, "first", "repo")

		err := InterceptGomegaFailure(func() { expectCRLFCheckout(dir) })

		Expect(err).To(MatchError(ContainSubstring("without CRLF")))
	})
})
