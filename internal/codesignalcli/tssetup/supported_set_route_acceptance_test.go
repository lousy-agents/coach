package tssetup

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/internal/codesignalcli/projectreadiness"
	"github.com/lousy-agents/coach/internal/codesignalcli/tstoolchain"
)

var _ = Describe("the route without mise follows the supported TypeScript set (TSV-2, TSV-3)", func() {
	BeforeEach(func() {
		shipped := tstoolchain.SupportedTypescriptVersions
		tstoolchain.SupportedTypescriptVersions = []string{"7.0.2", "7.1.2"}
		DeferCleanup(func() { tstoolchain.SupportedTypescriptVersions = shipped })
	})

	It("names the whole set and pins the version the compiler check expects", func() {
		route := MiseRoute(projectreadiness.Checks{Compiler: projectreadiness.Check{
			Code:            projectreadiness.GapTypescriptCompilerMissing,
			DeclaredVersion: "~5.4",
			ExpectedVersion: "7.0.2",
		}}, "coach codesignal --baseline")

		Expect(route).To(ContainSubstring("which cannot supply 7.0.2 or 7.1.2, and mise is not installed."))
		Expect(route).To(ContainSubstring("2) Pin TypeScript 7.0.2 in your global mise config."))
		Expect(route).To(ContainSubstring("   mise use -g npm:typescript@7.0.2\n"))
	})

	It("pins the newer version when the compiler check expects it", func() {
		route := MiseRoute(projectreadiness.Checks{Compiler: projectreadiness.Check{
			Code:            projectreadiness.GapTypescriptCompilerMissing,
			DeclaredVersion: "^5",
			ExpectedVersion: "7.1.2",
		}}, "coach codesignal --baseline")

		Expect(route).To(ContainSubstring("   mise use -g npm:typescript@7.1.2\n"))
	})
})
