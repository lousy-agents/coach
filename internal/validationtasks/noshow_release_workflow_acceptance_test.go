package validationtasks

import (
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var noshowReleaseJobs = []string{"noshow-npm-pack", "noshow-npm-publish", "noshow-npm-visible", "noshow-npm-install-published", "noshow-npm-latest"}

const (
	noshowRelease      = " --release noshow-scan"
	noshowPublishedRun = installTest + " noshow-scan"
	noshowEnvironment  = "noshow-release"
)

var _ = Describe("the release of noshow-scan's npm packages (#1611)", func() {
	var (
		release string
		jobs    map[string]parsedWorkflowJob
	)

	BeforeEach(func() {
		release = readWorkflowText("release.yml")
		jobs = workflowNamed("release.yml").parsed.Jobs
		for _, name := range noshowReleaseJobs {
			Expect(jobs).To(HaveKey(name))
		}
	})

	It("starts only for a tag, after the GitHub release, and once a maintainer has switched it on", func() {
		Expect(jobs["noshow-npm-pack"].neededJobs()).To(Equal([]string{"verify-release-commit", "release"}))
		Expect(jobs["noshow-npm-pack"].If).To(Equal("startsWith(github.ref, 'refs/tags/') && vars.NOSHOW_NPM_RELEASE == 'true'"))
	})

	It("runs each job only after the one before it succeeded", func() {
		for index, name := range noshowReleaseJobs[1:] {
			Expect(jobs[name].neededJobs()).To(Equal([]string{noshowReleaseJobs[index]}), name)
			Expect(jobs[name].If).To(BeEmpty(), name)
			Expect(jobs[name].ContinueOnError).To(BeNil(), name)
		}
	})

	It("never holds up coach's own release", func() {
		for name, job := range jobs {
			if strings.HasPrefix(name, "noshow-") {
				continue
			}
			for _, needed := range job.neededJobsIfAny() {
				Expect(needed).NotTo(HavePrefix("noshow-"), name)
			}
		}
	})

	It("writes to npm only from an environment of its own, which a maintainer approves", func() {
		for _, name := range noshowReleaseJobs {
			switch name {
			case "noshow-npm-publish", "noshow-npm-latest":
				Expect(jobs[name].Permissions).To(Equal(map[string]string{"contents": "read", "id-token": "write"}), name)
				Expect(jobs[name].Environment).To(Equal(noshowEnvironment), name)
			case "noshow-npm-pack":
				Expect(jobs[name].Permissions).To(Equal(map[string]string{"contents": "read", "actions": "read"}), name)
				Expect(jobs[name].Environment).To(BeNil(), name)
			default:
				Expect(jobs[name].Permissions).To(Equal(map[string]string{"contents": "read"}), name)
				Expect(jobs[name].Environment).To(BeNil(), name)
			}
			Expect(jobBody(release, name)).NotTo(MatchRegexp(`\bsecrets\b`), name)
		}
	})

	It("takes no tool from the Actions cache, and uses only pinned actions that none can wait on", func() {
		known := []string{"actions/checkout", "jdx/mise-action", "actions/upload-artifact", "actions/download-artifact"}
		for _, name := range noshowReleaseJobs {
			Expect(jobs[name].Env["MISE_AUTO_INSTALL"]).To(Equal("false"), name)
			setups := stepsUsing(jobs[name].Steps, "jdx/mise-action")
			Expect(setups).To(HaveLen(1), name)
			Expect(setups[0].With["cache"]).To(BeFalse(), name)
			for _, step := range jobs[name].Steps {
				if step.Uses == "" {
					continue
				}
				action, commit, _ := strings.Cut(step.Uses, "@")
				Expect(known).To(ContainElement(action), name)
				Expect(commit).To(MatchRegexp(`^[0-9a-f]{40}$`), "%s: %s", name, action)
			}
		}
	})

	It("packs the released commit, only after the Mac and Windows installs passed on it", func() {
		pack := jobs["noshow-npm-pack"]

		Expect(pack.commands()).To(Equal([]string{
			`test "$(git rev-parse HEAD)" = "$RELEASED_SHA" && test -z "$(git status --porcelain)"`,
			`.github/scripts/verify-noshow-release.sh "$RELEASED_SHA"`,
			`.github/scripts/verify-go-version.sh`,
			`mise exec -- node js/noshow-scan/scripts/pack.mjs --tag "$GITHUB_REF_NAME" --out "$RUNNER_TEMP/packages"`,
			`mise exec -- node js/noshow-scan/scripts/check-tested.mjs --tested "$RUNNER_TEMP/tested" --packages "$RUNNER_TEMP/packages" --tag "$GITHUB_REF_NAME" --commit "$RELEASED_SHA"`,
		}))
		tested := stepsUsing(pack.Steps, "actions/download-artifact")
		Expect(tested).To(HaveLen(1))
		Expect(tested[0].With).To(Equal(map[string]any{
			"name": "noshow-test-packages", "path": "${{ runner.temp }}/tested",
			"run-id": "${{ steps.gate.outputs.run }}", "github-token": "${{ github.token }}",
		}))
		Expect(jobBody(release, "noshow-npm-pack")).To(ContainSubstring("id: gate\n"))
		Expect(pack.runs("mise exec -- node js/noshow-scan/scripts/check-tested.mjs").Env).To(
			HaveKeyWithValue("RELEASED_SHA", "${{ needs.verify-release-commit.outputs.sha }}"))
		for _, step := range workflowNamed(noshowManual).parsed.Jobs["pack"].Steps {
			if strings.HasPrefix(step.Uses, "actions/upload-artifact@") {
				Expect(step.With["retention-days"]).To(Equal(30), "a release must still find the tested packages")
			}
		}
		Expect(pack.runs("test ").Env["RELEASED_SHA"]).To(Equal("${{ needs.verify-release-commit.outputs.sha }}"))
		Expect(pack.runs(".github/scripts/verify-noshow-release.sh").Env).To(And(
			HaveKeyWithValue("RELEASED_SHA", "${{ needs.verify-release-commit.outputs.sha }}"),
			HaveKeyWithValue("GH_TOKEN", "${{ github.token }}"),
		))
		Expect(pack.Env["GOTOOLCHAIN"] + workflowNamed("release.yml").parsed.Env["GOTOOLCHAIN"]).To(ContainSubstring("local"))
		last := pack.Steps[len(pack.Steps)-1]
		Expect(last.Uses).To(HavePrefix("actions/upload-artifact@"))
		Expect(last.With["name"]).To(Equal("noshow-npm-packages"))
		Expect(last.With["path"]).To(Equal("${{ runner.temp }}/packages/*.tgz"))
	})

	It("publishes with provenance, waits until npm shows it, installs that, and only then moves a tag", func() {
		Expect(jobs["noshow-npm-publish"].commands()).To(Equal([]string{npmScripts + "send-packages.mjs" + releasedPackage + " --with publish --minutes 20" + noshowRelease}))
		Expect(jobs["noshow-npm-publish"].runs(npmScripts + "send-packages.mjs").Env).To(HaveKeyWithValue("NPM_CONFIG_PROVENANCE", "true"))
		Expect(jobs["noshow-npm-visible"].commands()).To(Equal([]string{npmScripts + "await-packages.mjs" + releasedPackage + " --minutes 20" + noshowRelease}))
		Expect(jobs["noshow-npm-latest"].commands()).To(Equal([]string{npmScripts + "promote-packages.mjs" + releasedPackage + noshowRelease}))
		for _, name := range []string{"noshow-npm-publish", "noshow-npm-visible", "noshow-npm-latest"} {
			received := stepsUsing(jobs[name].Steps, "actions/download-artifact")
			Expect(received).To(HaveLen(1), name)
			Expect(received[0].With).To(Equal(map[string]any{"name": "noshow-npm-packages", "path": "packages"}), name)
		}
		for _, name := range []string{"noshow-npm-publish", "noshow-npm-visible"} {
			Expect(jobs[name].TimeoutMinutes).To(BeNumerically(">", 20), name)
		}
		Expect(jobBody(release, "noshow-npm-latest")).To(ContainSubstring("    concurrency:\n      group: noshow-npm-latest\n      cancel-in-progress: false\n"))
	})

	It("installs the published version on Linux, and leaves Mac and Windows to the run that came before", func() {
		job := jobs["noshow-npm-install-published"]
		runners := map[string]string{}
		for _, row := range job.Strategy.Matrix.Include {
			runners[row["target"]] = row["runner"]
		}

		Expect(runners).To(Equal(map[string]string{"linux-x64": "ubuntu-latest", "linux-arm64": "ubuntu-24.04-arm"}))
		Expect(job.commands()).To(Equal([]string{
			"test \"$(mise exec -- node -p '`${process.platform}-${process.arch}`')\" = \"${{ matrix.target }}\"\n" + noshowPublishedRun + ` "${GITHUB_REF_NAME#v}"`,
		}))
		Expect(job.Steps[len(job.Steps)-1].Env).To(HaveKeyWithValue("COACH_INSTALL_TEST_SECONDS", "420"))
	})

	It("is rehearsed on every pull request, against a registry on the runner", func() {
		ci := workflowNamed("ci.yml").parsed.Jobs

		rehearsal := ci["noshow-install"].runs("mise exec -- node internal/npmpackages/installtests/with-registry.mjs")

		Expect(rehearsal.Run).To(Equal("mise exec -- node internal/npmpackages/installtests/with-registry.mjs dist/noshow-npm " + noshowPublishedRun))
		Expect(taskBody(readRepoText("mise.toml"), "noshow-npm-test-packages")).To(ContainSubstring(
			"js/coach/scripts/send-packages.mjs --packages dist/noshow-npm",
		))
		Expect(taskBody(readRepoText("mise.toml"), "noshow-npm-test-packages")).To(ContainSubstring("--with nothing" + noshowRelease))
	})
})

// neededJobsIfAny is neededJobs for a job that may need nothing.
func (job parsedWorkflowJob) neededJobsIfAny() []string {
	GinkgoHelper()
	if job.Needs.IsZero() {
		return nil
	}
	return job.neededJobs()
}
