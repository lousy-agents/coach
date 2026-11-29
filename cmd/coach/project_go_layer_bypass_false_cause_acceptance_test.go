package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/pkg/domain"
)

const (
	layerBypassAmbiguousCode  = "project_layer_bypass_ambiguous_layer"
	layerBypassBudgetCode     = "project_layer_bypass_budget_exceeded"
	layerBypassLoadFailedCode = "project_layer_bypass_source_load_failed"
	callGraphBuildFailedCode  = "project_callgraph_build_failed"
	goModNewerThanInstalled   = "module example.com/app\n\ngo 1.99\n"
	serviceLayerPolicyAtRoot  = `{"schema_version":"1","roots":["a","b"],"layers":[{"name":"handlers","prefixes":["a/pkg/handlers"]},{"name":"service","prefixes":["%s/pkg/service"]}],"required_layer":"service"}`
)

type layerBypassCause struct {
	files                map[string]string
	environment          func() []string
	loadFailedRoots      int
	unmatchedDiagnostics int
	ambiguousDiagnostics int
}

// onlyGitOnPath is the caller's environment with a PATH that holds git and nothing else, so the go tool cannot be found.
func onlyGitOnPath() []string {
	GinkgoHelper()
	realGit, err := exec.LookPath("git")
	Expect(err).NotTo(HaveOccurred())
	directory := GinkgoT().TempDir()
	Expect(os.Symlink(realGit, filepath.Join(directory, "git"))).To(Succeed())
	return []string{"PATH=" + directory, "HOME=" + os.Getenv("HOME")}
}

func callerEnvironmentWith(setting string) func() []string {
	return func() []string { return append(os.Environ(), setting) }
}

func goLabFiles(goMod string) map[string]string {
	return map[string]string{
		"go.mod":                   goMod,
		".lousy-agents/coach.json": goLayerBypassPolicyConfigJSON,
		"pkg/handlers/handlers.go": handlerQueryingTheDatabaseDirectly,
		"pkg/service/service.go":   "package service\n\nfunc LoadUser() {}\n",
		"pkg/db/db.go":             "package db\n\nfunc Name() string { return \"db\" }\n",
	}
}

func withoutFile(files map[string]string, name string) map[string]string {
	delete(files, name)
	return files
}

func twoRootLabFiles(layerRoot string) map[string]string {
	return map[string]string{
		"a/go.mod":                      goModuleFile,
		"b/go.mod":                      goModNewerThanInstalled,
		"a/pkg/handlers/h.go":           handlerQueryingTheDatabaseDirectly,
		layerRoot + "/pkg/service/s.go": "package service\n\nfunc S() {}\n",
		".lousy-agents/coach.json":      fmt.Sprintf(serviceLayerPolicyAtRoot, layerRoot),
	}
}

func codesOf(diagnostics []domain.Diagnostic) []string {
	codes := make([]string, len(diagnostics))
	for i, diagnostic := range diagnostics {
		codes[i] = diagnostic.Code
	}
	return codes
}

func causeCounts(codes []string) map[string]int {
	counts := map[string]int{}
	for _, code := range []string{layerBypassAmbiguousCode, layerBypassBudgetCode, layerBypassLoadFailedCode, requiredLayerUnmatchedKind} {
		counts[code] = len(slices.DeleteFunc(slices.Clone(codes), func(candidate string) bool { return candidate != code }))
	}
	return counts
}

