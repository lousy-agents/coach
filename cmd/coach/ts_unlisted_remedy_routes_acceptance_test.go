package main

import (
	"os/exec"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// Each route here is the non-invasive remedy that a Coach message names for TypeScript sources no project lists (#1150).
// Following it literally keeps the project's own build passing and leaves the scan complete: the build's tsconfig.json
// is not edited, and the new tsconfig.json sits in the directory of the files it lists.
const (
	routeBuildConfig = `{"compilerOptions":{"module":"esnext","moduleResolution":"bundler","noEmit":true},"include":["src/**/*.ts"]}` + "\n"
	routeLayerPolicy = `{"schema_version":"1","roots":["."],"layers":[{"name":"tooling","prefixes":["scripts"]}]}` + "\n"
)

// buildRouteRepo commits a TypeScript project whose build tsconfig.json lists src only, with unlisted sources under
// scripts/ and test/, and the policy named by the caller.
func buildRouteRepo(policy string, extra map[string]string) string {
	repo := newTempGitRepo()
	files := map[string]string{
		".gitignore":    "node_modules/\n",
		"package.json":  tsRealCompilerPackageJSON(realTypescriptVersion()),
		"tsconfig.json": routeBuildConfig,
		"project.json":  policy,
		"src/a.ts":      "export const a = 1;\n",
		"scripts/x.ts":  "export const x = 1;\n",
	}
	for name, contents := range extra {
		files[name] = contents
	}
	commitFiles(repo, files)
	installRealTypescriptCompiler(repo, true)
	return repo
}

// buildPasses runs the project's own build, tsc -p tsconfig.json --noEmit, and asserts it exits 0.
func buildPasses(repo string) {
	cmd := exec.Command("node", filepath.Join(repo, "node_modules", "typescript", "bin", "tsc"), "-p", "tsconfig.json", "--noEmit")
	cmd.Dir = repo
	output, err := cmd.CombinedOutput()
	ExpectWithOffset(1, err).NotTo(HaveOccurred(), "the build must still pass: %s", output)
}

var _ = Describe("the non-invasive routes Coach names for TypeScript sources no project lists leave the build passing and the scan complete (#1150)", Label("ts-project-backend"), func() {
	BeforeEach(func() {
		skipWithoutRealTypeScriptCompiler()
	})

	When("the sources are a root's sources that the build's include leaves out", func() {
		It("is complete at --scope all with a tsconfig.json beside them, and the build still passes", func() {
			repo := buildRouteRepo(singleRootPolicyJSON, nil)
			Expect(decodeCoachReport(scanTypeScriptBaseline(repo, "--scope", "all")).ProjectCoverage.Complete).To(BeFalse(), "before the route, the scripts are unlisted")
			commitFile(repo, "scripts/tsconfig.json", `{"compilerOptions":{"module":"esnext","moduleResolution":"bundler","noEmit":true},"include":["x.ts"]}`+"\n")

			report := decodeCoachReport(scanTypeScriptBaseline(repo, "--scope", "all"))
			Expect(report.ProjectCoverage.Complete).To(BeTrue(), "the route makes the scripts listed: %+v", report.ProjectCoverage)
			buildPasses(repo)
		})
	})

	When("the sources are a layer's sources that the build's include leaves out", func() {
		It("is complete at --scope all with a tsconfig.json beside them, and the build still passes", func() {
			repo := buildRouteRepo(routeLayerPolicy, nil)
			commitFile(repo, "scripts/tsconfig.json", `{"compilerOptions":{"module":"esnext","moduleResolution":"bundler","noEmit":true},"include":["x.ts"]}`+"\n")

			report := decodeCoachReport(scanTypeScriptBaseline(repo, "--scope", "all"))
			Expect(report.ProjectCoverage.Complete).To(BeTrue(), "the route makes the layer's files listed: %+v", report.ProjectCoverage)
			buildPasses(repo)
		})
	})

	When("the test files are outside every tsconfig.json Coach reads", func() {
		It("is complete at --scope all with a tsconfig.json in their directory, and the build still passes", func() {
			repo := buildRouteRepo(singleRootPolicyJSON, map[string]string{"test/x.test.ts": "export const t = 1;\n"})
			commitFile(repo, "scripts/tsconfig.json", `{"compilerOptions":{"module":"esnext","moduleResolution":"bundler","noEmit":true},"include":["x.ts"]}`+"\n")
			commitFile(repo, "test/tsconfig.json", `{"compilerOptions":{"module":"esnext","moduleResolution":"bundler","noEmit":true},"include":["**/*.ts"]}`+"\n")

			report := decodeCoachReport(scanTypeScriptBaseline(repo, "--scope", "all"))
			Expect(report.ProjectCoverage.Complete).To(BeTrue(), "the route lists the test files: %+v", report.ProjectCoverage)
			buildPasses(repo)
		})
	})
})
