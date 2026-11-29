package main

import (
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// The #936 repro: a minimal Go repository with required_layer "service" and
// go off PATH, read through the text report with --top 10. Expected values
// come from #936: no ambiguous-layer or budget cause, one load failure for the
// one module root, incomplete coverage, and a remedy that names the toolchain.
var _ = Describe("coach codesignal's text report when go is off PATH (#936)", func() {
	It("reports one toolchain failure with its remedy, no ambiguous-layer or budget cause, and incomplete coverage on the first screen", func() {
		repo := newTempGitRepo()
		commitFiles(repo, map[string]string{
			"go.mod":                   goModuleFile,
			".lousy-agents/coach.json": goLayerBypassPolicyConfigJSON,
			"pkg/handlers/handlers.go": handlerQueryingTheDatabaseDirectly,
			"pkg/service/types.go":     "package service\n\ntype Account struct{}\n",
		})

		stdout, stderr, exitCode := runCoachBinary(commandPath, repo, onlyGitOnPath(), "codesignal", "--baseline", "--top", "10")

		Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
		text := string(stdout)
		Expect(strings.Count(text, layerBypassAmbiguousCode)).To(BeZero(), "no policy prefix is wrong: %s", text)
		Expect(strings.Count(text, layerBypassBudgetCode)).To(BeZero(), "no budget was reached: %s", text)
		Expect(strings.Count(text, "project diagnostic: "+layerBypassLoadFailedCode)).To(Equal(1), "one module root fails once in the diagnostic list: %s", text)
		Expect(strings.Count(text, "project diagnostic: project_callgraph_build_failed")).To(Equal(1), "%s", text)
		Expect(text).To(ContainSubstring("the Go toolchain was not found on PATH: install Go or add its bin directory to PATH, then re-run"))
		Expect(text).To(ContainSubstring("project coverage: INCOMPLETE"), "the first screen says project coverage is incomplete: %s", text)
	})
})
