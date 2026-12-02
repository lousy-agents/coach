package main

import (
	"encoding/json"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const frameworkContextHandlers = `package handlers

import "database/sql"

// Context stands in for a web framework's request context; a handler written for it has no net/http signature.
type Context struct{ DB *sql.DB }

func Handler(c *Context) {
	c.DB.Query("SELECT 1")
}
`

func noSourcesRepo(handlers string) string {
	repo := newTempGitRepo()
	commitFile(repo, "go.mod", goModuleFile)
	commitFile(repo, "pkg/service/service.go", servicePackageFile)
	commitFile(repo, "pkg/handlers/handlers.go", handlers)
	commitFile(repo, "project.json", goLayerBypassPolicyConfigJSON)
	return repo
}

var _ = Describe("coach codesignal does not read a Go layer-bypass search that entered no route handler as searched and clean", func() {
	It("names the cause on the first screen, and neither claims the search followed calls nor says no bypass was found", func() {
		text, stderr, _ := runCoachCodesignalBaselineRaw(noSourcesRepo(frameworkContextHandlers), "--project-config", "project.json")
		screen := firstScreen(string(text))

		Expect(screen).To(ContainSubstring("project_layer_bypass_no_sources"), "stderr: %s\n%s", stderr, text)
		Expect(screen).To(ContainSubstring("func(http.ResponseWriter, *http.Request)"), "%s", text)
		Expect(screen).NotTo(ContainSubstring("layer-bypass search: follows"), "no call was followed: %s", text)
		Expect(screen).NotTo(ContainSubstring("project coverage: complete\n"), "%s", text)
		Expect(screen).NotTo(ContainSubstring("no direct bypass found"))
		Expect(screen).NotTo(ContainSubstring("no direct layer bypass found"))
	})

	It("carries the cause in the JSON project coverage", func() {
		stdout, stderr, _ := runCoachCodesignalBaselineRaw(noSourcesRepo(frameworkContextHandlers), "--project-config", "project.json", "--format=json")

		var report struct {
			ProjectCoverage struct {
				Diagnostics []struct {
					Code string `json:"code"`
				} `json:"diagnostics"`
			} `json:"project_coverage"`
		}
		Expect(json.Unmarshal(stdout, &report)).To(Succeed(), "stderr: %s", stderr)
		Expect(report.ProjectCoverage.Diagnostics).To(ContainElement(HaveField("Code", "project_layer_bypass_no_sources")), "%s", stdout)
	})
})
