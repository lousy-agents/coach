package latency_test

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const runsTheCheck = "	return a.run(ctx, in)\n"

// overBudget waits longer than a budget's limit allows. Only the repositories of 50,000 entries have a
// tenth team or a folder of modules.
const overBudget = `	if in.Paths != nil {
		waittime.Sleep(8 * waittime.Millisecond)
	} else {
		waittime.Sleep(160 * waittime.Millisecond)
		for _, large := range []string{"services/team-10", "app/m0000"} {
			if _, err := waitfs.Stat(in.FS, large); err == nil {
				waittime.Sleep(300 * waittime.Millisecond)
			}
		}
	}
`

// slowedOverlay is the go command's file that builds noshow with a wait in Run, without a change to the source.
func slowedOverlay() string {
	GinkgoHelper()
	original, err := filepath.Abs(filepath.Join("..", "run.go"))
	Expect(err).NotTo(HaveOccurred())
	source, err := os.ReadFile(original)
	Expect(err).NotTo(HaveOccurred())
	Expect(strings.Count(string(source), runsTheCheck)).To(Equal(1))
	slow := strings.Replace(string(source), runsTheCheck, overBudget+runsTheCheck, 1)
	slow = strings.Replace(slow, "import (\n", "import (\n\twaitfs \"io/fs\"\n\twaittime \"time\"\n", 1)

	dir := GinkgoT().TempDir()
	replacement, overlay := filepath.Join(dir, "run.go"), filepath.Join(dir, "overlay.json")
	Expect(os.WriteFile(replacement, []byte(slow), 0o644)).To(Succeed())
	replaced, err := json.Marshal(map[string]any{"Replace": map[string]string{original: replacement}})
	Expect(err).NotTo(HaveOccurred())
	Expect(os.WriteFile(overlay, replaced, 0o644)).To(Succeed())
	return overlay
}

// A check that nothing can fail looks the same as one that everything passes, so each budget is shown to fail here.
var _ = Describe("a build of noshow that was made slower", Label(wallTime), func() {
	It("fails every budget that is enforced, and leaves a CPU profile of each", func() {
		if !*timeCalls {
			Skip("mise run noshow-latency times the calls")
		}
		triedSlowedBuild = true
		profiles := GinkgoT().TempDir()
		overlay := slowedOverlay()
		// The filter picks from the specs that the job itself runs. One that lost its label is missed here.
		filter := wallTime + " && " + enforced
		check := exec.Command("go", "test", "-count=1", "-v", "-overlay="+overlay, ".", "-args", "-ginkgo.no-color", "-ginkgo.label-filter="+filter, "-wall-time", "-hook-overlay="+overlay, "-profiles="+profiles)

		output, err := check.CombinedOutput()

		Expect(err).To(BeAssignableToTypeOf(&exec.ExitError{}))
		budgets := len(notTimed(budgetedCalls(), nil))
		Expect(filepath.Glob(filepath.Join(profiles, "*.pprof"))).To(HaveLen(budgets), "%s", output)
		Expect(strings.Count(string(output), "and its p95 may be ")).To(BeNumerically(">=", budgets))
	})
})
