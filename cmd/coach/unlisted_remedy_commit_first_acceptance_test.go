package main

import (
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// The remedy says a --baseline scan reads tsconfig.json from the committed HEAD, so an edit shows only after it is
// committed or in a --worktree scan (#1150). These rows prove both halves against the real compiler.
var _ = Describe("an uncommitted edit to a tsconfig.json shows only under --worktree, and a committed edit shows in a --baseline scan (#1150)", Label("ts-project-backend"), func() {
	BeforeEach(func() {
		skipWithoutRealTypeScriptCompiler()
	})

	const includeScripts = `{"compilerOptions":{"module":"esnext","moduleResolution":"bundler","noEmit":true},"include":["src/**/*.ts","scripts/**/*.ts"]}` + "\n"

	It("leaves a --baseline scan on the committed config, so the scripts stay unlisted until the edit is committed", func() {
		repo := buildRouteRepo(singleRootPolicyJSON, nil)
		overwriteOnDisk(repo, "tsconfig.json", includeScripts)

		stdout, _, _ := runCoachCodesignalBaselineRaw(repo, "--project-config", "project.json", "--project-language", "typescript", "--scope", "all", "--format=json")
		report := decodeCoachReport(stdout)
		Expect(report.ProjectCoverage.Complete).To(BeFalse(), "a --baseline scan reads the committed tsconfig.json, which still leaves the scripts out")
		Expect(strings.Join(report.IncompleteCauses, "\n")).To(ContainSubstring("Without --worktree, Coach reads tsconfig files from the committed HEAD"), "the remedy says why the uncommitted edit is not seen: %v", report.IncompleteCauses)
	})

	It("reads the uncommitted edit under --worktree, so the scripts are listed and the scan is complete", func() {
		repo := buildRouteRepo(singleRootPolicyJSON, nil)
		overwriteOnDisk(repo, "tsconfig.json", includeScripts)

		stdout, _, _ := runCoachCodesignalBaselineRaw(repo, "--project-config", "project.json", "--project-language", "typescript", "--scope", "all", "--format=json", "--worktree")
		Expect(decodeCoachReport(stdout).ProjectCoverage.Complete).To(BeTrue(), "--worktree reads the edited tsconfig.json: %+v", decodeCoachReport(stdout).ProjectCoverage)
	})

	It("reads the committed edit in a --baseline scan, so the scan is complete once the edit is committed", func() {
		repo := buildRouteRepo(singleRootPolicyJSON, nil)
		commitFile(repo, "tsconfig.json", includeScripts)

		stdout, _, _ := runCoachCodesignalBaselineRaw(repo, "--project-config", "project.json", "--project-language", "typescript", "--scope", "all", "--format=json")
		Expect(decodeCoachReport(stdout).ProjectCoverage.Complete).To(BeTrue(), "a committed edit is read by a --baseline scan")
	})
})
