package main

import (
	"encoding/json"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func sinkRegistryHandlers(body string) string {
	return "package handlers\n\nimport (\n\t\"context\"\n\t\"database/sql\"\n\t\"net/http\"\n)\n\nvar _ = context.Background\n\nfunc Handler(w http.ResponseWriter, r *http.Request) {\n\tctx := r.Context()\n\t_ = ctx\n\tvar db *sql.DB\n\tvar tx *sql.Tx\n\tvar conn *sql.Conn\n\t_, _, _ = db, tx, conn\n\t" + body + "\n}\n"
}

var _ = Describe("coach codesignal reports a Go handler that reads one row without the required layer (#1222)", func() {
	DescribeTable("the --baseline scan reports one layer_bypass finding whose sink is the database/sql method called, on complete coverage",
		func(body, sink string) {
			repo := newTempGitRepo()
			commitFile(repo, "go.mod", goModuleFile)
			commitFile(repo, "pkg/service/service.go", servicePackageFile)
			commitFile(repo, "pkg/handlers/handlers.go", sinkRegistryHandlers(body))
			commitFile(repo, "project.json", goLayerBypassPolicyConfigJSON)

			stdout, stderr, exitCode := runCoachCodesignalBaselineRaw(repo, "--project-config", "project.json", "--format=json", "--fail-on-incomplete-coverage")
			Expect(exitCode).To(Equal(0), "stderr: %s", stderr)

			var report struct {
				ProjectCoverage struct {
					Complete bool `json:"complete"`
				} `json:"project_coverage"`
				ProjectChanges []struct {
					RuleID           string            `json:"rule_id"`
					AlgorithmVersion string            `json:"algorithm_version"`
					MachineEvidence  map[string]string `json:"machine_evidence"`
				} `json:"project_changes"`
			}
			Expect(json.Unmarshal(stdout, &report)).To(Succeed())
			Expect(report.ProjectCoverage.Complete).To(BeTrue(), "%s", stdout)
			Expect(report.ProjectChanges).To(ConsistOf(And(
				HaveField("RuleID", "architecture.layer_bypass"),
				HaveField("MachineEvidence", HaveKeyWithValue("sink", sink)),
				HaveField("AlgorithmVersion", "go-layer-bypass-registry@4"),
			)), "the registry change moves the finding's algorithm_version, and so its id and fingerprint: %s", stdout)
		},
		Entry("db.Query, the control", `db.Query("SELECT 1")`, "(*database/sql.DB).Query"),
		Entry("db.QueryRow", `db.QueryRow("SELECT 1")`, "(*database/sql.DB).QueryRow"),
		Entry("tx.QueryRowContext", `tx.QueryRowContext(ctx, "SELECT 1")`, "(*database/sql.Tx).QueryRowContext"),
		Entry("conn.QueryRowContext", `conn.QueryRowContext(ctx, "SELECT 1")`, "(*database/sql.Conn).QueryRowContext"),
	)

	DescribeTable("a handler that prepares a statement or reads through one is not reported: Prepare and the *sql.Stmt methods are not sinks",
		func(body string) {
			repo := newTempGitRepo()
			commitFile(repo, "go.mod", goModuleFile)
			commitFile(repo, "pkg/service/service.go", servicePackageFile)
			commitFile(repo, "pkg/handlers/handlers.go", sinkRegistryHandlers(body))
			commitFile(repo, "project.json", goLayerBypassPolicyConfigJSON)

			stdout, stderr, exitCode := runCoachCodesignalBaselineRaw(repo, "--project-config", "project.json", "--format=json", "--fail-on-incomplete-coverage")
			Expect(exitCode).To(Equal(0), "stderr: %s", stderr)

			var report struct {
				ProjectCoverage struct {
					Complete bool `json:"complete"`
				} `json:"project_coverage"`
				ProjectChanges []struct {
					RuleID string `json:"rule_id"`
				} `json:"project_changes"`
			}
			Expect(json.Unmarshal(stdout, &report)).To(Succeed())
			Expect(report.ProjectCoverage.Complete).To(BeTrue(), "%s", stdout)
			Expect(report.ProjectChanges).NotTo(ContainElement(HaveField("RuleID", "architecture.layer_bypass")), "%s", stdout)
		},
		Entry("stmt.QueryRow", `var stmt *sql.Stmt; stmt.QueryRow(1)`),
		Entry("db.Prepare", `db.Prepare("SELECT 1")`),
		Entry("db.PrepareContext", `db.PrepareContext(ctx, "SELECT 1")`),
	)
})
