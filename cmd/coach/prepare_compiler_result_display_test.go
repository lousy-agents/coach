package main

import (
	"os"

	"github.com/lousy-agents/coach/internal/codesignalcli/tssetup"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("--prepare-compiler reports the installed TypeScript version it found escaped", func() {
	It("escapes a version the repository supplies before it reaches stderr", func() {
		stderr, err := os.CreateTemp(GinkgoT().TempDir(), "stderr")
		Expect(err).NotTo(HaveOccurred())
		defer stderr.Close()

		result := tssetup.PrepareCompilerMiseResult{Trusted: true, Succeeded: true, Version: "7.0.2\n\x1b[2Jx", Origin: "mise_project"}
		Expect(reportPrepareCompilerMiseResult(result, "HEAD", "project.json", stderr)).To(Equal(0))

		got, err := os.ReadFile(stderr.Name())
		Expect(err).NotTo(HaveOccurred())
		Expect(string(got)).NotTo(ContainSubstring("\x1b"), "a raw escape reaches stderr: %q", got)
		Expect(string(got)).To(ContainSubstring(`7.0.2\n\x1b[2Jx`), "the version is shown escaped: %q", got)
	})
})
