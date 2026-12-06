package main

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// Narrowing the policy's roots to a directory whose tsconfig.json does not list JavaScript leaves the project's build alone
// and leaves the scan complete (#1150). The cause no longer prints this route, and what it does is unchanged.
var _ = Describe("the first route for JavaScript a tsconfig.json lists leaves the build alone and the scan complete (#1150)", Label("ts-project-backend"), func() {
	BeforeEach(func() {
		skipWithoutRealTypeScriptCompiler()
	})

	It("narrowing the policy's roots to a directory without listed JavaScript clears the diagnostic and leaves the scan complete", func() {
		repo := newTempGitRepo()
		commitFile(repo, "package.json", tsRealCompilerPackageJSON(realTypescriptVersion()))
		commitFile(repo, "app/tsconfig.json", `{"compilerOptions":{"module":"esnext","moduleResolution":"bundler","allowJs":true,"noEmit":true},"include":["**/*"]}`+"\n")
		commitFile(repo, "app/index.ts", "export const a = 1;\n")
		commitFile(repo, "app/legacy.js", "export const legacy = 1;\n")
		commitFile(repo, "tools/tsconfig.json", `{"compilerOptions":{"module":"esnext","moduleResolution":"bundler","noEmit":true},"include":["**/*.ts"]}`+"\n")
		commitFile(repo, "tools/x.ts", "export const x = 1;\n")
		installRealTypescriptCompiler(repo, true)
		commitFile(repo, "project.json", `{"schema_version":"1","roots":["app"]}`+"\n")

		before := decodeCoachReport(scanTypeScriptBaseline(repo))
		Expect(before.ProjectCoverage.Complete).To(BeFalse(), "before the route, the JavaScript the app's tsconfig.json lists is not analysed")
		commitFile(repo, "project.json", `{"schema_version":"1","roots":["tools"]}`+"\n")

		Expect(decodeCoachReport(scanTypeScriptBaseline(repo)).ProjectCoverage.Complete).To(BeTrue(), "narrowing the roots clears the listed JavaScript")
	})
})