var _ = Describe("coach codesignal reports why architecture.layer_bypass is incomplete without naming causes that did not happen", func() {
	runLab := func(cause layerBypassCause, extra ...string) (stdout, stderr []byte, exitCode int, repo string) {
		GinkgoHelper()
		repo = newTempGitRepo()
		commitFiles(repo, cause.files)
		stdout, stderr, exitCode = runCoachBinary(commandPath, repo, cause.environment(), append([]string{"codesignal", "--baseline", "--project-language", "go"}, extra...)...)
		return stdout, stderr, exitCode, repo
	}

	DescribeTable("a project coverage that is incomplete for a cause outside the policy's prefixes",
		func(cause layerBypassCause) {
			stdout, stderr, exitCode, _ := runLab(cause, "--format=json")
			Expect(exitCode).To(Equal(0), "stderr: %s stdout: %s", stderr, stdout)
			report := decodeCoachReport(stdout)

			codes := codesOf(report.ProjectCoverage.Diagnostics)
			Expect(report.ProjectCoverage.Complete).To(BeFalse(), "the coverage stays incomplete")
			Expect(reportDiagnosticKinds(report)).To(ContainElement("project_layer_bypass_coverage_incomplete"))

			Expect(causeCounts(codes)).To(Equal(map[string]int{
				layerBypassAmbiguousCode:   cause.ambiguousDiagnostics,
				layerBypassBudgetCode:      0,
				layerBypassLoadFailedCode:  cause.loadFailedRoots,
				requiredLayerUnmatchedKind: cause.unmatchedDiagnostics,
			}), "no policy prefix is wrong, no budget was reached, and each failed root is reported once: %v", codes)
		},
		Entry("go is not on PATH", layerBypassCause{files: goLabFiles(goModuleFile), environment: onlyGitOnPath, loadFailedRoots: 1}),
		Entry("go is older than go.mod requires, GOTOOLCHAIN=local", layerBypassCause{files: goLabFiles(goModNewerThanInstalled), environment: callerEnvironmentWith("GOTOOLCHAIN=local"), loadFailedRoots: 1}),
		Entry("go.mod requires a newer Go and the caller allows a toolchain download", layerBypassCause{files: goLabFiles(goModNewerThanInstalled), environment: callerEnvironmentWith("GOTOOLCHAIN=auto"), loadFailedRoots: 1}),
		Entry("one root fails to load and no loaded root holds the required layer", layerBypassCause{files: twoRootLabFiles("b"), environment: os.Environ, loadFailedRoots: 1}),
		Entry("one root fails to load while a loaded root holds the required layer", layerBypassCause{files: twoRootLabFiles("a"), environment: os.Environ, loadFailedRoots: 1}),
		Entry("go is not on PATH and the required layer matches no package", layerBypassCause{
			files:       withoutFile(goLabFiles(goModuleFile), "pkg/service/service.go"),
			environment: onlyGitOnPath, loadFailedRoots: 1, unmatchedDiagnostics: 1,
		}),
		Entry("the toolchain is healthy and the required layer's only package declares no function", layerBypassCause{
			files: map[string]string{
				"go.mod":                   goModuleFile,
				".lousy-agents/coach.json": goLayerBypassPolicyConfigJSON,
				"pkg/handlers/handlers.go": handlerQueryingTheDatabaseDirectly,
				"pkg/service/types.go":     "package service\n\ntype Account struct{}\n",
			},
			environment: os.Environ, ambiguousDiagnostics: 1,
		}),
		Entry("the toolchain is healthy and the required layer matches no package", layerBypassCause{
			files: map[string]string{
				"go.mod":                   goModuleFile,
				".lousy-agents/coach.json": goLayerBypassPolicyConfigJSON,
				"pkg/handlers/handlers.go": handlerQueryingTheDatabaseDirectly,
			},
			environment: os.Environ, unmatchedDiagnostics: 1,
		}),
	)

	DescribeTable("still exits 3 under --fail-on-incomplete-coverage",
		func(cause layerBypassCause) {
			stdout, stderr, exitCode, _ := runLab(cause, "--fail-on-incomplete-coverage")

			Expect(exitCode).To(Equal(3), "stderr: %s stdout: %s", stderr, stdout)
			Expect(string(stdout)).To(ContainSubstring("project_layer_bypass_coverage_incomplete"))
		},
		Entry("go is not on PATH", layerBypassCause{files: goLabFiles(goModuleFile), environment: onlyGitOnPath}),
		Entry("go is older than go.mod requires", layerBypassCause{files: goLabFiles(goModNewerThanInstalled), environment: callerEnvironmentWith("GOTOOLCHAIN=local")}),
		Entry("one root fails to load and no loaded root holds the required layer", layerBypassCause{files: twoRootLabFiles("b"), environment: os.Environ}),
		Entry("the required layer matches no package", layerBypassCause{
			files: map[string]string{
				"go.mod":                   goModuleFile,
				".lousy-agents/coach.json": goLayerBypassPolicyConfigJSON,
				"pkg/handlers/handlers.go": handlerQueryingTheDatabaseDirectly,
			},
			environment: os.Environ,
		}),
	)

	When("go is not on PATH", func() {
		It("names the missing Go toolchain and the remedy in each load-failure diagnostic", func() {
			stdout, stderr, exitCode, _ := runLab(layerBypassCause{files: goLabFiles(goModuleFile), environment: onlyGitOnPath}, "--format=json")
			Expect(exitCode).To(Equal(0), "stderr: %s stdout: %s", stderr, stdout)

			diagnostics := decodeCoachReport(stdout).ProjectCoverage.Diagnostics
			failures := slices.DeleteFunc(slices.Clone(diagnostics), func(diagnostic domain.Diagnostic) bool {
				return diagnostic.Code != callGraphBuildFailedCode && diagnostic.Code != layerBypassLoadFailedCode
			})
			Expect(failures).NotTo(BeEmpty())
			for _, failure := range failures {
				Expect(failure.Message).To(And(ContainSubstring("Go toolchain"), ContainSubstring("PATH"), ContainSubstring("install Go or add its bin directory to PATH, then re-run")), "%s: %q", failure.Code, failure.Message)
			}
		})
	})

	When("go is older than go.mod requires", func() {
		It("names the Go the go.mod needs, the Go found and the remedy, and keeps go's own words, in each load-failure diagnostic (#934)", func() {
			stdout, stderr, exitCode, _ := runLab(layerBypassCause{files: goLabFiles(goModNewerThanInstalled), environment: callerEnvironmentWith("GOTOOLCHAIN=auto")}, "--format=json")
			Expect(exitCode).To(Equal(0), "stderr: %s stdout: %s", stderr, stdout)

			failures := slices.DeleteFunc(slices.Clone(decodeCoachReport(stdout).ProjectCoverage.Diagnostics), func(diagnostic domain.Diagnostic) bool {
				return diagnostic.Code != callGraphBuildFailedCode && diagnostic.Code != layerBypassLoadFailedCode
			})
			Expect(failures).NotTo(BeEmpty())
			for _, failure := range failures {
				Expect(failure.Message).To(And(
					ContainSubstring("go.mod requires Go 1.99 or later"),
					ContainSubstring("install Go 1.99 or later or put it first on PATH, then re-run"),
					ContainSubstring("Coach does not download a toolchain"),
					ContainSubstring("go.mod requires go >= 1.99"),
					Not(HaveSuffix("\n")),
				), "%s: %q", failure.Code, failure.Message)
			}
		})

		It("keeps go's own message in the load-failure diagnostic", func() {
			stdout, stderr, exitCode, _ := runLab(layerBypassCause{files: goLabFiles(goModNewerThanInstalled), environment: callerEnvironmentWith("GOTOOLCHAIN=local")}, "--format=json")
			Expect(exitCode).To(Equal(0), "stderr: %s stdout: %s", stderr, stdout)

			Expect(decodeCoachReport(stdout).ProjectCoverage.Diagnostics).To(ContainElement(SatisfyAll(
				HaveField("Code", layerBypassLoadFailedCode),
				HaveField("Message", ContainSubstring("go.mod requires go >= 1.99")),
			)))
		})
	})
})
