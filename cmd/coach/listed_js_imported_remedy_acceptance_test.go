package main

import (
	"os/exec"
	"path/filepath"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// importedJSRepo commits a TypeScript project whose app/tsconfig.json lists its JavaScript with allowJs on, and whose
// app/index.ts imports ./legacy.js, so the JavaScript is in the program. The sibling tools/ project lists TypeScript only.
func importedJSRepo() string {
	repo := newTempGitRepo()
	commitFile(repo, "package.json", tsRealCompilerPackageJSON(realTypescriptVersion()))
	commitFile(repo, "app/tsconfig.json", `{"compilerOptions":{"module":"esnext","moduleResolution":"bundler","allowJs":true,"noEmit":true,"strict":true},"include":["**/*"]}`+"\n")
	commitFile(repo, "app/index.ts", "import { legacy } from \"./legacy.js\";\nexport const a: number = legacy;\n")
	commitFile(repo, "app/legacy.js", "export const legacy = 1;\n")
	commitFile(repo, "tools/tsconfig.json", `{"compilerOptions":{"module":"esnext","moduleResolution":"bundler","noEmit":true},"include":["**/*.ts"]}`+"\n")
	commitFile(repo, "tools/x.ts", "export const x = 1;\n")
	installRealTypescriptCompiler(repo, true)
	commitFile(repo, "project.json", `{"schema_version":"1","roots":["app"]}`+"\n")
	return repo
}

// tscListFiles returns the files the repository's compiler lists for config, whatever its exit status: an allowJs-off
// build can exit non-zero while its program is still the one listed.
func tscListFiles(repo, config string) []string {
	cmd := exec.Command("node", filepath.Join(repo, "node_modules", "typescript", "bin", "tsc"), "--listFilesOnly", "-p", config)
	cmd.Dir = repo
	output, _ := cmd.CombinedOutput()
	return strings.Split(strings.TrimSpace(string(output)), "\n")
}

func listsFile(files []string, rel string) bool {
	for _, file := range files {
		if strings.HasSuffix(filepath.ToSlash(file), "/"+rel) {
			return true
		}
	}
	return false
}

// The printed remedy for a JavaScript file that something imports offers only routes that take the file out of the program,
// and each route, followed literally and committed, leaves the scan's claim true of the program it reads (#1180).
var _ = Describe("the printed remedy for JavaScript that a TypeScript file imports offers only the routes that take the file out, and each one holds (#1180)", Label("ts-project-backend"), func() {
	BeforeEach(func() {
		skipWithoutRealTypeScriptCompiler()
	})

	It("names no include-only or exclude-JavaScript route, and offers allowJs off or conversion with the build warning", func() {
		repo := importedJSRepo()

		causes := strings.Join(decodeCoachReport(scanTypeScriptBaseline(repo)).IncompleteCauses, "\n")
		Expect(causes).To(ContainSubstring("project_sources_listed_not_analysed"), "the fixture must list JavaScript: %s", causes)
		Expect(causes).NotTo(ContainSubstring("an include of the TypeScript files"), "an include-only route leaves the imported file in the program: %s", causes)
		Expect(causes).NotTo(ContainSubstring("an exclude of the JavaScript ones"), "an exclude leaves an imported file in the program: %s", causes)
		Expect(causes).To(ContainSubstring("turn allowJs off if the build does not need the JavaScript in its program, or convert the file to TypeScript"), "%s", causes)
		Expect(causes).To(ContainSubstring("with allowJs off, a TypeScript file that imports the JavaScript fails to compile under noImplicitAny unless you add a declaration file for it"), "%s", causes)
	})

	It("narrowing the policy's roots to a directory without the JavaScript clears the cause, and the program the scan reads has no app/legacy.js", func() {
		repo := importedJSRepo()
		Expect(decodeCoachReport(scanTypeScriptBaseline(repo)).ProjectCoverage.Complete).To(BeFalse(), "before the route, app lists the JavaScript")

		commitFile(repo, "project.json", `{"schema_version":"1","roots":["tools"]}`+"\n")

		Expect(decodeCoachReport(scanTypeScriptBaseline(repo)).ProjectCoverage.Complete).To(BeTrue(), "narrowing the roots clears the cause")
		Expect(listsFile(tscListFiles(repo, "tools/tsconfig.json"), "app/legacy.js")).To(BeFalse(), "the program the scan reads does not contain the JavaScript")
	})

	It("turning allowJs off clears the cause, takes the JavaScript out of the program, and the build then fails with TS7016 as printed", func() {
		repo := importedJSRepo()
		Expect(decodeCoachReport(scanTypeScriptBaseline(repo)).ProjectCoverage.Complete).To(BeFalse(), "before the route, app lists the JavaScript")

		commitFile(repo, "app/tsconfig.json", `{"compilerOptions":{"module":"esnext","moduleResolution":"bundler","allowJs":false,"noEmit":true,"strict":true},"include":["**/*"]}`+"\n")

		Expect(decodeCoachReport(scanTypeScriptBaseline(repo)).ProjectCoverage.Complete).To(BeTrue(), "allowJs off clears the cause")
		Expect(listsFile(tscListFiles(repo, "app/tsconfig.json"), "app/legacy.js")).To(BeFalse(), "with allowJs off the JavaScript is not in the program")
		cmd := exec.Command("node", filepath.Join(repo, "node_modules", "typescript", "bin", "tsc"), "-p", filepath.Join("app", "tsconfig.json"), "--noEmit")
		cmd.Dir = repo
		output, err := cmd.CombinedOutput()
		Expect(err).To(HaveOccurred(), "the import of the JavaScript no longer resolves, so the build fails")
		Expect(string(output)).To(ContainSubstring("TS7016"), "the printed warning names the compile failure: %s", output)
	})

	It("converting the JavaScript to TypeScript clears the cause, and the program lists the .ts file and no app/legacy.js", func() {
		repo := importedJSRepo()
		Expect(decodeCoachReport(scanTypeScriptBaseline(repo)).ProjectCoverage.Complete).To(BeFalse(), "before the route, app lists the JavaScript")

		removeCmd := exec.Command("git", "rm", "-q", "app/legacy.js")
		removeCmd.Dir = repo
		Expect(removeCmd.Run()).To(Succeed())
		commitFile(repo, "app/legacy.ts", "export const legacy: number = 1;\n")

		Expect(decodeCoachReport(scanTypeScriptBaseline(repo)).ProjectCoverage.Complete).To(BeTrue(), "converting the file clears the cause")
		files := tscListFiles(repo, "app/tsconfig.json")
		Expect(listsFile(files, "app/legacy.ts")).To(BeTrue(), "the converted file is in the program")
		Expect(listsFile(files, "app/legacy.js")).To(BeFalse(), "no JavaScript remains in the program")
	})
})
