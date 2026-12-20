package main

import (
	"encoding/json"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func layerViolationRepo() string {
	return repoWithFiles(map[string]string{
		"go.mod":                goModuleFile,
		"pkg/db/db.go":          dbPackageFile,
		"pkg/handlers/users.go": handlersImportingDB,
		"project.json":          goLayerPolicyConfigJSON,
	})
}

func layerBypassRepo() string {
	return repoWithFiles(map[string]string{
		"go.mod":                   goModuleFile,
		"pkg/service/service.go":   servicePackageFile,
		"pkg/handlers/handlers.go": sinkRegistryHandlers(`db.Query("SELECT 1")`),
		"project.json":             goLayerBypassPolicyConfigJSON,
	})
}

func overriddenProjectRuleIDs(stdout []byte) []string {
	var report struct {
		ProjectChanges []struct {
			RuleID string `json:"rule_id"`
		} `json:"project_changes"`
	}
	Expect(json.Unmarshal(stdout, &report)).To(Succeed(), "%s", stdout)
	ids := []string{}
	for _, change := range report.ProjectChanges {
		ids = append(ids, change.RuleID)
	}
	return ids
}

func projectScanWithOverride(binary, repo, override string) (stdout, stderr []byte, exitCode int) {
	return runCoachBinary(binary, repo, environmentWithOverride(override), "codesignal", "--baseline", "--project-config", "project.json", "--format=json", "--fail-on-incomplete-coverage")
}

var _ = Describe("The eval override can disable the project-policy layer rules (#1044)", Ordered, func() {
	var overrideCoach string

	BeforeAll(func() {
		overrideCoach = buildCoachWithTags(evalOverrideBuildTag)
	})

	DescribeTable("a rule the override disables is not reported, while the same scan without the override reports it",
		func(newRepo func() string, ruleID string) {
			repo := newRepo()

			controlStdout, controlStderr, controlExit := projectScanWithOverride(overrideCoach, repo, "")
			Expect(controlExit).To(Equal(0), "stderr: %s", controlStderr)
			Expect(overriddenProjectRuleIDs(controlStdout)).To(ContainElement(ruleID), "the control scan must report the rule: %s", controlStdout)

			stdout, stderr, exitCode := projectScanWithOverride(overrideCoach, repo, `{"disable":["`+ruleID+`"]}`)

			Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
			Expect(overriddenProjectRuleIDs(stdout)).NotTo(ContainElement(ruleID), "%s", stdout)
			Expect(bannerLines(stderr)).To(HaveLen(1))
		},
		Entry("architecture.layer_violation", layerViolationRepo, "architecture.layer_violation"),
		Entry("architecture.layer_bypass", layerBypassRepo, "architecture.layer_bypass"),
	)

	DescribeTable("disabling one layer rule leaves the other reported",
		func(newRepo func() string, disabled, kept string) {
			stdout, stderr, exitCode := projectScanWithOverride(overrideCoach, newRepo(), `{"disable":["`+disabled+`"]}`)

			Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
			Expect(overriddenProjectRuleIDs(stdout)).To(ContainElement(kept), "%s", stdout)
		},
		Entry("disabling layer_violation keeps layer_bypass", layerBypassRepo, "architecture.layer_violation", "architecture.layer_bypass"),
		Entry("disabling layer_bypass keeps layer_violation", layerViolationRepo, "architecture.layer_bypass", "architecture.layer_violation"),
	)

	It("still refuses a rule id that is not in the surface", func() {
		_, stderr, exitCode := projectScanWithOverride(overrideCoach, layerBypassRepo(), `{"disable":["architecture.layer_bypas"]}`)

		Expect(exitCode).To(Equal(2))
		Expect(string(stderr)).To(ContainSubstring("is not a rule the override can disable"))
	})

	It("does not let the release build be changed by the same override", func() {
		repo := layerBypassRepo()
		unsetStdout, _, unsetExit := projectScanWithOverride(commandPath, repo, "")
		setStdout, setStderr, setExit := projectScanWithOverride(commandPath, repo, `{"disable":["architecture.layer_bypass"]}`)

		Expect(setExit).To(Equal(unsetExit))
		Expect(string(setStdout)).To(Equal(string(unsetStdout)))
		Expect(bannerLines(setStderr)).To(BeEmpty())
	})
})
