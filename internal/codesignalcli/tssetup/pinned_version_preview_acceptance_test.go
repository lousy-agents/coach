package tssetup

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/internal/codesignalcli/policyref"
	"github.com/lousy-agents/coach/internal/codesignalcli/projectreadiness"
	"github.com/lousy-agents/coach/internal/codesignalcli/tstoolchain"
)

var _ = Describe("--prepare-compiler discloses that the mise pin differs from the version the project declares (TSV-3, TSV-5)", func() {
	DescribeTable("the preview",
		func(declared string, discloses bool) {
			shipped := tstoolchain.SupportedTypescriptVersions
			tstoolchain.SupportedTypescriptVersions = []string{"7.0.2", "7.1.2"}
			DeferCleanup(func() { tstoolchain.SupportedTypescriptVersions = shipped })
			repo := GinkgoT().TempDir()
			Expect(os.WriteFile(filepath.Join(repo, "mise.toml"), []byte("[tools]\n\"npm:typescript\" = \"7.0.2\"\n"), 0o600)).To(Succeed())
			readiness := readinessWithPrepareCompilerAction(projectreadiness.NextAction{
				Kind: projectreadiness.NextActionPrepareCompiler, Executable: true, Choices: []string{tstoolchain.OriginMiseProject},
			})
			readiness.Checks.Compiler.DeclaredVersion = declared
			var transcript bytes.Buffer

			RunPrepareCompilerMiseSetup(context.Background(), repo, "HEAD", policyref.Ref{}, readiness, strings.NewReader("mise_project\nno\n"), &transcript)

			const disclosure = "and Coach will analyse with TypeScript 7.0.2"
			if discloses {
				Expect(transcript.String()).To(ContainSubstring("This project declares TypeScript " + declared + ", " + disclosure))
			} else {
				Expect(transcript.String()).NotTo(ContainSubstring(disclosure))
			}
		},
		Entry("names both when the declaration excludes the pin", "~7.1.2", true),
		Entry("says nothing when the declaration admits the pin", "~7.0.2", false),
	)

	It("names the range of a later root that excludes the pin, when the first root admits it", func() {
		shipped := tstoolchain.SupportedTypescriptVersions
		tstoolchain.SupportedTypescriptVersions = []string{"7.0.2", "7.1.2"}
		DeferCleanup(func() { tstoolchain.SupportedTypescriptVersions = shipped })
		GinkgoT().Setenv("PATH", "")
		repo := GinkgoT().TempDir()
		for root, declared := range map[string]string{"a": "~7.0.2", "b": "~7.1.2"} {
			Expect(os.MkdirAll(filepath.Join(repo, root), 0o750)).To(Succeed())
			manifest := `{"name":"` + root + `","version":"1.0.0","devDependencies":{"typescript":"` + declared + `"}}`
			Expect(os.WriteFile(filepath.Join(repo, root, "package.json"), []byte(manifest), 0o600)).To(Succeed())
		}
		Expect(os.WriteFile(filepath.Join(repo, "mise.toml"), []byte("[tools]\n\"npm:typescript\" = \"7.0.2\"\n"), 0o600)).To(Succeed())
		readiness := readinessWithPrepareCompilerAction(projectreadiness.NextAction{
			Kind: projectreadiness.NextActionPrepareCompiler, Executable: true, Choices: []string{tstoolchain.OriginMiseProject},
		})
		notInstalled := func(context.Context, string) (string, bool) { return "", false }
		readiness.Checks.Compiler = tstoolchain.ResolveCompilerWith(notInstalled, repo, []string{"a", "b"})
		var transcript bytes.Buffer

		RunPrepareCompilerMiseSetup(context.Background(), repo, "HEAD", policyref.Ref{}, readiness, strings.NewReader("mise_project\nno\n"), &transcript)

		Expect(transcript.String()).To(ContainSubstring("This project declares TypeScript ~7.1.2, and Coach will analyse with TypeScript 7.0.2"))
	})
})
