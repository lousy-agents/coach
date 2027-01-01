package validationtasks

import (
	"regexp"
	"slices"
	"strconv"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var npmReleaseJobs = []string{"npm-pack", "npm-publish", "npm-visible", "npm-install-published", "npm-latest"}

const (
	npmScripts      = "mise exec -- node js/coach/scripts/"
	releasedPackage = ` --packages packages --tag "$GITHUB_REF_NAME" --registry https://registry.npmjs.org/`
	installTest     = "mise exec -- bash internal/npmpackages/releasetests/run-published.sh"
)

// commands returns what the job runs, one entry for each step with a command. Every such step counts: none may be
// conditional or allowed to fail.
func (job parsedWorkflowJob) commands() []string {
	GinkgoHelper()
	var commands []string
	for _, step := range job.Steps {
		Expect(step.If).To(BeEmpty(), step.Name)
		Expect(step.ContinueOnError).To(BeNil(), step.Name)
		if step.Run != "" {
			commands = append(commands, strings.TrimSpace(step.Run))
		}
	}
	return commands
}

func (job parsedWorkflowJob) neededJobs() []string {
	GinkgoHelper()
	if job.Needs.Value != "" {
		return []string{job.Needs.Value}
	}
	var names []string
	Expect(job.Needs.Decode(&names)).To(Succeed())
	return names
}

var _ = Describe("the npm half of the release workflow (#1533)", func() {
	var (
		release string
		jobs    map[string]parsedWorkflowJob
	)

	BeforeEach(func() {
		release = readWorkflowText("release.yml")
		jobs = workflowNamed("release.yml").parsed.Jobs
		for _, name := range npmReleaseJobs {
			Expect(jobs).To(HaveKey(name))
		}
	})

	It("starts only for a tag, after the GitHub release, and once a maintainer has switched it on", func() {
		Expect(jobs["npm-pack"].neededJobs()).To(Equal([]string{"verify-release-commit", "release"}))
		Expect(jobs["npm-pack"].If).To(Equal("startsWith(github.ref, 'refs/tags/') && vars.COACH_NPM_RELEASE == 'true'"))
	})

	It("runs each job only after the one before it succeeded", func() {
		for index, name := range npmReleaseJobs[1:] {
			Expect(jobs[name].neededJobs()).To(Equal([]string{npmReleaseJobs[index]}), name)
			Expect(jobs[name].If).To(BeEmpty(), name)
			Expect(jobs[name].ContinueOnError).To(BeNil(), name)
		}
	})

	It("lets only the two jobs that write to npm ask for an identity token, in the protected environment", func() {
		for _, name := range npmReleaseJobs {
			if name == "npm-publish" || name == "npm-latest" {
				Expect(jobs[name].Permissions).To(Equal(map[string]string{"contents": "read", "id-token": "write"}), name)
				Expect(jobs[name].Environment).To(Equal("release"), name)
			} else {
				Expect(jobs[name].Permissions).To(Equal(map[string]string{"contents": "read"}), name)
				Expect(jobs[name].Environment).To(BeNil(), name)
			}
			Expect(jobBody(release, name)).NotTo(MatchRegexp(`\bsecrets\b`), "%s: npm trusts the workflow, so there is no npm token to keep", name)
		}
	})

	It("gives no other job of the workflow an identity that npm would trust", func() {
		for name, job := range jobs {
			if slices.Contains([]string{"release", "npm-publish", "npm-latest", "noshow-npm-publish", "noshow-npm-latest"}, name) {
				continue
			}
			Expect(job.Permissions).NotTo(HaveKey("id-token"), name)
			Expect(job.Environment).To(BeNil(), name)
		}
	})

	It("uses only actions that it names here, each pinned to a commit, so none can wait for a person", func() {
		known := []string{"actions/checkout", "jdx/mise-action", "sigstore/cosign-installer", "actions/upload-artifact", "actions/download-artifact"}
		for _, name := range npmReleaseJobs {
			Expect(jobs[name].Uses).To(BeEmpty(), name)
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

	It("takes no tool and no built package from the Actions cache, which other jobs can write, where it signs or publishes", func() {
		for _, name := range append([]string{"release"}, npmReleaseJobs...) {
			Expect(stepsUsing(jobs[name].Steps, "actions/cache")).To(BeEmpty(), name)
			setups := stepsUsing(jobs[name].Steps, "jdx/mise-action")
			Expect(setups).To(HaveLen(1), name)
			Expect(setups[0].With["cache"]).To(BeFalse(), name)
		}
		for _, name := range npmReleaseJobs {
			Expect(jobs[name].Env["MISE_AUTO_INSTALL"]).To(Equal("false"), "%s needs Node alone", name)
		}
	})

	It("packs the released commit, from archives whose signature it has checked, and checks the result", func() {
		pack := jobs["npm-pack"]

		Expect(pack.commands()).To(Equal([]string{
			`test "$(git rev-parse HEAD)" = "$RELEASED_SHA" && test -z "$(git status --porcelain)"`,
			`.github/scripts/fetch-release-archives.sh "$GITHUB_REF_NAME" "$RUNNER_TEMP/archives"`,
			npmScripts + `pack.mjs --archives "$RUNNER_TEMP/archives" --tag "$GITHUB_REF_NAME" --out "$RUNNER_TEMP/packages"`,
			npmScripts + `check-packages.mjs --archives "$RUNNER_TEMP/archives" --tag "$GITHUB_REF_NAME" --packages "$RUNNER_TEMP/packages"`,
		}))
		Expect(pack.runs("test ").Env["RELEASED_SHA"]).To(Equal("${{ needs.verify-release-commit.outputs.sha }}"))
		last := pack.Steps[len(pack.Steps)-1]
		Expect(last.Uses).To(HavePrefix("actions/upload-artifact@"))
		Expect(last.With["path"]).To(Equal("${{ runner.temp }}/packages/*.tgz"))
	})

	It("publishes, waits until npm shows it, installs that, and only then moves a tag, with no step that a person must take", func() {
		Expect(jobs["npm-publish"].commands()).To(Equal([]string{npmScripts + "send-packages.mjs" + releasedPackage + " --with publish --minutes 20"}))
		Expect(jobs["npm-visible"].commands()).To(Equal([]string{npmScripts + "await-packages.mjs" + releasedPackage + " --minutes 20"}))
		Expect(jobs["npm-install-published"].commands()).To(Equal([]string{
			"test \"$(mise exec -- node -p '`${process.platform}-${process.arch}`')\" = \"${{ matrix.target }}\"\n" + installTest + ` "${GITHUB_REF_NAME#v}"`,
		}))
		Expect(jobs["npm-install-published"].Steps[len(jobs["npm-install-published"].Steps)-1].Shell).To(Equal("bash"), "Windows would use PowerShell")
		Expect(jobs["npm-latest"].commands()).To(Equal([]string{npmScripts + "promote-packages.mjs" + releasedPackage}))
	})

	It("hands the packages that it checked to every job that compares or sends them", func() {
		handedOver := stepsUsing(jobs["npm-pack"].Steps, "actions/upload-artifact")
		Expect(handedOver).To(HaveLen(1))
		for _, name := range []string{"npm-publish", "npm-visible", "npm-latest"} {
			received := stepsUsing(jobs[name].Steps, "actions/download-artifact")
			Expect(received).To(HaveLen(1), name)
			Expect(received[0].With).To(Equal(map[string]any{"name": handedOver[0].With["name"], "path": "packages"}), name)
		}
	})

	It("marks a pre-release as one on GitHub, so nobody gets it as the latest release", func() {
		Expect(readRepoText(".goreleaser.yaml")).To(MatchRegexp(`(?m)^release:\n(  #.*\n)*  prerelease: auto$`))
	})

	It("publishes nothing without provenance", func() {
		Expect(jobs["npm-publish"].runs(npmScripts + "send-packages.mjs").Env).To(HaveKeyWithValue("NPM_CONFIG_PROVENANCE", "true"))
	})

	It("lets one release at a time move a tag, so the later one sees what the other did", func() {
		Expect(jobBody(release, "npm-latest")).To(ContainSubstring("    concurrency:\n      group: npm-latest\n      cancel-in-progress: false\n"))
	})

	It("gives the wait less time than its job, so it can say what is missing", func() {
		for _, name := range []string{"npm-publish", "npm-visible"} {
			Expect(jobs[name].TimeoutMinutes).To(BeNumerically(">", 20), name)
		}
	})

	It("lets the install test wait longer than the five minutes that npm keeps an answer, within its job's time", func() {
		steps := jobs["npm-install-published"].Steps
		last := steps[len(steps)-1]
		Expect(last.Run).To(ContainSubstring(installTest))

		seconds, err := strconv.Atoi(last.Env["COACH_INSTALL_TEST_SECONDS"])

		Expect(err).NotTo(HaveOccurred())
		Expect(seconds).To(BeNumerically(">", 5*60))
		Expect(seconds).To(BeNumerically("<=", jobs["npm-install-published"].TimeoutMinutes*60/2), "the last try and the set-up need the rest")
	})

	It("tests the published version on the platforms that the install tests cover, and names each in its job", func() {
		platforms := func(job parsedWorkflowJob) map[string]string {
			runners := map[string]string{}
			for _, row := range job.Strategy.Matrix.Include {
				runners[row["target"]] = row["runner"]
			}
			return runners
		}

		tested := platforms(jobs["npm-install-published"])

		Expect(tested).NotTo(BeEmpty())
		Expect(tested).To(Equal(platforms(workflowNamed("ci.yml").parsed.Jobs["npm-install"])))
		Expect(jobBody(release, "npm-install-published")).To(ContainSubstring("name: npm-install-published (${{ matrix.target }})"))
	})

	It("rehearses the same scripts on every pull request, and the install test on every platform", func() {
		ci := workflowNamed("ci.yml").parsed.Jobs
		ci["npm-test-packages"].runs("mise run npm-release-acceptance")
		rehearsal := ci["npm-install"].runs("mise exec -- node internal/npmpackages/installtests/with-registry.mjs")
		Expect(rehearsal.Run).To(Equal("mise exec -- node internal/npmpackages/installtests/with-registry.mjs dist/npm " + installTest))
		Expect(rehearsal.If).To(Equal("${{ !cancelled() }}"))

		pack := readRepoText("internal/npmpackages/installtests/pack.sh")

		commands := regexp.MustCompile(`(?m)goreleaser release|scripts/[a-z-]+\.mjs`).FindAllString(pack, -1)
		Expect(commands).To(Equal([]string{"goreleaser release", "scripts/pack.mjs", "scripts/check-packages.mjs", "scripts/send-packages.mjs"}))
		Expect(pack).To(HaveSuffix("--with nothing\n"), "a pull request only lists what a release would send")
	})
})
