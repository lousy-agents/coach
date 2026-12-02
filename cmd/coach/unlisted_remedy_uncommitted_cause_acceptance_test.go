package main

import (
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// A --baseline rescan reads the committed tsconfig files, so after the printed remedy is followed on disk the same cause
// prints again word for word. The cause says why, and names the two ways that reads the edit (#1150).
var _ = Describe("a rescan after an uncommitted tsconfig edit says the cause is unchanged because the edit is uncommitted, and what reads it (#1150)", Label("ts-project-backend"), func() {
	BeforeEach(func() {
		skipWithoutRealTypeScriptCompiler()
	})

	It("says for the root's unlisted sources that an uncommitted tsconfig edit leaves the cause unchanged, then names the commit or --worktree", func() {
		repo := buildRouteRepo(`{"schema_version":"1","roots":["."]}`+"\n", nil)

		causes := strings.Join(decodeCoachReport(scanTypeScriptBaseline(repo)).IncompleteCauses, "\n")
		Expect(causes).To(ContainSubstring("project_root_sources_unlisted"), "the fixture must have unlisted root sources: %s", causes)
		Expect(causes).To(ContainSubstring("so an uncommitted tsconfig edit leaves this cause unchanged: commit the new or edited file before you rerun, or rerun with --worktree, which reads uncommitted edits."), "%s", causes)
	})

	It("says for a tsconfig that lists JavaScript that an uncommitted tsconfig edit leaves the cause unchanged, and that with allowJs off a TypeScript file importing the JavaScript fails to compile under noImplicitAny unless a declaration file is added", func() {
		repo := newTempGitRepo()
		commitFile(repo, "package.json", tsRealCompilerPackageJSON(realTypescriptVersion()))
		commitFile(repo, "app/tsconfig.json", `{"compilerOptions":{"module":"esnext","moduleResolution":"bundler","allowJs":true,"noEmit":true},"include":["**/*"]}`+"\n")
		commitFile(repo, "app/index.ts", "export const a = 1;\n")
		commitFile(repo, "app/legacy.js", "export const legacy = 1;\n")
		installRealTypescriptCompiler(repo, true)
		commitFile(repo, "project.json", `{"schema_version":"1","roots":["app"]}`+"\n")

		causes := strings.Join(decodeCoachReport(scanTypeScriptBaseline(repo)).IncompleteCauses, "\n")
		Expect(causes).To(ContainSubstring("project_sources_listed_not_analysed"), "the fixture must list JavaScript: %s", causes)
		Expect(causes).To(ContainSubstring("so an uncommitted tsconfig edit leaves this cause unchanged: commit the change and rerun, or rerun with --worktree, which reads uncommitted edits."), "%s", causes)
		Expect(causes).To(ContainSubstring("turn allowJs off if the build does not need the JavaScript in its program, or convert the file to TypeScript"), "%s", causes)
		Expect(causes).To(ContainSubstring("with allowJs off, a TypeScript file that imports the JavaScript fails to compile under noImplicitAny unless you add a declaration file for it"), "%s", causes)
	})

	It("clears the listed-JavaScript cause on a plain rescan after the policy's roots are narrowed uncommitted, because the policy is read from disk", func() {
		repo := newTempGitRepo()
		commitFile(repo, "package.json", tsRealCompilerPackageJSON(realTypescriptVersion()))
		commitFile(repo, "app/tsconfig.json", `{"compilerOptions":{"module":"esnext","moduleResolution":"bundler","allowJs":true,"noEmit":true},"include":["**/*"]}`+"\n")
		commitFile(repo, "app/index.ts", "export const a = 1;\n")
		commitFile(repo, "app/legacy.js", "export const legacy = 1;\n")
		commitFile(repo, "tools/tsconfig.json", `{"compilerOptions":{"module":"esnext","moduleResolution":"bundler","noEmit":true},"include":["**/*.ts"]}`+"\n")
		commitFile(repo, "tools/x.ts", "export const x = 1;\n")
		installRealTypescriptCompiler(repo, true)
		commitFile(repo, "project.json", `{"schema_version":"1","roots":["app"]}`+"\n")

		Expect(decodeCoachReport(scanTypeScriptBaseline(repo)).ProjectCoverage.Complete).To(BeFalse(), "before the route, the app's tsconfig.json lists JavaScript")
		writeWorktreeFile(repo, "project.json", `{"schema_version":"1","roots":["tools"]}`+"\n")

		Expect(decodeCoachReport(scanTypeScriptBaseline(repo)).ProjectCoverage.Complete).To(BeTrue(), "the uncommitted policy edit clears the cause on a plain rescan")
	})
})
