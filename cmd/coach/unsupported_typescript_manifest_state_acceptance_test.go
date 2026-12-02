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

	It("an unreadable installed node_modules/typescript/package.json is said to be that file, not the project's package.json", func() {
		repo := newTempGitRepo()
		commitFile(repo, "package.json", `{"name":"app","private":true}`+"\n")
		commitFile(repo, "tsconfig.json", `{"compilerOptions":{}}`+"\n")
		commitFile(repo, "src/a.ts", "export const A = 1;\n")
		commitFile(repo, coachConfigPath, `{"schema_version":"1","roots":["."]}`+"\n")
		writeWorktreeFile(repo, "node_modules/typescript/package.json", "{ not json\n")

		_, stderr, _ := newTSToolchain(false).run(repo, "--baseline", "--project-language", "typescript")

		Expect(string(stderr)).To(ContainSubstring("Coach could not read node_modules/typescript/package.json"), "the wording names the installed file: stderr: %s", stderr)
		Expect(string(stderr)).NotTo(ContainSubstring("Coach could not read this project's package.json"), "the project's package.json is readable here: stderr: %s", stderr)
	})
	It("an unreadable package.json of a nested root is said to be that file, by its path in the repository", func() {
		repo := newTempGitRepo()
		commitFile(repo, "packages/web/package.json", "{ this is not json\n")
		commitFile(repo, "packages/web/tsconfig.json", `{"compilerOptions":{}}`+"\n")
		commitFile(repo, "packages/web/src/a.ts", "export const A = 1;\n")
		commitFile(repo, coachConfigPath, `{"schema_version":"1","roots":["packages/web"]}`+"\n")

		_, stderr, _ := newTSToolchain(false).run(repo, "--baseline", "--project-language", "typescript")

		Expect(string(stderr)).To(ContainSubstring("Coach could not read packages/web/package.json"), "the wording names the file: stderr: %s", stderr)
		Expect(string(stderr)).NotTo(ContainSubstring("this project's package.json"), "stderr: %s", stderr)
	})

	It("an unreadable installed package.json of a nested root is said to be that file, by its path in the repository", func() {
		repo := newTempGitRepo()
		commitFile(repo, "packages/web/package.json", `{"name":"web","private":true}`+"\n")
		commitFile(repo, "packages/web/tsconfig.json", `{"compilerOptions":{}}`+"\n")
		commitFile(repo, "packages/web/src/a.ts", "export const A = 1;\n")
		commitFile(repo, coachConfigPath, `{"schema_version":"1","roots":["packages/web"]}`+"\n")
		writeWorktreeFile(repo, "packages/web/node_modules/typescript/package.json", "{ not json\n")

		_, stderr, _ := newTSToolchain(false).run(repo, "--baseline", "--project-language", "typescript")

		Expect(string(stderr)).To(ContainSubstring("Coach could not read packages/web/node_modules/typescript/package.json"), "the wording names the file: stderr: %s", stderr)
	})
})
