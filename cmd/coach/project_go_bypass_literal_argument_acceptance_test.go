package main

import (
	"encoding/json"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const onceLiteralHandlers = `package handlers

import (
	"database/sql"
	"net/http"
	"sync"
)

var once sync.Once

func Handler(w http.ResponseWriter, r *http.Request) {
	var db *sql.DB
	once.Do(func() { db.Query("SELECT 1") })
}
`

var _ = Describe("coach codesignal reports a Go handler that reaches the database in a literal it hands to sync.Once.Do (#1232)", func() {
	It("reports one layer_bypass finding through the literal, on complete coverage", func() {
		stdout, stderr, exitCode := runCoachCodesignalBaselineRaw(functionValueRepo(onceLiteralHandlers), "--project-config", "project.json", "--format=json", "--fail-on-incomplete-coverage")
		Expect(exitCode).To(Equal(0), "stderr: %s", stderr)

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
		Expect(report.ProjectChanges).To(ConsistOf(And(
			HaveField("RuleID", "architecture.layer_bypass"),
			HaveField("MachineEvidence", HaveKeyWithValue("sink", "(*database/sql.DB).Query")),
		)), "%s", stdout)
	})
})
