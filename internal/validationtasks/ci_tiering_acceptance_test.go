package validationtasks

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var slowTierJobs = []string{"distro-git", "distro-git-coach", "distro-git-policy", "platform-smoke", "ts-project-backend-node26"}

func readWorkflowText(name string) string {
	GinkgoHelper()
	raw, err := os.ReadFile(filepath.Join("..", "..", ".github", "workflows", name))
	Expect(err).NotTo(HaveOccurred())
	return string(raw)
}

var _ = Describe("CI load tiering", func() {
	var ci string

	BeforeEach(func() {
		ci = readWorkflowText("ci.yml")
	})

	When("the repository merges through a merge queue", func() {
		It("runs CI for the queued merge commit, so the required check exists there", func() {
			Expect(ci).To(MatchRegexp(`(?m)^  merge_group:`),
				"a required check that never reports on merge_group blocks every queued merge")
		})
	})

	When("the slow tier is not needed before the merge queue runs it", func() {
		It("derives the tier in a plan job that defaults to running everything", func() {
			body := jobBody(ci, "plan")
			Expect(body).NotTo(BeEmpty(), "the tier decision belongs in one job so status and the leaves read the same value")
			Expect(body).To(ContainSubstring("vars.CI_MERGE_QUEUE"),
				"without the repository variable the slow tier must keep running on every pull request")
			Expect(body).To(ContainSubstring("slow=true"), "running everything is the default")
			Expect(body).To(MatchRegexp(`(?s)MERGE_QUEUE" = "?true"?.*slow=false`),
				"only an enabled merge queue may switch the slow tier off")
		})

		It("never switches the slow tier off for a main push, so an unenforced queue still leaves one full run per merge", func() {
			Expect(jobBody(ci, "plan")).NotTo(MatchRegexp(`slow=false`+"(?s).*"+`"push"|"push"(?s).*slow=false`),
				"a push to main is the only run left if the variable is set before the queue is enforced")
		})

		It("gates exactly the redundant legs on that decision", func() {
			for _, name := range slowTierJobs {
				body := jobBody(ci, name)
				Expect(body).To(MatchRegexp(`(?m)^    needs: plan\s*$`), "%s must wait for the tier decision", name)
				Expect(body).To(MatchRegexp(`(?m)^    if: needs\.plan\.outputs\.slow == 'true'\s*$`), "%s must be gated on the slow tier", name)
			}
			for _, name := range leafJobs(ci) {
				if name == "plan" || containsString(slowTierJobs, name) {
					continue
				}
				Expect(jobBody(ci, name)).NotTo(ContainSubstring("needs.plan"),
					"%s runs on every push; gating it would remove coverage the queue does not replace", name)
			}
		})

		It("lets status accept a skipped result only for those legs and only when the tier is off", func() {
			body := jobBody(ci, "status")
			Expect(needsList(body)).To(ContainElement("plan"))
			m := regexp.MustCompile(`SLOW = \{([^}]*)\}`).FindStringSubmatch(body)
			Expect(m).NotTo(BeNil(), "status must name the legs it may accept as skipped")
			var named []string
			for _, part := range strings.Split(m[1], ",") {
				if name := strings.Trim(strings.TrimSpace(part), `"'`); name != "" {
					named = append(named, name)
				}
			}
			sort.Strings(named)
			expected := append([]string(nil), slowTierJobs...)
			sort.Strings(expected)
			Expect(named).To(Equal(expected), "status's skip allowance and the gated jobs must be the same set")
			Expect(body).To(ContainSubstring(`"skipped"`))
			Expect(body).To(ContainSubstring(`"slow"`), "a skip is only legitimate when plan turned the tier off")
		})
	})

	When("a pull request pushes again before its release snapshot finishes", func() {
		It("cancels the superseded snapshot run", func() {
			release := readWorkflowText("release.yml")
			Expect(release).To(MatchRegexp(`(?s)\nconcurrency:\n\s+group: [^\n]*github\.ref[^\n]*\n\s+cancel-in-progress: \$\{\{ github\.event_name == 'pull_request' \}\}`),
				"a tag release must never be cancelled, so cancellation is limited to pull requests")
		})
	})
})

func containsString(list []string, want string) bool {
	for _, s := range list {
		if s == want {
			return true
		}
	}
	return false
}
