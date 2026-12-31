package main

import (
	"encoding/json"
	"os"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("coach codesignal --init on a Go repository", func() {
	When("the repository has no policy and its imports support rules", func() {
		It("AC-1.1, AC-1.2, AC-2.1: reports a policy a scan accepts, without a terminal and without writing a file", func() {
			repo := newShopRepo()

			stdout, stderr, exitCode := runCoachBinary(commandPath, repo, append(os.Environ(), "CI=1"), "codesignal", "--init", "--no-interactive", "--format", "json")

			Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
			Expect(gitStatusOf(repo)).To(BeEmpty())
			var report initReport
			Expect(json.Unmarshal(stdout, &report)).To(Succeed(), "stdout: %s", stdout)
			Expect(report.Status).To(Equal("proposed"))
			Expect(report.Language).To(Equal("go"))
			Expect(report.PolicyPath).To(Equal(initPolicyPath))
			Expect(report.Written).To(BeNil())
			Expect(report.Policy).NotTo(BeNil())
			Expect(report.Policy.SchemaVersion).To(Equal("1"))
			Expect(report.Policy.Roots).To(Equal([]string{"."}))
			Expect(report.Policy.ForbiddenImports).To(HaveLen(initRuleCount))
			Expect(report.Rules).To(HaveLen(initRuleCount))
			Expect(report.NextAction.Kind).To(Equal("review_and_adopt"))
			Expect(report.NextAction.RequiresPerson).To(BeTrue())
			Expect(report.NextAction.Command).To(BeNil())

			policy, err := json.Marshal(map[string]any{
				"schema_version": "1", "roots": report.Policy.Roots, "layers": report.Policy.Layers,
				"forbidden_imports": lowerCaseImports(report),
			})
			Expect(err).NotTo(HaveOccurred())
			commitFile(repo, "proposed.json", string(policy))
			scan, scanErr, scanExit := runCoachCodesignalBaselineRaw(repo, "--project-config", "proposed.json", "--fail-on-incomplete-coverage", "--format=json")
			Expect(scanExit).To(Equal(0), "stderr: %s", scanErr)
			Expect(string(scan)).NotTo(ContainSubstring("architecture.layer_violation\",\"severity"))
		})

		It("AC-1.1: proposes the same from a subdirectory", func() {
			repo := newShopRepo()

			report := runCoachInitJSON(filepath.Join(repo, "internal", "store"))

			Expect(report.Policy.ForbiddenImports).To(HaveLen(initRuleCount))
		})

		It("AC-1.1: says in text that nothing was written", func() {
			stdout, stderr, exitCode := runCoachInit(newShopRepo())

			Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
			Expect(string(stdout)).To(ContainSubstring("coach codesignal --init: status proposed"))
			Expect(string(stdout)).To(ContainSubstring("Nothing was written"))
			Expect(string(stdout)).To(ContainSubstring("internal-store must not import internal-usecases"))
		})
	})

	When("--output names a path with nothing at it", func() {
		It("AC-2.2: creates the policy there, and a rerun leaves it alone", func() {
			repo := newShopRepo()

			report := runCoachInitJSON(repo, "--output", initPolicyPath)

			Expect(report.Status).To(Equal("proposed"))
			Expect(report.Written).To(HaveValue(Equal(initPolicyPath)))
			Expect(report.NextAction.Kind).To(Equal("commit"))
			written, err := os.ReadFile(filepath.Join(repo, initPolicyPath))
			Expect(err).NotTo(HaveOccurred())
			Expect(written).To(ContainSubstring(`"forbidden_imports"`))
			Expect(written).NotTo(ContainSubstring("required_layer"))

			rerun := runCoachInitJSON(repo, "--output", initPolicyPath)

			Expect(rerun.Status).To(Equal("already_configured"))
			Expect(os.ReadFile(filepath.Join(repo, initPolicyPath))).To(Equal(written))
		})
	})

	When("an entry already exists at the --output path", func() {
		It("AC-2.6: leaves a file unchanged and exits 2", func() {
			repo := newShopRepo()
			writeRepoFile(repo, "mine.json", "keep me\n")

			stdout, stderr, exitCode := runCoachInit(repo, "--output", "mine.json")

			Expect(exitCode).To(Equal(2))
			Expect(stdout).To(BeEmpty())
			Expect(string(stderr)).To(ContainSubstring(initErrorPrefix + "--output mine.json"))
			Expect(os.ReadFile(filepath.Join(repo, "mine.json"))).To(Equal([]byte("keep me\n")))
		})

		It("AC-2.6: does not follow a symbolic link", func() {
			repo := newShopRepo()
			target := filepath.Join(GinkgoT().TempDir(), "outside.json")
			Expect(os.Symlink(target, filepath.Join(repo, "linked.json"))).To(Succeed())

			_, stderr, exitCode := runCoachInit(repo, "--output", "linked.json")

			Expect(exitCode).To(Equal(2))
			Expect(string(stderr)).To(ContainSubstring(initErrorPrefix + "--output linked.json"))
			Expect(target).NotTo(BeAnExistingFile())
		})

		It("AC-2.6: also exits 2 when there is no rule to write", func() {
			repo := newSinglePackageRepo()
			writeRepoFile(repo, "mine.json", "keep me\n")

			_, stderr, exitCode := runCoachInit(repo, "--output", "mine.json")

			Expect(exitCode).To(Equal(2))
			Expect(string(stderr)).To(ContainSubstring(initErrorPrefix + "--output mine.json"))
		})

		It("AC-2.6: exits 2 for a path outside the repository and writes nothing", func() {
			repo := newShopRepo()

			stdout, stderr, exitCode := runCoachInit(repo, "--output", "../escaped.json")

			Expect(exitCode).To(Equal(2))
			Expect(stdout).To(BeEmpty())
			Expect(string(stderr)).To(ContainSubstring(initErrorPrefix + "--output ../escaped.json"))
			Expect(filepath.Join(filepath.Dir(repo), "escaped.json")).NotTo(BeAnExistingFile())
		})
	})

	When("the imports support no rule", func() {
		It("AC-2.3: reports no_rules with the reason, writes nothing and prints no adoption command", func() {
			repo := newSinglePackageRepo()

			report := runCoachInitJSON(repo, "--output", initPolicyPath)

			Expect(report.Status).To(Equal("no_rules"))
			Expect(report.Policy).To(BeNil())
			Expect(report.Written).To(BeNil())
			Expect(report.Rules).To(HaveLen(1))
			Expect(report.Rules[0].State).To(Equal("off"))
			Expect(report.Rules[0].Reason).NotTo(BeEmpty())
			Expect(report.NextAction.Kind).To(Equal("scan"))
			Expect(report.NextAction.Command).To(HaveValue(Equal("coach codesignal --baseline")))
			Expect(gitStatusOf(repo)).To(BeEmpty())

			text, _, exitCode := runCoachInit(repo)
			Expect(exitCode).To(Equal(0))
			Expect(string(text)).To(ContainSubstring("status no_rules"))
			Expect(string(text)).NotTo(ContainSubstring("--output"))
			Expect(string(text)).NotTo(ContainSubstring("git commit"))
		})
	})

	It("AC-3.2: changes nothing under HOME", func() {
		repo := newShopRepo()
		home := GinkgoT().TempDir()
		env := append(os.Environ(), "HOME="+home, "XDG_CONFIG_HOME="+home, "XDG_CACHE_HOME="+home, "XDG_DATA_HOME="+home)

		_, stderr, exitCode := runCoachBinary(commandPath, repo, env, "codesignal", "--init", "--output", initPolicyPath)

		Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
		Expect(filesUnder(home)).To(BeEmpty())
	})

	It("exits 1 outside a git repository", func() {
		stdout, _, exitCode := runCoachInit(GinkgoT().TempDir())

		Expect(exitCode).To(Equal(1))
		Expect(stdout).To(BeEmpty())
	})
})
