package validationtasks

import (
	"encoding/json"
	"os"
	"os/exec"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

type leafResults map[string]string

// runStatus runs the status job's check step with the shell flags Actions gives a bash run step, and with RESULTS
// built as toJSON(needs) would be: every job status needs, its result, and plan's slow output.
func runStatus(yml string, slow string, results leafResults, extraEnv ...string) error {
	GinkgoHelper()
	_, err := exec.LookPath("python3")
	Expect(err).NotTo(HaveOccurred(), "the status step runs python3, which the runner image has")

	steps := jobSteps(workflowJob(yml, "status"))
	Expect(steps).NotTo(BeEmpty())
	judge := steps[len(steps)-1]
	Expect(mapKeys(judge)).To(ConsistOf("name", "env", "run"), "a shell key changes how the script runs")
	Expect(judge["env"]).To(Equal(map[string]any{
		"RESULTS":            "${{ toJSON(needs) }}",
		"MAC_RUNNER_MISSING": "${{ steps.mac-runner.outputs.missing }}",
	}), "the script judges whatever these hold, so RESULTS must hold every needed job's result")
	script := stringify(judge["run"])
	Expect(script).NotTo(BeEmpty())

	needs := map[string]any{}
	for _, name := range needsList(jobBody(yml, "status")) {
		result, named := results[name]
		if !named {
			result = "success"
		}
		job := map[string]any{"result": result, "outputs": map[string]any{}}
		if name == "plan" {
			job["outputs"] = map[string]any{"slow": slow}
		}
		needs[name] = job
	}
	encoded, err := json.Marshal(needs)
	Expect(err).NotTo(HaveOccurred())

	command := exec.Command("bash", "--noprofile", "--norc", "-eo", "pipefail", "-c", script)
	command.Env = append(append(os.Environ(), "RESULTS="+string(encoded)), extraEnv...)
	return command.Run()
}

var _ = Describe("the status check's script, run on the results it can receive", func() {
	var yml string

	BeforeEach(func() {
		yml = readRepoText(".github/workflows/ci.yml")
	})

	It("passes when every job it needs succeeded", func() {
		Expect(runStatus(yml, "true", leafResults{})).To(Succeed())
	})

	It("passes when plan turned the slow tier off and every slow-tier leg was skipped", func() {
		skipped := leafResults{}
		for _, leg := range slowTierJobs {
			skipped[leg] = "skipped"
		}
		Expect(runStatus(yml, "false", skipped)).To(Succeed())
	})

	It("fails when a slow-tier leg was skipped while plan left the slow tier on", func() {
		for _, leg := range slowTierJobs {
			Expect(runStatus(yml, "true", leafResults{leg: "skipped"})).NotTo(Succeed(), leg)
		}
	})

	It("fails when a leg outside the slow tier was skipped, whatever plan decided", func() {
		for _, name := range needsList(jobBody(yml, "status")) {
			if name == "plan" || containsString(slowTierJobs, name) {
				continue
			}
			Expect(runStatus(yml, "false", leafResults{name: "skipped"})).NotTo(Succeed(), name)
		}
	})

	DescribeTable("fails when any leg ends in anything but success, slow tier on or off, even one status could skip",
		func(result string) {
			for _, slow := range []string{"true", "false"} {
				for _, name := range needsList(jobBody(yml, "status")) {
					Expect(runStatus(yml, slow, leafResults{name: result})).NotTo(Succeed(), "%s %s, slow=%s", name, result, slow)
				}
			}
		},
		Entry("failure", "failure"),
		Entry("cancelled", "cancelled"),
	)
})
