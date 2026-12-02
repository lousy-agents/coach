package main

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("coach codesignal --project-language typescript: a broken compiler install that the declared range excludes names the version it found", func() {
	var repo string

	BeforeEach(func() {
		repo = newTempGitRepo()
		commitFile(repo, "project.json", singleRootPolicyJSON)
		commitFile(repo, "package.json", `{"name":"example","version":"1.0.0","devDependencies":{"typescript":"^5.4.0"}}`+"\n")
		writeInstalledTypescriptCompilerOnly(repo, "7.0.2")
	})

	When("the installed compiler lacks its native platform package and the declared range excludes 7.0.2", func() {
		It("names the found version in the readiness wording instead of reporting that no TypeScript is installed", func() {
			path := pathWithStubNode("v24.9.9")

			doc, text := checkProjectBothFormats(repo, path, "--project-config", "project.json")

			Expect(doc.Checks.Compiler.Code).To(Equal("typescript_compiler_missing"))
			Expect(doc.Checks.Compiler.FoundVersion).To(Equal("7.0.2"))
			Expect(text).To(ContainSubstring("(installed 7.0.2, which cannot be used)"))
			Expect(text).NotTo(ContainSubstring("(no TypeScript installed)"))
		})

		It("names the same found version on the scan refusal line", func() {
			path := pathWithStubNode("v24.9.9")

			stdout, stderr, exitCode := runCoachCodesignalBaselineEnv(repo, path, "--project-config", "project.json", "--project-language", "typescript", "--format=json")

			Expect(exitCode).To(Equal(2), "stdout: %s stderr: %s", stdout, stderr)
			Expect(string(stderr)).To(ContainSubstring("(installed 7.0.2, which cannot be used)"))
			Expect(string(stderr)).NotTo(ContainSubstring("(no TypeScript installed)"))
		})
	})
})
