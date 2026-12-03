package main

import (
	"os"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const goBypassBoundLine = "layer-bypass search: follows direct calls, method calls and interface calls with a single implementation; calls through an interface with several implementations, a function value (a method value passed as a callback, or a func-typed field), reflection, or a framework that runs a registered handler are not followed"

const firstScreenPolicyWithoutRequiredLayer = `{"schema_version":"1","roots":["."],"layers":[{"name":"handlers","prefixes":["pkg/handlers"]},{"name":"service","prefixes":["pkg/service"]},{"name":"db","prefixes":["pkg/db"]}],"forbidden_imports":[{"from":"handlers","to":"db"}]}`

func lineAfter(text, prefix string) string {
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		if strings.HasPrefix(line, prefix) && i+1 < len(lines) {
			return lines[i+1]
		}
	}
	return ""
}

var _ = Describe("coach codesignal says on its first screen which calls a Go layer-bypass search follows", func() {
	DescribeTable("when a Go required_layer search ran to completion, the line under the complete coverage line names the calls it follows and the ones it does not",
		func(diff bool) {
			stdout, _ := healthyFirstScreenLab().scan(diff, os.Environ())

			Expect(lineAfter(firstScreen(string(stdout)), "project coverage: complete")).To(Equal(goBypassBoundLine), "got %s", stdout)
		},
		Entry("--baseline", false),
		Entry("--base", true),
	)

	It("names the calls the head's search follows after the base's causes, when only the base is incomplete", func() {
		lab := healthyFirstScreenLab()
		lab.baseGoMod = goModNewerThanInstalled
		scanned := lab.scanIn(true, os.Environ())
		header := firstScreen(string(scanned.stdout))

		Expect(header).To(ContainSubstring(scopedBaseHeadline(scanned.base)), "the base cannot build its call graph, which changes only layer-bypass findings (#1211)")
		Expect(strings.Index(header, goBypassBoundLine)).To(BeNumerically(">", strings.Index(header, "  cause:")), "got %s", header)
		Expect(coverageBlock(string(scanned.stdout))).NotTo(ContainSubstring(goBypassBoundLine), "the bound is not one of the base's causes")
	})

	It("says nothing about the bypass search when the policy sets no required_layer", func() {
		lab := healthyFirstScreenLab()
		lab.files[".lousy-agents/coach.json"] = firstScreenPolicyWithoutRequiredLayer
		stdout, _ := lab.scan(false, os.Environ())

		Expect(firstScreen(string(stdout))).To(ContainSubstring("project coverage: complete"))
		Expect(string(stdout)).NotTo(ContainSubstring("layer-bypass search:"))
	})

	It("says nothing about the calls the search follows when the head's search did not complete", func() {
		stdout, _ := healthyFirstScreenLab().scan(false, onlyGitOnPath())

		Expect(firstScreen(string(stdout))).To(ContainSubstring("not evaluated: architecture.layer_bypass"))
		Expect(string(stdout)).NotTo(ContainSubstring("layer-bypass search:"))
	})
})
