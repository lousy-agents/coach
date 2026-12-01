package main

import (
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("the compiler-setup consent preview shows repository-controlled values escaped (#1124)", func() {
	expectNoRawEscapeOrNEL := func(stderr []byte) {
		GinkgoHelper()
		Expect(string(stderr)).NotTo(ContainSubstring("\x1b"), "a raw escape reaches the consent screen: %q", stderr)
		Expect(string(stderr)).NotTo(ContainSubstring("\u0085"), "a raw NEL reaches the consent screen: %q", stderr)
	}

	It("shows a packageManager pin with ESC and NEL escaped before the confirm prompt", func() {
		repo := newTempGitRepo()
		commitFile(repo, "project.json", singleRootPolicyJSON)
		commitFile(repo, "package.json", `{"name":"example","version":"1.0.0","packageManager":"npm@9.9.9\u001b[31mPIN\u0085Z","devDependencies":{"typescript":"7.0.2"}}`+"\n")
		commitFile(repo, "package-lock.json", `{"name":"example","lockfileVersion":3}`+"\n")
		commitFile(repo, "src/a.ts", "export const A = 1;\n")
		path := pathWithStubNodeAndPackageManager("v24.9.9", "npm", "11.4.1")

		_, stderr, _, _ := runCoachBinaryWithControllingTerminal(commandPath, repo, stubToolchainEnv(path), "project_package\nno\n",
			"codesignal", "--baseline", "--project-config", "project.json", "--project-language", "typescript")

		Expect(string(stderr)).To(ContainSubstring("Pin disclosure:"), "the consent preview is shown: %q", stderr)
		expectNoRawEscapeOrNEL(stderr)
		Expect(string(stderr)).To(ContainSubstring(`\x1b[31mPIN\u0085Z`))
	})

	It("shows a policy root directory with ESC and NEL escaped before the confirm prompt", func() {
		repo := newTempGitRepo()
		root := "pkg\x1b[31mX\u0085Y"
		commitFile(repo, "project.json", `{"schema_version":"1","roots":["pkg\u001b[31mX\u0085Y"]}`+"\n")
		commitFile(repo, filepath.Join(root, "package.json"), `{"name":"example","version":"1.0.0","devDependencies":{"typescript":"7.0.2"}}`+"\n")
		commitFile(repo, filepath.Join(root, "package-lock.json"), `{"name":"example","lockfileVersion":3}`+"\n")
		commitFile(repo, filepath.Join(root, "src", "a.ts"), "export const A = 1;\n")
		path := pathWithStubNodeAndPackageManager("v24.9.9", "npm", "11.4.1")

		_, stderr, _, _ := runCoachBinaryWithControllingTerminal(commandPath, repo, stubToolchainEnv(path), "project_package\nno\n",
			"codesignal", "--baseline", "--project-config", "project.json", "--project-language", "typescript")

		Expect(string(stderr)).To(ContainSubstring("Working directory:"), "the consent preview is shown: %q", stderr)
		expectNoRawEscapeOrNEL(stderr)
		Expect(string(stderr)).To(ContainSubstring(`pkg\x1b[31mX\u0085Y`))
	})
})
