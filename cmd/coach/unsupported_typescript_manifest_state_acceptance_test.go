package main

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// The undeclared wording says what the repository's package.json is. It is false to say "does not declare typescript" when
// the package.json cannot be read, and when there is no package.json at all.
var _ = Describe("The unsupported TypeScript wording says what the project's package.json is", Label("ts-project-backend"), func() {
	const mise = "  mise use -g npm:typescript@7.0.2"

	It("an unreadable package.json is said to be unreadable, not to declare no TypeScript", func() {
		repo := newTempGitRepo()
		commitFile(repo, "package.json", "{ this is not json\n")
		commitFile(repo, "tsconfig.json", `{"compilerOptions":{}}`+"\n")
		commitFile(repo, "src/a.ts", "export const A = 1;\n")
		commitFile(repo, "project.json", `{"schema_version":"1","roots":["."]}`+"\n")

		_, stderr, _ := runCoachCodesignalBaselineRaw(repo, "--project-language", "typescript")
		_, text := checkProjectBothFormats(repo, pathWithStubNode("v24.9.9"))
		combined := string(stderr) + text
		Expect(combined).To(ContainSubstring("Coach could not read this project's package.json"), "stderr and readiness: %s", combined)
		Expect(combined).NotTo(ContainSubstring("does not declare typescript"), "%s", combined)
		Expect(combined).To(ContainSubstring(mise))
	})

	It("a project with no package.json says so, and does not say it declares no TypeScript", func() {
		repo := newTempGitRepo()
		commitFile(repo, "tsconfig.json", `{"compilerOptions":{}}`+"\n")
		commitFile(repo, "src/a.ts", "export const A = 1;\n")
		commitFile(repo, "project.json", `{"schema_version":"1","roots":["."]}`+"\n")

		_, stderr, _ := runCoachCodesignalBaselineRaw(repo, "--project-language", "typescript")
		_, text := checkProjectBothFormats(repo, pathWithStubNode("v24.9.9"))
		combined := string(stderr) + text
		Expect(combined).To(ContainSubstring("this project has no package.json"), "stderr and readiness: %s", combined)
		Expect(combined).NotTo(ContainSubstring("does not declare typescript"), "%s", combined)
		Expect(combined).To(ContainSubstring(mise))
	})
})
