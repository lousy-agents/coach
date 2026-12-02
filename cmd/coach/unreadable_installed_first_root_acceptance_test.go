package main

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// With two roots, only the first root's installed node_modules/typescript/package.json is unreadable. The scan must still
// name that file, not the project's package.json, so the second root's readable state cannot hide the first root's.
var _ = Describe("With two roots, an unreadable installed package.json in only the first root is named as that file", Label("ts-project-backend"), func() {
	It("names the first root's installed package.json and not this project's package.json", func() {
		repo := newTempGitRepo()
		commitFile(repo, "project.json", `{"schema_version":"1","roots":["a","b"]}`+"\n")
		for _, root := range []string{"a", "b"} {
			commitFile(repo, root+"/package.json", `{"name":"`+root+`","private":true}`+"\n")
			commitFile(repo, root+"/tsconfig.json", `{"compilerOptions":{}}`+"\n")
			commitFile(repo, root+"/src/a.ts", "export const A = 1;\n")
		}
		writeWorktreeFile(repo, "a/node_modules/typescript/package.json", "{\n")

		_, stderr, exitCode := runCoachCodesignalBaselineRaw(repo, "--project-config", "project.json", "--project-language", "typescript")

		Expect(exitCode).To(Equal(2), "stderr: %s", stderr)
		Expect(string(stderr)).To(ContainSubstring("node_modules/typescript/package.json"), "the unreadable installed file is named: %s", stderr)
		Expect(string(stderr)).NotTo(ContainSubstring("this project's package.json"), "the installed file is not the project's package.json: %s", stderr)
	})
})
