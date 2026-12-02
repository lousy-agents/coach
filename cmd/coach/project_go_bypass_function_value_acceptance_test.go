package main

import (
	"encoding/json"
	"fmt"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const functionValueHandlers = `package handlers

import (
	"database/sql"
	"net/http"
)

type store struct{ db *sql.DB }

func (s store) Find(id string) { s.db.Query("SELECT 1", id) }

func run(f func(string)) { f("1") }

func Handler(w http.ResponseWriter, r *http.Request) {
	run(store{}.Find)
}
`

const functionValueFreeHandlers = `package handlers

import "net/http"

func Handler(w http.ResponseWriter, r *http.Request) {}
`

func functionValueRepo(handlers string) string {
	repo := newTempGitRepo()
	commitFile(repo, "go.mod", goModuleFile)
	commitFile(repo, "pkg/service/service.go", servicePackageFile)
	commitFile(repo, "pkg/handlers/handlers.go", handlers)
	commitFile(repo, "project.json", goLayerBypassPolicyConfigJSON)
	return repo
}

func lineOf(source, call string) int {
	GinkgoHelper()
	for i, line := range strings.Split(source, "\n") {
		if strings.Contains(line, call) {
			return i + 1
		}
	}
	Fail("the fixture has no line with " + call)
	return 0
}

var _ = Describe("coach codesignal reads a Go handler that reaches a call through a function value as a named bound (#1208)", func() {
	It("says the search is bounded, names the call it did not follow, and leaves the exit status alone under --fail-on-incomplete-coverage", func() {
		repo := functionValueRepo(functionValueHandlers)

		text, stderr, exitCode := runCoachCodesignalBaselineRaw(repo, "--project-config", "project.json", "--fail-on-incomplete-coverage")
		Expect(exitCode).To(Equal(0), "a bound never changes the exit status; stderr: %s", stderr)

		site := fmt.Sprintf("pkg/handlers/handlers.go:%d", lineOf(functionValueHandlers, `f("1")`))
		Expect(coverageBlock(firstScreen(string(text)))).To(Equal(strings.Join([]string{
			"project coverage: bounded; the project model is complete",
			"  layer bypass: 1 call through a function value that a handler reaches was not followed, so a bypass through it is not ruled out",
			"  not followed: " + site + ", in example.com/app/pkg/handlers.run, reached from example.com/app/pkg/handlers.Handler",
		}, "\n")), "got %s", text)
	})

	It("makes no layer-bypass all-clear claim on the first screen when a handler reaches a call it did not follow", func() {
		repo := functionValueRepo(functionValueHandlers)

		text, stderr, _ := runCoachCodesignalBaselineRaw(repo, "--project-config", "project.json")
		screen := firstScreen(string(text))
		Expect(screen).To(ContainSubstring("project coverage: bounded"), "stderr: %s", stderr)
		Expect(screen).NotTo(ContainSubstring("no direct bypass found"))
		Expect(screen).NotTo(ContainSubstring("no direct layer bypass found"))
	})

	It("carries the bound as a project coverage diagnostic with the call's path, on coverage that stays complete", func() {
		repo := functionValueRepo(functionValueHandlers)

		stdout, stderr, exitCode := runCoachCodesignalBaselineRaw(repo, "--project-config", "project.json", "--format=json")
		Expect(exitCode).To(Equal(0), "stderr: %s", stderr)

		var report struct {
			ProjectCoverage struct {
				Complete    bool `json:"complete"`
				Diagnostics []struct {
					Code string `json:"code"`
					Path string `json:"path"`
				} `json:"diagnostics"`
			} `json:"project_coverage"`
		}
		Expect(json.Unmarshal(stdout, &report)).To(Succeed())
		Expect(report.ProjectCoverage.Complete).To(BeTrue())
		Expect(report.ProjectCoverage.Diagnostics).To(ContainElement(And(
			HaveField("Code", "project_layer_bypass_function_value_not_followed"),
			HaveField("Path", fmt.Sprintf("pkg/handlers/handlers.go:%d", lineOf(functionValueHandlers, `f("1")`))),
		)), "%s", stdout)
	})

	It("keeps today's complete line when no handler reaches a call through a function value (the control)", func() {
		repo := functionValueRepo(functionValueFreeHandlers)

		text, stderr, _ := runCoachCodesignalBaselineRaw(repo, "--project-config", "project.json")
		Expect(coverageBlock(firstScreen(string(text)))).To(Equal("project coverage: complete"), "stderr: %s", stderr)
	})
})
