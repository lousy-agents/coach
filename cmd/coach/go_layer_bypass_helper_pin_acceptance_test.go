package main

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// goBoundedHelperHandlers is a Go handler whose body calls a helper in another file of the same package, and that helper
// calls database/sql directly. The Go bypass search follows the call graph across files, so this pins what Go does for
// the shape the TypeScript depth-1 bound (#1136) does not follow.
const goBoundedHelperHandlers = "package handlers\n\nimport \"net/http\"\n\nfunc Handler(w http.ResponseWriter, r *http.Request) {\n\tloadUsers()\n}\n"

const goBoundedHelperFile = "package handlers\n\nimport \"database/sql\"\n\nfunc loadUsers() {\n\tvar db *sql.DB\n\tdb.Query(\"SELECT 1\")\n}\n"

var _ = Describe("coach codesignal --project-config with the real Go project-language backend: a helper in another file (#1136)", func() {
	It("reports the bypass through the helper and exits 0 under --fail-on-incomplete-coverage (pinned Go behaviour)", func() {
		repo := newTempGitRepo()
		commitFile(repo, "go.mod", goModuleFile)
		commitFile(repo, "pkg/service/service.go", servicePackageFile)
		commitFile(repo, "pkg/handlers/handlers.go", goBoundedHelperHandlers)
		commitFile(repo, "pkg/handlers/helper.go", goBoundedHelperFile)
		commitFile(repo, "project.json", goLayerBypassPolicyConfigJSON)

		stdout, stderr, exitCode := runCoachCodesignalBaselineRaw(repo, "--project-config", "project.json", "--fail-on-incomplete-coverage", "--format=json")
		Expect(exitCode).To(Equal(0), "stderr: %s stdout: %s", stderr, stdout)

		report := decodeCoachReport(stdout)
		Expect(projectChangeRuleIDs(report.ProjectChanges)).To(HaveKey("architecture.layer_bypass"), "got %+v", report.ProjectChanges)
	})
})
