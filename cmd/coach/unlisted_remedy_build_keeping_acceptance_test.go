package main

import (
	"os/exec"
	"path/filepath"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// tscPassesIn runs the repository's own TypeScript compiler with args in repo, and asserts it exits 0.
func tscPassesIn(repo string, args ...string) {
	cmd := exec.Command("node", append([]string{filepath.Join(repo, "node_modules", "typescript", "bin", "tsc")}, args...)...)
	cmd.Dir = repo
	output, err := cmd.CombinedOutput()
	ExpectWithOffset(1, err).NotTo(HaveOccurred(), "the build must still pass: %s", output)
}

// The build-keeping rows: following the printed remedy on a committed edit leaves the scan complete and the build's own
// compile passing (#1150).
var _ = Describe("following the printed remedy on a committed tsconfig edit leaves the scan complete and the build passing (#1150)", Label("ts-project-backend"), func() {
	BeforeEach(func() {
		skipWithoutRealTypeScriptCompiler()
	})

	It("excluding the JavaScript from the build's own tsconfig.json clears the listed-JavaScript cause, and the build still compiles", func() {
		repo := newTempGitRepo()
		commitFile(repo, "package.json", tsRealCompilerPackageJSON(realTypescriptVersion()))
		commitFile(repo, "app/tsconfig.json", `{"compilerOptions":{"module":"esnext","moduleResolution":"bundler","allowJs":true,"noEmit":true},"include":["**/*"]}`+"\n")
		commitFile(repo, "app/index.ts", "export const a = 1;\n")
		commitFile(repo, "app/legacy.js", "export const legacy = 1;\n")
		installRealTypescriptCompiler(repo, true)
		commitFile(repo, "project.json", `{"schema_version":"1","roots":["app"]}`+"\n")

		Expect(decodeCoachReport(scanTypeScriptBaseline(repo)).ProjectCoverage.Complete).To(BeFalse(), "before the route, the JavaScript the app's tsconfig.json lists is not analysed")
		commitFile(repo, "app/tsconfig.json", `{"compilerOptions":{"module":"esnext","moduleResolution":"bundler","allowJs":true,"noEmit":true},"include":["**/*"],"exclude":["**/*.js"]}`+"\n")

		Expect(decodeCoachReport(scanTypeScriptBaseline(repo)).ProjectCoverage.Complete).To(BeTrue(), "excluding the JavaScript clears the listed-JavaScript cause")
		tscPassesIn(repo, "-p", filepath.Join("app", "tsconfig.json"), "--noEmit")
	})

	It("taking a file out of a referenced tsconfig.json's exclude clears the unlisted-source cause, and the build still compiles", func() {
		repo := newTempGitRepo()
		commitFile(repo, "package.json", tsRealCompilerPackageJSON(realTypescriptVersion()))
		commitFile(repo, "tsconfig.json", `{"files":[],"references":[{"path":"./tsconfig.app.json"}]}`+"\n")
		commitFile(repo, "tsconfig.app.json", `{"compilerOptions":{"module":"esnext","moduleResolution":"bundler","noEmit":true},"include":["src"],"exclude":["src/legacy"]}`+"\n")
		commitFile(repo, "src/a.ts", "export const a = 1;\n")
		commitFile(repo, "src/legacy/old.ts", "export const old = 1;\n")
		installRealTypescriptCompiler(repo, true)
		commitFile(repo, "project.json", `{"schema_version":"1","roots":["."]}`+"\n")

		before := decodeCoachReport(scanTypeScriptBaseline(repo))
		Expect(strings.Join(before.IncompleteCauses, "\n")).To(ContainSubstring("src/legacy/old.ts"), "before the route, its exclude leaves the file out")
		commitFile(repo, "tsconfig.app.json", `{"compilerOptions":{"module":"esnext","moduleResolution":"bundler","noEmit":true},"include":["src"]}`+"\n")

		Expect(decodeCoachReport(scanTypeScriptBaseline(repo)).ProjectCoverage.Complete).To(BeTrue(), "taking the file out of the exclude clears the cause")
		tscPassesIn(repo, "-p", "tsconfig.app.json", "--noEmit")
	})
})
