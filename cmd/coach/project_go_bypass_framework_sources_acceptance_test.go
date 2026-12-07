package main

import (
	"encoding/json"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const ginFrameworkGoMod = "module example.com/app\n\ngo 1.25\n\nrequire github.com/gin-gonic/gin v1.10.0\n\nreplace github.com/gin-gonic/gin => ./third_party/gin\n"

const ginDirectQueryHandlers = `package handlers

import (
	"database/sql"

	"github.com/gin-gonic/gin"
)

func List(c *gin.Context) {
	var db *sql.DB
	db.Query("SELECT 1")
}
`

var _ = Describe("coach codesignal reports a layer bypass from a gin route handler", func() {
	It("reports architecture.layer_bypass with the gin handler as its source, on complete coverage under --fail-on-incomplete-coverage", func() {
		repo := newTempGitRepo()
		commitFile(repo, "go.mod", ginFrameworkGoMod)
		commitFile(repo, "third_party/gin/go.mod", "module github.com/gin-gonic/gin\n\ngo 1.25\n")
		commitFile(repo, "third_party/gin/gin.go", "package gin\n\ntype Context struct{}\n\ntype HandlerFunc func(*Context)\n")
		commitFile(repo, "pkg/service/service.go", servicePackageFile)
		commitFile(repo, "pkg/handlers/handlers.go", ginDirectQueryHandlers)
		commitFile(repo, "project.json", goLayerBypassPolicyConfigJSON)

		stdout, stderr, exitCode := runCoachCodesignalBaselineRaw(repo, "--project-config", "project.json", "--format=json", "--fail-on-incomplete-coverage")
		Expect(exitCode).To(Equal(0), "stderr: %s\n%s", stderr, stdout)

		var report struct {
			ProjectCoverage struct {
				Complete bool `json:"complete"`
			} `json:"project_coverage"`
			ProjectChanges []struct {
				RuleID          string            `json:"rule_id"`
				MachineEvidence map[string]string `json:"machine_evidence"`
			} `json:"project_changes"`
		}
		Expect(json.Unmarshal(stdout, &report)).To(Succeed())
		Expect(report.ProjectCoverage.Complete).To(BeTrue(), "%s", stdout)
		Expect(report.ProjectChanges).To(ContainElement(And(
			HaveField("RuleID", "architecture.layer_bypass"),
			HaveField("MachineEvidence", And(HaveKeyWithValue("source", "example.com/app/pkg/handlers.List"), HaveKeyWithValue("sink", "(*database/sql.DB).Query"))),
		)), "%s", stdout)
	})

	// gin's own Logger returns a func(*gin.Context) literal. With a fork of gin under the roots it is a local function, and it
	// must not stand in for the project's handlers, which here return an error and are not gin handlers.
	It("says it found no route handler, reads incomplete and exits 3, when only gin's own code under the roots has a handler's signature", func() {
		repo := newTempGitRepo()
		commitFile(repo, "go.mod", ginFrameworkGoMod)
		commitFile(repo, "third_party/gin/go.mod", "module github.com/gin-gonic/gin\n\ngo 1.25\n")
		commitFile(repo, "third_party/gin/gin.go", "package gin\n\ntype Context struct{}\n\ntype HandlerFunc func(*Context)\n\nfunc Logger() HandlerFunc { return func(c *Context) {} }\n")
		commitFile(repo, "pkg/service/service.go", servicePackageFile)
		commitFile(repo, "pkg/handlers/handlers.go", strings.Replace(strings.Replace(ginDirectQueryHandlers, "func List(c *gin.Context) {", "func List(c *gin.Context) error {", 1), "db.Query(\"SELECT 1\")\n}", "db.Query(\"SELECT 1\")\n\treturn nil\n}", 1))
		commitFile(repo, "project.json", goLayerBypassPolicyConfigJSON)

		text, stderr, exitCode := runCoachCodesignalBaselineRaw(repo, "--project-config", "project.json", "--fail-on-incomplete-coverage")

		Expect(exitCode).To(Equal(3), "stderr: %s\n%s", stderr, text)
		Expect(firstScreen(string(text))).To(ContainSubstring("project coverage: INCOMPLETE"), "%s", text)
		Expect(firstScreen(string(text))).To(ContainSubstring("project_layer_bypass_no_sources"), "%s", text)
		Expect(string(text)).NotTo(MatchRegexp(`(?m)^No active CodeSignal findings\.$`), "no unqualified all-clear: %s", text)
	})
})
