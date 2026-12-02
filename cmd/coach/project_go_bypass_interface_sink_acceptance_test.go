package main

import (
	"encoding/json"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const interfaceSinkHandlers = "package handlers\n\nimport (\n\t\"database/sql\"\n\t\"net/http\"\n)\n\ntype querier interface {\n\tQuery(query string, args ...any) (*sql.Rows, error)\n}\n\nfunc Handler(w http.ResponseWriter, r *http.Request) {\n\tvar db *sql.DB\n\tvar q querier = db\n\tq.Query(\"SELECT 1\")\n}\n"

var _ = Describe("coach codesignal names every implementation when a Go handler reaches the sink through an interface that only pinned sinks implement", func() {
	It("reports the interface method as the sink, lists its implementations in sink_implementations, and says they are all pinned sinks", func() {
		repo := newTempGitRepo()
		commitFile(repo, "go.mod", goModuleFile)
		commitFile(repo, "pkg/service/service.go", servicePackageFile)
		commitFile(repo, "pkg/handlers/handlers.go", interfaceSinkHandlers)
		commitFile(repo, "project.json", goLayerBypassPolicyConfigJSON)

		stdout, stderr, exitCode := runCoachCodesignalBaselineRaw(repo, "--project-config", "project.json", "--format=json")
		Expect(exitCode).To(Equal(0), "stderr: %s", stderr)

		var report struct {
			ProjectChanges []struct {
				RuleID          string            `json:"rule_id"`
				Evidence        string            `json:"evidence"`
				MachineEvidence map[string]string `json:"machine_evidence"`
			} `json:"project_changes"`
		}
		Expect(json.Unmarshal(stdout, &report)).To(Succeed())
		Expect(report.ProjectChanges).To(HaveLen(1), "%s", stdout)
		change := report.ProjectChanges[0]
		Expect(change.MachineEvidence).To(HaveKeyWithValue("sink", "(example.com/app/pkg/handlers.querier).Query"))
		Expect(change.MachineEvidence).To(HaveKeyWithValue("sink_implementations", "(*database/sql.DB).Query, (*database/sql.Tx).Query"))
		Expect(change.Evidence).To(ContainSubstring("whose implementations are all pinned sinks: (*database/sql.DB).Query, (*database/sql.Tx).Query"))
	})
})
