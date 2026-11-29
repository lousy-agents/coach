package main

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("coach codesignal --project-language typescript names files, not a package, when a required layer matches nothing (#985)", Label("ts-project-backend"), func() {
	BeforeEach(func() {
		skipWithoutRealTypeScriptCompiler()
	})

	scan := func(extra ...string) (stdout, stderr []byte, exitCode int) {
		GinkgoHelper()
		repo := newTempGitRepo()
		commitTSRequiredLayerLab(repo, tsLayerBypassAmbiguousConfigJSON)
		args := append([]string{"--project-config", "project.json", "--project-language", "typescript"}, extra...)
		return runCoachCodesignalBaselineRaw(repo, args...)
	}

	It("says the layer has no file under its prefixes, keeps the diagnostic code, and still says what to do", func() {
		stdout, stderr, exitCode := scan("--format=json")
		Expect(exitCode).To(Equal(0), "stderr: %s stdout: %s", stderr, stdout)

		Expect(decodeCoachReport(stdout).Diagnostics).To(ContainElement(And(
			HaveField("Kind", requiredLayerUnmatchedKind),
			HaveField("Message", And(
				ContainSubstring(`required_layer "service"`),
				ContainSubstring("no file under its prefixes"),
				ContainSubstring("correct its prefixes in the policy, or add the layer"),
				Not(ContainSubstring("package")),
			)),
		)))
	})

	It("prints the same wording in the text report", func() {
		stdout, stderr, exitCode := scan()
		Expect(exitCode).To(Equal(0), "stderr: %s stdout: %s", stderr, stdout)

		text := string(stdout)
		Expect(text).To(ContainSubstring(requiredLayerUnmatchedKind))
		Expect(text).To(ContainSubstring(`required_layer "service" has no file under its prefixes`))
		Expect(text).NotTo(ContainSubstring("matched no package"))
	})
})
