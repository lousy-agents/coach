package validationtasks

import (
	"slices"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const gateJobName = "verify-release-commit"

var _ = Describe("the release commit gate script (#1397)", func() {
	var fixture *gateFixture

	BeforeEach(func() {
		fixture = newGateFixture()
	})

	When("the tagged commit is on main and a ci.yml run passed on it (AC-1)", func() {
		BeforeEach(func() {
			fixture.tagAndCheckout(fixture.mainSHA, true)
			fixture.runs = []ciRun{qualifyingRun(11, fixture.mainSHA)}
			fixture.jobs[11] = passingStatus()
		})

		It("passes, names the run, and hands the verified commit to the release job", func() {
			result := fixture.run("refs/tags/" + gateTag)

			Expect(result.err).NotTo(HaveOccurred(), "gate output:\n%s", result.output)
			Expect(result.output).To(ContainSubstring(fixture.mainSHA))
			Expect(result.output).To(ContainSubstring("/actions/runs/11"))
			Expect(result.written).To(Equal("sha=" + fixture.mainSHA + "\n"))
		})

		It("asks GitHub only for that commit's ci.yml runs and for the latest attempt's jobs", func() {
			result := fixture.run("refs/tags/" + gateTag)

			Expect(result.err).NotTo(HaveOccurred(), "gate output:\n%s", result.output)
			Expect(result.ghCalls).To(HaveLen(2))
			Expect(result.ghCalls[0]).To(ContainSubstring("repos/" + gateRepository + "/actions/workflows/ci.yml/runs?"))
			Expect(result.ghCalls[0]).To(ContainSubstring("head_sha=" + fixture.mainSHA))
			Expect(result.ghCalls[1]).To(ContainSubstring("repos/" + gateRepository + "/actions/runs/11/jobs?"))
			Expect(result.ghCalls[1]).To(ContainSubstring("filter=latest"))
		})

		It("passes for a lightweight tag too", func() {
			gitIn(fixture.clone, "tag", "-d", gateTag)
			fixture.tagAndCheckout(fixture.mainSHA, false)

			result := fixture.run("refs/tags/" + gateTag)

			Expect(result.err).NotTo(HaveOccurred(), "gate output:\n%s", result.output)
		})

		It("passes when the release job re-checks the commit the gate job verified (AC-5)", func() {
			fixture.extraEnv = []string{"VERIFIED_SHA=" + fixture.mainSHA}

			result := fixture.run("refs/tags/" + gateTag)

			Expect(result.err).NotTo(HaveOccurred(), "gate output:\n%s", result.output)
		})

		It("fails when the tag now resolves to a different commit than the one verified (AC-5)", func() {
			fixture.extraEnv = []string{"VERIFIED_SHA=" + fixture.sideSHA}

			result := fixture.run("refs/tags/" + gateTag)

			Expect(result.err).To(HaveOccurred())
			Expect(result.output).To(ContainSubstring(fixture.sideSHA))
			Expect(result.written).To(BeEmpty())
		})

		It("fails when the release job was handed an empty verdict (AC-5)", func() {
			fixture.extraEnv = []string{"VERIFIED_SHA="}

			result := fixture.run("refs/tags/" + gateTag)

			Expect(result.err).To(HaveOccurred())
			Expect(result.output).To(ContainSubstring("VERIFIED_SHA"))
			Expect(result.ghCalls).To(BeEmpty())
		})

		It("fails when the checkout is not the tagged commit", func() {
			gitIn(fixture.clone, "checkout", "--quiet", "--detach", "origin/side")

			result := fixture.run("refs/tags/" + gateTag)

			Expect(result.err).To(HaveOccurred())
			Expect(result.output).To(ContainSubstring("HEAD"))
			Expect(result.ghCalls).To(BeEmpty())
		})

		It("fails when the ref is not a tag", func() {
			result := fixture.run("refs/heads/main")

			Expect(result.err).To(HaveOccurred())
			Expect(result.output).To(ContainSubstring("expected a refs/tags/ ref"))
			Expect(result.ghCalls).To(BeEmpty())
		})

		It("fails when the tag does not exist", func() {
			result := fixture.run("refs/tags/v0.0.0-missing")

			Expect(result.err).To(HaveOccurred())
			Expect(result.output).To(ContainSubstring("does not resolve to a commit"))
			Expect(result.ghCalls).To(BeEmpty())
		})
	})

	When("the tagged commit never reached main (AC-2)", func() {
		BeforeEach(func() {
			fixture.tagAndCheckout(fixture.sideSHA, true)
			fixture.runs = []ciRun{qualifyingRun(12, fixture.sideSHA)}
			fixture.jobs[12] = passingStatus()
		})

		It("fails, names the commit, and does not consult CI at all", func() {
			result := fixture.run("refs/tags/" + gateTag)

			Expect(result.err).To(HaveOccurred())
			Expect(result.output).To(ContainSubstring(fixture.sideSHA))
			Expect(result.output).To(ContainSubstring("main"))
			Expect(result.ghCalls).To(BeEmpty())
			Expect(result.written).To(BeEmpty())
		})
	})

	When("the tagged commit is on main but not behind its tip", func() {
		It("passes for an older main commit that has its own passing run", func() {
			seed := fixture.clone
			gitIn(seed, "switch", "--quiet", "main")
			commitFile(seed, "later.txt", "later main commit\n")
			gitIn(seed, "push", "--quiet", "origin", "main")
			fixture.tagAndCheckout(fixture.mainSHA, true)
			fixture.runs = []ciRun{qualifyingRun(13, fixture.mainSHA)}
			fixture.jobs[13] = passingStatus()

			result := fixture.run("refs/tags/" + gateTag)

			Expect(result.err).NotTo(HaveOccurred(), "gate output:\n%s", result.output)
		})
	})

	When("the tagged commit is on main (AC-3, AC-7)", func() {
		BeforeEach(func() {
			fixture.tagAndCheckout(fixture.mainSHA, true)
		})

		It("fails when ci.yml has no run for the commit", func() {
			result := fixture.run("refs/tags/" + gateTag)

			Expect(result.err).To(HaveOccurred())
			Expect(result.output).To(ContainSubstring("no ci.yml run"))
			Expect(result.written).To(BeEmpty())
		})

		DescribeTable("one clause of a qualifying run decides the verdict",
			func(mutate func(run ciRun, sha string) ciRun, status []gateJob, passes bool) {
				fixture.runs = []ciRun{mutate(qualifyingRun(21, fixture.mainSHA), fixture.mainSHA)}
				fixture.jobs[21] = status

				result := fixture.run("refs/tags/" + gateTag)

				if passes {
					Expect(result.err).NotTo(HaveOccurred(), "gate output:\n%s", result.output)
					return
				}
				Expect(result.err).To(HaveOccurred(), "gate output:\n%s", result.output)
				Expect(result.output).To(ContainSubstring("/actions/runs/21"), "the refusal lists the runs it saw")
				Expect(result.written).To(BeEmpty())
			},
			Entry("a push run on main passes",
				func(r ciRun, _ string) ciRun { return r }, passingStatus(), true),
			Entry("a merge-queue run for main passes",
				func(r ciRun, sha string) ciRun {
					return r.with("event", "merge_group").with("head_branch", "gh-readonly-queue/main/pr-7-"+sha)
				}, passingStatus(), true),
			Entry("a run for another commit fails",
				func(r ciRun, _ string) ciRun { return r.with("head_sha", strings.Repeat("0", 40)) }, passingStatus(), false),
			Entry("a run of another workflow file fails",
				func(r ciRun, _ string) ciRun { return r.with("path", ".github/workflows/release.yml") }, passingStatus(), false),
			Entry("a run still in progress fails",
				func(r ciRun, _ string) ciRun { return r.with("status", "in_progress") }, passingStatus(), false),
			Entry("a failed run fails",
				func(r ciRun, _ string) ciRun { return r.with("conclusion", "failure") }, passingStatus(), false),
			Entry("a cancelled run fails",
				func(r ciRun, _ string) ciRun { return r.with("conclusion", "cancelled") }, passingStatus(), false),
			Entry("a pull_request run fails, because it tested a merge commit",
				func(r ciRun, _ string) ciRun { return r.with("event", "pull_request") }, passingStatus(), false),
			Entry("a workflow_dispatch run fails",
				func(r ciRun, _ string) ciRun { return r.with("event", "workflow_dispatch") }, passingStatus(), false),
			Entry("a push run on another branch fails",
				func(r ciRun, _ string) ciRun { return r.with("head_branch", "release-prep") }, passingStatus(), false),
			Entry("a merge-queue run for another base branch fails",
				func(r ciRun, sha string) ciRun {
					return r.with("event", "merge_group").with("head_branch", "gh-readonly-queue/develop/pr-7-"+sha)
				}, passingStatus(), false),
			Entry("a non-queue run on a merge-queue branch fails",
				func(r ciRun, sha string) ciRun {
					return r.with("event", "workflow_dispatch").with("head_branch", "gh-readonly-queue/main/pr-7-"+sha)
				}, passingStatus(), false),
			Entry("a run from a fork fails",
				func(r ciRun, _ string) ciRun {
					return r.with("head_repository", map[string]any{"full_name": "someone/coach"})
				}, passingStatus(), false),
			Entry("a run whose status job failed fails",
				func(r ciRun, _ string) ciRun { return r },
				[]gateJob{{Name: "verify", Conclusion: "success"}, {Name: "status", Conclusion: "failure"}}, false),
			Entry("a run whose status job was skipped fails",
				func(r ciRun, _ string) ciRun { return r },
				[]gateJob{{Name: "verify", Conclusion: "success"}, {Name: "status", Conclusion: "skipped"}}, false),
			Entry("a run with no status job fails",
				func(r ciRun, _ string) ciRun { return r },
				[]gateJob{{Name: "verify", Conclusion: "success"}}, false),
			Entry("a run that skipped a job on purpose passes",
				func(r ciRun, _ string) ciRun { return r },
				append(passingStatus(), gateJob{Name: "platform-smoke", Conclusion: "skipped"}), true),
			Entry("a run whose status let a job without a Mac through fails, even if GitHub calls the run a success",
				func(r ciRun, _ string) ciRun { return r },
				append(passingStatus(), gateJob{Name: macInstallJob, Conclusion: "cancelled"}), false),
		)

		DescribeTable("names the job that never got a Mac, so that the user knows what to re-run, whatever GitHub calls the run",
			func(conclusion, status string) {
				fixture.runs = []ciRun{qualifyingRun(22, fixture.mainSHA).with("conclusion", conclusion)}
				fixture.jobs[22] = []gateJob{{Name: "verify", Conclusion: "success"}, {Name: macInstallJob, Conclusion: "cancelled"}, {Name: "status", Conclusion: status}}

				result := fixture.run("refs/tags/" + gateTag)

				Expect(result.err).To(HaveOccurred())
				Expect(result.output).To(HaveSuffix("its status job concluded " + status + ", and not every other job passed: " + macInstallJob + " concluded cancelled\n"))
			},
			Entry("a success", "success", "success"),
			Entry("a failure", "failure", "success"),
			Entry("cancelled", "cancelled", "success"),
			Entry("a failure, because status failed too", "failure", "failure"),
		)

		It("passes on a run that qualifies without reading the jobs of one that failed", func() {
			fixture.runs = []ciRun{qualifyingRun(23, fixture.mainSHA).with("conclusion", "failure"), qualifyingRun(24, fixture.mainSHA)}
			fixture.jobs[24] = passingStatus()

			result := fixture.run("refs/tags/" + gateTag)

			Expect(result.err).NotTo(HaveOccurred(), "gate output:\n%s", result.output)
		})

		It("still lists the runs it saw when it can't read the jobs of one that failed", func() {
			fixture.runs = []ciRun{qualifyingRun(25, fixture.mainSHA).with("conclusion", "failure")}

			result := fixture.run("refs/tags/" + gateTag)

			Expect(result.err).To(HaveOccurred())
			Expect(result.output).To(ContainSubstring("/actions/runs/25 event=push"))
			Expect(result.output).To(ContainSubstring("/actions/runs/25: its jobs could not be listed"))
		})

		It("passes when a later run qualifies after an earlier one did not", func() {
			fixture.runs = []ciRun{
				qualifyingRun(31, fixture.mainSHA).with("conclusion", "cancelled"),
				qualifyingRun(32, fixture.mainSHA),
			}
			fixture.jobs[31] = passingStatus()
			fixture.jobs[32] = passingStatus()

			result := fixture.run("refs/tags/" + gateTag)

			Expect(result.err).NotTo(HaveOccurred(), "gate output:\n%s", result.output)
			Expect(result.output).To(ContainSubstring("/actions/runs/32"))
		})
	})

	When("GitHub cannot answer (AC-4)", func() {
		BeforeEach(func() {
			fixture.tagAndCheckout(fixture.mainSHA, true)
			fixture.runs = []ciRun{qualifyingRun(41, fixture.mainSHA)}
		})

		It("fails when the runs listing errors", func() {
			fixture.ghFails = true

			result := fixture.run("refs/tags/" + gateTag)

			Expect(result.err).To(HaveOccurred())
			Expect(result.output).To(ContainSubstring("could not list ci.yml runs"))
			Expect(result.written).To(BeEmpty())
		})

		It("fails when the jobs listing errors", func() {
			result := fixture.run("refs/tags/" + gateTag)

			Expect(result.err).To(HaveOccurred())
			Expect(result.output).To(ContainSubstring("could not list the jobs of ci.yml run 41"))
			Expect(result.written).To(BeEmpty())
		})
	})

	When("the origin cannot be fetched (AC-4)", func() {
		It("fails rather than trusting a stale main", func() {
			fixture.tagAndCheckout(fixture.mainSHA, true)
			fixture.runs = []ciRun{qualifyingRun(51, fixture.mainSHA)}
			fixture.jobs[51] = passingStatus()
			gitIn(fixture.clone, "remote", "set-url", "origin", fixture.root+"/missing.git")

			result := fixture.run("refs/tags/" + gateTag)

			Expect(result.err).To(HaveOccurred())
			Expect(result.output).To(ContainSubstring("could not fetch main"))
			Expect(result.ghCalls).To(BeEmpty())
		})
	})
})

var _ = Describe("the release workflow runs the commit gate before publishing (#1397, AC-5, AC-6)", func() {
	var release workflowDocument

	BeforeEach(func() {
		release = workflowNamed("release.yml")
	})

	It("adds a read-only gate job under the release job's condition", func() {
		gate, found := release.parsed.Jobs[gateJobName]
		Expect(found).To(BeTrue(), "release.yml must define the %s job", gateJobName)

		Expect(gate.If).To(Equal(release.parsed.Jobs["release"].If))
		Expect(gate.Permissions).To(Equal(map[string]string{"contents": "read", "actions": "read"}))
		Expect(gate.Environment).To(BeNil(), "the gate needs no release environment or its secrets")
		Expect(gate.ContinueOnError).To(BeNil())
		Expect(gate.Outputs).To(HaveKeyWithValue("sha", "${{ steps.verify.outputs.sha }}"))
	})

	It("checks out full history, pinned, and runs the gate on the pushed tag with nothing able to skip it", func() {
		steps := release.parsed.Jobs[gateJobName].Steps
		checkout := stepsUsing(steps, "actions/checkout")
		verify := stepRunning(steps, releaseCommitGateScript)

		Expect(checkout).To(HaveLen(1))
		Expect(checkout[0].Uses).To(MatchRegexp(pinnedToCommit.String()))
		Expect(checkout[0].With["fetch-depth"]).To(Equal(0))
		Expect(verify).To(BeNumerically(">=", 0))
		Expect(steps[verify].ID).To(Equal("verify"))
		Expect(steps[verify].Run).To(ContainSubstring(`"$GITHUB_REF"`))
		Expect(steps[verify].Env).To(HaveKeyWithValue("GH_TOKEN", "${{ github.token }}"))
		for _, step := range steps {
			Expect(step.If).To(BeEmpty(), "step %q has a condition", step.Name)
			Expect(step.ContinueOnError).To(BeNil(), "step %q continues on error", step.Name)
		}
	})

	It("makes the release job wait for the gate and re-check the verified commit right after checkout", func() {
		job := release.parsed.Jobs["release"]
		steps := job.Steps
		verify := stepRunning(steps, releaseCommitGateScript)

		Expect(job.Needs.Value).To(Equal(gateJobName))
		Expect(job.Permissions).To(HaveKeyWithValue("actions", "read"))
		Expect(verify).To(Equal(1), "the re-check is the step right after checkout")
		Expect(steps[0].Uses).To(HavePrefix("actions/checkout@"))
		Expect(steps[verify].Run).To(ContainSubstring(`"$GITHUB_REF"`))
		Expect(steps[verify].Env).To(HaveKeyWithValue("VERIFIED_SHA", "${{ needs."+gateJobName+".outputs.sha }}"))
		Expect(steps[verify].Env).To(HaveKeyWithValue("GH_TOKEN", "${{ github.token }}"))
		Expect(steps[verify].If).To(BeEmpty())
		Expect(steps[verify].ContinueOnError).To(BeNil())
	})

	It("keeps every existing release step, in order, and the release job's other grants", func() {
		job := release.parsed.Jobs["release"]
		var names []string
		for _, step := range job.Steps {
			names = append(names, step.Name)
		}
		names = slices.DeleteFunc(names, func(name string) bool { return name == job.Steps[1].Name })

		Expect(names).To(Equal([]string{
			"Checkout",
			"Set up Go via mise",
			"Install cosign",
			"Verify resolved Go version",
			"Run GoReleaser",
			"Attest build provenance",
		}))
		Expect(job.Environment).To(Equal("release"))
		Expect(job.Permissions).To(Equal(map[string]string{
			"contents": "write", "id-token": "write", "attestations": "write", "actions": "read",
		}))
	})
})
