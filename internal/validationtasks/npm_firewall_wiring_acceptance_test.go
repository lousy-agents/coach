package validationtasks

import (
	"maps"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const (
	socketAction      = "SocketDev/action"
	npmFirewallSwitch = "COACH_NPM_FIREWALL"
)

// installBehindFirewallJob names the jobs that install without the firewall: they need npm-test-packages, which has put
// the same lock file through it.
var installBehindFirewallJob = []string{"npm-install", "npm-install-alpine"}

var _ = Describe("Socket Firewall in front of CI's npm installs", func() {
	It("sets the firewall up before the first npm install of every other job", func() {
		jobs := workflowNamed("ci.yml").parsed.Jobs
		firstInstalls := firstNpmInstalls(readRepoText("mise.toml"), jobs)
		for _, name := range installBehindFirewallJob {
			delete(firstInstalls, name)
		}

		Expect(slices.Collect(maps.Keys(firstInstalls))).To(ConsistOf("js-verify", "projectmodel-sidecar", "ts-project-backend", "ts-project-backend-node26", "npm-test-packages", "noshow-install", "real-mise-2026", "real-mise-2027"))
		for name, install := range firstInstalls {
			job := jobs[name]
			setup := slices.IndexFunc(job.Steps, func(step parsedWorkflowStep) bool {
				return strings.HasPrefix(step.Uses, socketAction+"@")
			})

			Expect(setup).To(And(BeNumerically(">=", 0), BeNumerically("<", install)), "%s needs %s before its install", name, socketAction)
			Expect(job.Env).To(HaveKeyWithValue(npmFirewallSwitch, "1"), name)
			step := job.Steps[setup]
			Expect(step.Uses).To(MatchRegexp(`@[0-9a-f]{40}$`), name)
			Expect(step.If).To(BeEmpty(), name)
			Expect(step.ContinueOnError).To(BeNil(), name)
			Expect(step.With).To(HaveKeyWithValue("mode", "firewall-free"), name)
			Expect(step.With).To(HaveKeyWithValue("job-summary", "none"),
				"%s: any other value makes sfw write a JSON report, which leaves out its warnings about suspected malware", name)
			Expect(step.With).To(HaveKeyWithValue("shims", false),
				"%s: mise puts its own npm first on PATH, so a shim would be passed over, and it would wrap the tests' package managers", name)
		}
	})

	It("puts the firewall switch on every task that installs from npm", func() {
		Expect(tasksThatInstallWithoutSwitch(readRepoText("mise.toml"))).To(BeEmpty())
	})

	It("lets no workflow step install without a task, but for the Alpine job, which has no mise", func() {
		for name, job := range workflowNamed("ci.yml").parsed.Jobs {
			if name != "npm-install-alpine" {
				Expect(stepsThatInstallDirectly(job)).To(BeEmpty(), name)
			}
		}
	})

	It("lets the install tests go without it only for the lock file that the job before them put through it", func() {
		ci := workflowNamed("ci.yml")
		for _, name := range installBehindFirewallJob {
			Expect(ci.parsed.Jobs[name].Needs.Value).To(Equal("npm-test-packages"), name)
		}

		tools := path.Dir(installTestTools)
		Expect(taskBody(readRepoText("mise.toml"), "npm-install-tools")).To(ContainSubstring(`dir = "` + tools + `"`))
		Expect(ci.parsed.Jobs["npm-install-alpine"].runs("npm ci ").WorkingDirectory).To(Equal(tools))
		Expect(readRepoText(tools+"/package-lock.json")).NotTo(MatchRegexp(`"(os|cpu|libc)":`),
			"npm-test-packages runs on Linux x64, so it would never fetch a package for another platform through the firewall")
	})

	It("stays out of every job that signs or publishes a release", func() {
		for name, job := range workflowNamed("release.yml").parsed.Jobs {
			Expect(stepsUsing(job.Steps, socketAction)).To(BeEmpty(), name)
		}
	})

	It("waits three days before Renovate proposes a new release of the action", func() {
		rules := managerRulesApplying(readRenovateToolchainConfig(), "github-actions", socketAction, ciWorkflowPath)

		Expect(ruleValues(rules, func(r renovateToolchainRule) string { return r.MinimumReleaseAge })).To(Equal([]string{"3 days"}),
			"Renovate automerges, and the action downloads and runs a program in eight jobs")
	})

	DescribeTable("the install tasks",
		func(task, directory string) {
			calls := func(environment ...string) string {
				return npmFirewallCalls(task, directory, environment...)
			}

			Expect(calls()).To(HavePrefix("npm ci --ignore-scripts"), "a laptop needs no firewall")
			Expect(calls(npmFirewallSwitch + "=1")).To(HavePrefix("sfw npm ci --ignore-scripts"))
		},
		Entry("js-install", "js-install", "js/semantics"),
		Entry("npm-install-tools", "npm-install-tools", "internal/npmpackages/installtests/tools"),
	)
})

// npmFirewallCalls runs the real task from mise.toml in an empty project, with stand-ins for sfw and npm on PATH, and
// returns the command line that the task ran.
func npmFirewallCalls(task, directory string, environment ...string) string {
	GinkgoHelper()
	requireMise()
	project, bin := GinkgoT().TempDir(), GinkgoT().TempDir()
	Expect(os.MkdirAll(filepath.Join(project, directory), 0o755)).To(Succeed())
	Expect(os.WriteFile(filepath.Join(project, "mise.toml"),
		[]byte("[tasks."+task+"]"+taskBody(readRepoText("mise.toml"), task)), 0o600)).To(Succeed())
	for _, name := range []string{"sfw", "npm"} {
		script := "#!/bin/sh\necho " + name + " \"$@\"\n"
		Expect(os.WriteFile(filepath.Join(bin, name), []byte(script), 0o755)).To(Succeed()) //nolint:gosec // must run
	}

	command := exec.Command("mise", "run", "--quiet", task)
	command.Dir = project
	command.Env = append(withoutNpmFirewallSwitch(os.Environ()),
		"PATH="+bin+string(os.PathListSeparator)+os.Getenv("PATH"),
		"MISE_CONFIG_DIR="+GinkgoT().TempDir(), // a Node in the user's own mise config would come before the stand-in npm
		"MISE_TRUSTED_CONFIG_PATHS="+project)
	command.Env = append(command.Env, environment...)
	output, err := command.Output()
	Expect(err).NotTo(HaveOccurred(), "%s", output)
	return string(output)
}

func withoutNpmFirewallSwitch(environment []string) []string {
	return slices.DeleteFunc(slices.Clone(environment), func(entry string) bool {
		return strings.HasPrefix(entry, npmFirewallSwitch+"=")
	})
}
