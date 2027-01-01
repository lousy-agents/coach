package main

import (
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("A scan without a controlling terminal reports a version mismatch as the wording alone", func() {
	It("names the mismatch and the global mise pin, and does not also print the setup remediation the wording replaces", func() {
		repo := newTempGitRepo()
		commitFile(repo, "project.json", singleRootPolicyJSON)
		commitFile(repo, "package.json", `{"name":"example","version":"1.0.0","devDependencies":{"typescript":"7.0.2"}}`+"\n")
		commitFile(repo, "package-lock.json", `{"name":"example","lockfileVersion":3}`+"\n")
		commitFile(repo, "src/a.ts", "export const A = 1;\n")
		writeInstalledTypescriptUnder(repo, ".", "5.4.0")
		path := pathWithStubNodeAndPackageManager("v24.9.9", "npm", "11.4.1")

		_, stderr, exitCode := runCoachCodesignalBaselineEnv(repo, path, "--project-config", "project.json", "--project-language", "typescript")

		Expect(exitCode).To(Equal(2), "stderr: %s", stderr)
		Expect(strings.Count(string(stderr), "Coach analyses with TypeScript 7.0.2 or 7.1.2. This project declares 7.0.2 (installed 5.4.0)")).To(Equal(1), "stderr: %s", stderr)
		Expect(string(stderr)).NotTo(ContainSubstring("on a terminal:"), "the remediation the wording replaces is not printed: %s", stderr)
	})
})
