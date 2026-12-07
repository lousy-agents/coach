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

const netHTTPHandlerFile = `package handlers

import (
	"net/http"

	"example.com/app/pkg/service"
)

func Handler(w http.ResponseWriter, r *http.Request) { service.LoadUser() }
`

func noSourcesRepo(handlers string) string {
	return noSourcesRepoWithPolicy(handlers, goLayerBypassPolicyConfigJSON)
}

func noSourcesRepoWithPolicy(handlers, policy string) string {
	repo := newTempGitRepo()
	commitFile(repo, "go.mod", goModuleFile)
	commitFile(repo, "pkg/service/service.go", servicePackageFile)
	commitFile(repo, "pkg/handlers/handlers.go", handlers)
	commitFile(repo, "project.json", policy)
	return repo
}

var _ = Describe("coach codesignal does not read a Go layer-bypass search that entered no route handler as searched and clean", func() {
	It("names the cause on the first screen, and neither claims the search followed calls nor says no bypass was found", func() {
		text, stderr, _ := runCoachCodesignalBaselineRaw(noSourcesRepo(frameworkContextHandlers), "--project-config", "project.json")
		screen := firstScreen(string(text))

		Expect(screen).To(ContainSubstring("project_layer_bypass_no_sources"), "stderr: %s\n%s", stderr, text)
		Expect(screen).To(ContainSubstring("func(http.ResponseWriter, *http.Request)"), "%s", text)
		Expect(screen).To(ContainSubstring("not evaluated: architecture.layer_bypass"), "the search entered nothing, so it read nothing part way: %s", text)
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

	It("gives the ruled cause text on its cause line, and fails --fail-on-incomplete-coverage with exit 3", func() {
		text, stderr, exitCode := runCoachCodesignalBaselineRaw(noSourcesRepo(frameworkContextHandlers), "--project-config", "project.json", "--fail-on-incomplete-coverage")

		Expect(firstScreen(string(text))).To(ContainSubstring("no route handler found (a function with the net/http, gin or echo handler signature); layer bypass was not searched"), "stderr: %s\n%s", stderr, text)
		Expect(exitCode).To(Equal(3), "no route handler was searched, so the search did not cover the program; stderr: %s", stderr)
	})

	DescribeTable("does not tell a reader no route handler was found when the module did not load, since one may be there",
		func(goMod string) {
			repo := newTempGitRepo()
			if goMod != "" {
				commitFile(repo, "go.mod", goMod)
			}
			commitFile(repo, "pkg/service/service.go", servicePackageFile)
			commitFile(repo, "pkg/handlers/handlers.go", netHTTPHandlerFile)
			commitFile(repo, "project.json", goLayerBypassPolicyConfigJSON)

			text, stderr, exitCode := runCoachCodesignalBaselineRaw(repo, "--project-config", "project.json", "--fail-on-incomplete-coverage")

			Expect(string(text)).NotTo(ContainSubstring("project_layer_bypass_no_sources"), "stderr: %s\n%s", stderr, text)
			Expect(string(text)).NotTo(ContainSubstring("no route handler found"), "stderr: %s\n%s", stderr, text)
			Expect(exitCode).To(Equal(3), "the module did not load, so coverage is still incomplete; stderr: %s", stderr)
		},
		Entry("no go.mod", ""),
		Entry("a go.mod that does not parse", "garbage\n"),
	)

	It("names nothing, and stays complete under --fail-on-incomplete-coverage, when the policy sets no required_layer", func() {
		text, stderr, exitCode := runCoachCodesignalBaselineRaw(noSourcesRepoWithPolicy(frameworkContextHandlers, firstScreenPolicyWithoutRequiredLayer), "--project-config", "project.json", "--fail-on-incomplete-coverage")

		Expect(string(text)).NotTo(ContainSubstring("project_layer_bypass_no_sources"), "stderr: %s\n%s", stderr, text)
		Expect(exitCode).To(Equal(0), "stderr: %s\n%s", stderr, text)
	})
})
