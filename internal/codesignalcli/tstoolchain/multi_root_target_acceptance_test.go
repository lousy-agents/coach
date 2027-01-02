package tstoolchain_test

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/internal/codesignalcli/tstoolchain"
)

var _ = Describe("the version named for several roots is one every declaring root admits (TSV-2, TSV-5)", func() {
	BeforeEach(func() {
		shipped := tstoolchain.SupportedTypescriptVersions
		tstoolchain.SupportedTypescriptVersions = []string{"7.0.2", "7.1.2"}
		DeferCleanup(func() { tstoolchain.SupportedTypescriptVersions = shipped })
		GinkgoT().Setenv("PATH", "")
	})

	DescribeTable("with nothing installed",
		func(first, second, expected string) {
			dir := GinkgoT().TempDir()
			for root, declared := range map[string]string{"a": first, "b": second} {
				Expect(os.MkdirAll(filepath.Join(dir, root), 0o750)).To(Succeed())
				manifest := fmt.Appendf(nil, `{"name":%q,"version":"1.0.0","devDependencies":{"typescript":%q}}`, root, declared)
				Expect(os.WriteFile(filepath.Join(dir, root, "package.json"), manifest, 0o600)).To(Succeed())
			}
			notInstalledByMise := func(context.Context, string) (string, bool) { return "", false }

			check := tstoolchain.ResolveCompilerWith(notInstalledByMise, dir, []string{"a", "b"})

			Expect(check.ExpectedVersion).To(Equal(expected), "%+v", check)
			if check.Detail != "" {
				Expect(check.Detail).To(ContainSubstring("mise use -g npm:typescript@" + expected))
			}
		},
		Entry("a first root that admits neither leaves the choice to the second", "^5", "~7.0.2", "7.0.2"),
		Entry("the newer root does not outvote the older", "^7.0.0", "~7.0.2", "7.0.2"),
		Entry("roots with no version in common get the newest", "~7.0.2", "~7.1.2", "7.1.2"),
	)
})
