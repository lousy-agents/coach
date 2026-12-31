package tstoolchain_test

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/internal/codesignalcli/projectreadiness"
	"github.com/lousy-agents/coach/internal/codesignalcli/tstoolchain"
)

var _ = Describe("the compiler check follows the supported TypeScript set (TSV-2, TSV-3)", func() {
	BeforeEach(func() {
		shipped := tstoolchain.SupportedTypescriptVersions
		tstoolchain.SupportedTypescriptVersions = []string{"7.0.2", "7.1.2"}
		DeferCleanup(func() { tstoolchain.SupportedTypescriptVersions = shipped })
		GinkgoT().Setenv("PATH", "")
	})

	check := func(declared, installed string) projectreadiness.Check {
		GinkgoHelper()
		dir := GinkgoT().TempDir()
		manifest := `{"name":"app","version":"1.0.0"}`
		if declared != "" {
			manifest = fmt.Sprintf(`{"name":"app","version":"1.0.0","devDependencies":{"typescript":%q}}`, declared)
		}
		Expect(os.WriteFile(filepath.Join(dir, "package.json"), []byte(manifest), 0o600)).To(Succeed())
		if installed != "" {
			compiler := filepath.Join(dir, "node_modules", "typescript")
			Expect(os.MkdirAll(compiler, 0o750)).To(Succeed())
			Expect(os.WriteFile(filepath.Join(compiler, "package.json"), fmt.Appendf(nil, `{"name":"typescript","version":%q}`, installed), 0o600)).To(Succeed())
		}
		notInstalledByMise := func(context.Context, string) (string, bool) { return "", false }
		return tstoolchain.ResolveCompilerWith(notInstalledByMise, dir, nil)
	}

	DescribeTable("with nothing installed, a declaration that admits a supported version is left to the install step",
		func(declared, expected string) {
			got := check(declared, "")

			Expect(tstoolchain.DeclarationExcludesSupportedTypescript(declared)).To(BeFalse())
			Expect(tstoolchain.CarriesUnsupportedGuidance(got)).To(BeFalse(), "detail: %s", got.Detail)
			Expect(got.ExpectedVersion).To(Equal(expected))
		},
		Entry("only the older version", "~7.0.2", "7.0.2"),
		Entry("only the newer version", "~7.1.0", "7.1.2"),
		Entry("both versions", "^7", "7.1.2"),
	)

	It("names the whole set and pins the newest when the project declares no TypeScript", func() {
		got := check("", "")

		Expect(got.ExpectedVersion).To(Equal("7.1.2"))
		Expect(got.Detail).To(HavePrefix("Coach analyses with TypeScript 7.0.2 or 7.1.2; "))
		Expect(got.Detail).To(ContainSubstring("mise use -g npm:typescript@7.1.2\n"))
		Expect(got.Detail).To(ContainSubstring("becomes 7.1.2;"))
		Expect(tstoolchain.CarriesUnsupportedGuidance(got)).To(BeTrue())
	})

	DescribeTable("an unsupported installed version is told the whole set and one version the declaration admits",
		func(declared, installed, expected string) {
			got := check(declared, installed)

			Expect(got.Code).To(Equal(projectreadiness.GapTypescriptVersionMismatch))
			Expect(got.SupportedVersions).To(Equal([]string{"7.0.2", "7.1.2"}))
			Expect(got.ExpectedVersion).To(Equal(expected))
			Expect(got.Detail).To(HavePrefix("Coach analyses with TypeScript 7.0.2 or 7.1.2. "))
			Expect(got.Detail).To(ContainSubstring("make " + expected + " available through mise"))
			Expect(got.Detail).To(ContainSubstring("mise use -g npm:typescript@" + expected + "\n"))
			Expect(got.Detail).To(ContainSubstring("becomes " + expected + ";"))
		},
		Entry("a declaration that admits only the older version", "~7.0.2", "7.0.3", "7.0.2"),
		Entry("a declaration that admits neither", "^5", "5.4.0", "7.1.2"),
		Entry("a range too long to echo whole, which admits only the older version", "~7.0.2"+strings.Repeat(" || ^5", 20), "7.0.3", "7.0.2"),
	)

	It("reports a declaration that admits neither version as excluding Coach", func() {
		Expect(tstoolchain.DeclarationExcludesSupportedTypescript("^5")).To(BeTrue())
	})
})
