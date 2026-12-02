package main

import (
	"encoding/json"
	"maps"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const tsExtendsDirectoryPolicy = `{"schema_version":"1","roots":["."],"layers":[{"name":"src","prefixes":["src"]}],"forbidden_imports":[]}` + "\n"

// tsExtendsDirectoryScan runs a TypeScript project scan of repo, which holds the files, and returns the project
// coverage's diagnostic codes, whether it is complete, and how long the scan took.
func tsExtendsDirectoryScan(fixture map[string]string) (codes []string, complete bool, took time.Duration) {
	GinkgoHelper()
	repo := newTempGitRepo()
	files := maps.Clone(fixture)
	files["project.json"] = tsExtendsDirectoryPolicy
	files["src/a.ts"] = "export const a = 1;\n"
	commitFiles(repo, files)
	installRealTypescriptCompiler(repo, true)

	started := time.Now()
	stdout, stderr, exitCode := runCoachCodesignalBaselineRaw(repo, "--project-config", "project.json", "--project-language", "typescript", "--no-interactive", "--format=json")
	took = time.Since(started)
	Expect(exitCode).To(BeElementOf(0, 3), "stderr: %s", stderr)
	report := decodeCoachReport(stdout)
	Expect(report.ProjectCoverage).NotTo(BeNil(), "stdout: %.400s", stdout)
	for _, diagnostic := range report.ProjectCoverage.Diagnostics {
		codes = append(codes, diagnostic.Code)
	}
	return codes, report.ProjectCoverage.Complete, took
}

func tsRootPackageJSON(extra string) string {
	manifest := map[string]any{"devDependencies": map[string]string{"typescript": realTypescriptVersion()}}
	if extra != "" {
		var fields map[string]any
		Expect(json.Unmarshal([]byte(extra), &fields)).To(Succeed())
		for name, value := range fields {
			manifest[name] = value
		}
	}
	encoded, err := json.Marshal(manifest)
	Expect(err).NotTo(HaveOccurred())
	return string(encoded)
}

// tsc resolves an extends of "." as the directory, which reads the directory's package.json tsconfig field first; a field
// that names a directory reads that directory's tsconfig.json (#1154). The collector and the sidecar have to agree with it.
var _ = Describe("coach codesignal --project-language typescript reads an extends of \".\" as TypeScript does (#1154)", Label("ts-project-backend"), func() {
	BeforeEach(skipWithoutRealTypeScriptCompiler)

	It("analyses a project whose package.json tsconfig field names a directory, and reports no cycle where tsc finds none", func() {
		codes, complete, _ := tsExtendsDirectoryScan(map[string]string{
			"package.json":      tsRootPackageJSON(`{"tsconfig":"./sub"}`),
			"tsconfig.json":     `{"extends":".","include":["src"]}`,
			"sub/tsconfig.json": `{"compilerOptions":{"strict":true}}`,
			"sub/s.ts":          "export const s = 1;\n",
		})

		Expect(codes).NotTo(ContainElement("ts_extends_cycle"))
		Expect(complete).To(BeTrue())
	})

	It("names the cycle, and returns, when the cycle runs through a package.json tsconfig field that names a directory", func() {
		codes, _, took := tsExtendsDirectoryScan(map[string]string{
			"package.json":        tsRootPackageJSON(""),
			"tsconfig.json":       `{"extends":"./d/x.json","include":["src"]}`,
			"d/package.json":      `{"tsconfig":"./sub"}`,
			"d/x.json":            `{"extends":"."}`,
			"d/sub/tsconfig.json": `{"extends":"../x.json"}`,
		})

		Expect(codes).To(ContainElement("ts_extends_cycle"))
		Expect(took).To(BeNumerically("<", 30*time.Second), "the scan ran to its sidecar timeout")
	})

	It("names the cycle, and returns, when a config extends its own parent whose field names the config's directory", func() {
		codes, _, took := tsExtendsDirectoryScan(map[string]string{
			"package.json":          tsRootPackageJSON(""),
			"tsconfig.json":         `{"files":[],"references":[{"path":"./pkg/cfg"}]}`,
			"pkg/package.json":      `{"tsconfig":"./cfg"}`,
			"pkg/cfg/tsconfig.json": `{"extends":".."}`,
		})

		Expect(codes).To(ContainElement("ts_extends_cycle"))
		Expect(took).To(BeNumerically("<", 30*time.Second), "the scan ran to its sidecar timeout")
	})
	It("analyses a project whose package.json tsconfig field resolves to the repository root, and reports no cycle where tsc finds none", func() {
		codes, complete, _ := tsExtendsDirectoryScan(map[string]string{
			"package.json":    tsRootPackageJSON(""),
			"tsconfig.json":   `{"compilerOptions":{"strict":true},"include":["src"]}`,
			"d/package.json":  `{"tsconfig":".."}`,
			"d/tsconfig.json": `{"extends":".","include":["src"]}`,
			"d/src/a.ts":      "export const a = 1;\n",
		})

		Expect(codes).NotTo(ContainElement("ts_extends_cycle"))
		Expect(complete).To(BeTrue())
	})

	It("names the cycle, and returns, when a field that resolves to the repository root closes it", func() {
		codes, _, took := tsExtendsDirectoryScan(map[string]string{
			"package.json":   tsRootPackageJSON(""),
			"tsconfig.json":  `{"extends":"./d/x.json","include":["src"]}`,
			"d/package.json": `{"tsconfig":".."}`,
			"d/x.json":       `{"extends":"."}`,
		})

		Expect(codes).To(ContainElement("ts_extends_cycle"))
		Expect(took).To(BeNumerically("<", 30*time.Second), "the scan ran to its sidecar timeout")
	})

	It("names the cycle, and returns, when a config in a top-level directory extends \".\" and the directory's field is \"..\"", func() {
		codes, _, took := tsExtendsDirectoryScan(map[string]string{
			"package.json":          tsRootPackageJSON(""),
			"tsconfig.json":         `{"extends":"./pkg/tsconfig.app.json","include":["src"]}`,
			"pkg/package.json":      `{"tsconfig":".."}`,
			"pkg/tsconfig.app.json": `{"extends":"."}`,
		})

		Expect(codes).To(ContainElement("ts_extends_cycle"))
		Expect(took).To(BeNumerically("<", 30*time.Second), "the scan ran to its sidecar timeout")
	})

})
