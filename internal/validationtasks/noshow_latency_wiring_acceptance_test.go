package validationtasks

import (
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// commandOf is a task with one command, without the quotes around it.
func commandOf(task string) string {
	return strings.TrimRight(taskSteps(readRepoText("mise.toml"), task), "'\n")
}

var _ = Describe("noshow-latency wiring (#1376)", func() {
	var task, job string

	BeforeEach(func() {
		task = commandOf("noshow-latency")
		job = jobBody(readRepoText(".github/workflows/ci.yml"), "noshow-latency")
	})

	When("the task times noshow's calls", func() {
		It("runs the wall-time specs alone, for real, and fails when none runs", func() {
			Expect(task).To(ContainSubstring("go test"))
			Expect(task).To(ContainSubstring("./pkg/noshow/latency"))
			Expect(task).To(ContainSubstring("-count=1"), "a cached pass times nothing")
			Expect(task).To(ContainSubstring("-ginkgo.label-filter=wall-time"))
			Expect(task).To(ContainSubstring("-ginkgo.fail-on-empty"), "a renamed label must not leave a check that checks nothing")
			Expect(task).To(HaveSuffix(` -wall-time -profiles="$dir"`), "without the flag every wall-time spec skips, and nothing after it may turn a failure into a pass")
			Expect(task).NotTo(ContainSubstring("||"))
		})

		It("times the build that users run, not the race detector", func() {
			Expect(task).NotTo(BeEmpty())
			Expect(task).NotTo(ContainSubstring("-race"))
		})
	})

	When("the task compares head with the commit before it", func() {
		It("times both for real, on this machine and in the build that users run", func() {
			compare := commandOf("noshow-latency-compare")

			Expect(compare).To(ContainSubstring(".github/scripts/fetch-noshow-latency-base.sh . \"$base\""))
			Expect(compare).To(ContainSubstring("go test -count=1"))
			Expect(compare).To(ContainSubstring("./pkg/noshow/latency"))
			Expect(compare).To(ContainSubstring("-ginkgo.label-filter=base-comparison -ginkgo.fail-on-empty"))
			Expect(compare).To(HaveSuffix(` -base="$base" -profiles="$dir"`), "without the flag the comparison skips, and nothing after it may turn a failure into a pass")
			Expect(compare).NotTo(ContainSubstring("||"))
			Expect(compare).NotTo(ContainSubstring("COACH_NOSHOW_LATENCY_BASE"), "the task compares with the commit before, not with one that it names")
			Expect(compare).NotTo(ContainSubstring("-race"))
		})
	})

	When("CI gates on the budgets and on the comparison", func() {
		It("runs both tasks one after the other in a job of their own, so no other test shares the processors", func() {
			Expect(job).To(ContainSubstring("      - name: noshow-latency\n        run: mise run noshow-latency\n"))
			Expect(job).To(MatchRegexp(`(?m)^        run: mise run noshow-latency-compare$`))
			Expect(strings.Count(job, "mise run ")).To(Equal(2))
			Expect(job).NotTo(ContainSubstring("COACH_NOSHOW_LATENCY_BASE"), "a base that is named could be head itself")
		})

		It("compares even when a budget is broken, so one run says everything that is wrong", func() {
			Expect(job).To(MatchRegexp(`(?s)- name: noshow-latency-compare\n        if: \$\{\{ !cancelled\(\) \}\}\n`))
		})

		It("keeps the CPU profile of a call that is too slow", func() {
			Expect(job).To(MatchRegexp(`(?s)if: failure\(\)\s+uses: actions/upload-artifact@[0-9a-f]{40} `))
			Expect(job).To(ContainSubstring("NOSHOW_LATENCY_PROFILES"))
			Expect(task).To(ContainSubstring("NOSHOW_LATENCY_PROFILES"), "the task writes the profiles where the job looks for them")
		})

		It("is required by status", func() {
			Expect(needsList(jobBody(readRepoText(".github/workflows/ci.yml"), "status"))).To(ContainElement("noshow-latency"))
		})
	})
})
