package main

import (
	"os"
	"path/filepath"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("coach codesignal --init --output near a policy a scan loads", func() {
	DescribeTable("AC-2.4, AC-2.6: writes nothing, exits 2 and names the file it found",
		func(arrange func(repo string), output, found string) {
			repo := newShopRepo()
			arrange(repo)
			before := gitStatusOf(repo)

			stdout, stderr, exitCode := runCoachInit(repo, "--output", output)

			Expect(exitCode).To(Equal(2), "stdout: %s", stdout)
			Expect(stdout).To(BeEmpty())
			Expect(string(stderr)).To(HavePrefix(initErrorPrefix))
			Expect(string(stderr)).To(ContainSubstring(found))
			Expect(gitStatusOf(repo)).To(Equal(before))
		},
		Entry("the canonical path over a TypeScript project.json",
			func(repo string) { commitFile(repo, "project.json", initExistingTSPolicy) }, initPolicyPath, "project.json"),
		Entry("the root path beside a TypeScript policy",
			func(repo string) { commitFile(repo, initPolicyPath, initExistingTSPolicy) }, "project.json", initPolicyPath),
		Entry("a committed TypeScript policy that is deleted", func(repo string) {
			commitFile(repo, initPolicyPath, initExistingTSPolicy)
			Expect(os.Remove(filepath.Join(repo, initPolicyPath))).To(Succeed())
		}, initPolicyPath, initPolicyPath),
		Entry("any committed file that is deleted", func(repo string) {
			commitFile(repo, "policy.json", initExistingTSPolicy)
			Expect(os.Remove(filepath.Join(repo, "policy.json"))).To(Succeed())
		}, "policy.json", "policy.json"),
	)
})

var _ = Describe("what coach codesignal --init says about using the policy", func() {
	const breaking = "package store\n\nimport _ \"example.com/shop/internal/httpapi\"\n"

	DescribeTable("AC-2.2: says it is in effect for a path a scan loads by itself",
		func(output string) {
			repo := newShopRepo()

			stdout, stderr, exitCode := runCoachInit(repo, "--output", output)

			Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
			Expect(string(stdout)).To(ContainSubstring("It is in effect now."))
			commitFile(repo, "internal/store/breaking.go", breaking)
			scan, scanErr, scanExit := runCoachBinary(commandPath, repo, nil, "codesignal", "--baseline")
			Expect(scanExit).To(Equal(0), "stderr: %s", scanErr)
			Expect(string(scan)).To(ContainSubstring("architecture.layer_violation"))
		},
		Entry("the canonical path", initPolicyPath),
		Entry("the root project.json", "project.json"),
	)

	DescribeTable("AC-2.2, AC-3.4: says whether a broken rule is in effect",
		func(output, says, never string) {
			repo := newShopRepo()
			commitFile(repo, "internal/store/testutil/server.go", "package testutil\n\nimport _ \"example.com/shop/internal/httpapi\"\n")

			stdout, stderr, exitCode := runCoachInit(repo, "--output", output)

			Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
			Expect(string(stdout)).To(ContainSubstring(says))
			Expect(string(stdout)).NotTo(ContainSubstring(never))
		},
		Entry("a path a scan loads by itself", initPolicyPath, "The rule it breaks is in effect now.", "not adopted"),
		Entry("any other path", "policy.json", "A scan applies the rule it breaks only when told to read the file.", "in effect now"),
	)

	It("AC-2.2: names the flag that reads any other path", func() {
		repo := newShopRepo()

		stdout, stderr, exitCode := runCoachInit(repo, "--output", "policy.json")

		Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
		Expect(string(stdout)).NotTo(ContainSubstring("in effect now"))
		Expect(string(stdout)).To(ContainSubstring("coach codesignal --baseline --project-config policy.json"))
	})

	It("AC-2.8: names the flag that reads the second-language path before it is written", func() {
		repo := newShopRepo()
		commitFile(repo, initPolicyPath, initExistingTSPolicy)

		stdout, stderr, exitCode := runCoachInit(repo)

		Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
		Expect(string(stdout)).To(ContainSubstring("coach codesignal --baseline --project-config .lousy-agents/coach.go.json"))
	})
})

var _ = Describe("coach codesignal --init where part of the Go code cannot be read", func() {
	DescribeTable("AC-2.3: offers and writes no rule, and says what was not read",
		func(content string) {
			repo := newShopRepo()
			commitFile(repo, "internal/store/unread.go", content)

			report := runCoachInitJSON(repo, "--output", initPolicyPath)

			Expect(report.Status).To(Equal("no_rules"))
			Expect(report.Policy).To(BeNil())
			Expect(report.Written).To(BeNil())
			Expect(report.Rules).To(HaveEach(HaveField("State", "off")))
			Expect(report.Rules[0].State).To(Equal("off"))
			Expect(report.Rules[0].Reason).To(ContainSubstring("internal/store/unread.go"))
			Expect(report.NextAction.Kind).To(Equal("fix_and_rerun"))
			Expect(report.NextAction.Command).To(HaveValue(Equal("coach codesignal --init")))
			Expect(filepath.Join(repo, initPolicyPath)).NotTo(BeAnExistingFile())
		},
		Entry("a file with a syntax error", "package store\n\nimport _ \"example.com/shop/internal/httpapi\"\n\nfunc {\n"),
		Entry("a file too large to read", "package store\n"+strings.Repeat("// filler filler filler filler\n", 80000)),
	)

	It("AC-2.3: still proposes where only a test file cannot be read", func() {
		repo := newShopRepo()
		commitFile(repo, "internal/store/broken_test.go", "package store\n\nfunc {\n")

		Expect(runCoachInitJSON(repo).Status).To(Equal("proposed"))
	})
})

var _ = Describe("coach codesignal --init asked about TypeScript", func() {
	DescribeTable("AC-2.4: reports the TypeScript policy already there",
		func(repoWithPolicy func() string, path, command string, args []string) {
			repo := repoWithPolicy()

			report := runCoachInitJSON(repo, args...)

			Expect(report.Status).To(Equal("already_configured"))
			Expect(report.Language).To(Equal("typescript"))
			Expect(report.PolicyPath).To(Equal(path))
			Expect(report.NextAction.Command).To(HaveValue(Equal(command)))
		},
		Entry("asked for by flag", func() string {
			repo := newShopRepo()
			commitFile(repo, initPolicyPath, initExistingTSPolicy)
			return repo
		}, initPolicyPath, "coach codesignal --baseline", []string{"--project-language", "typescript"}),
		Entry("beside a Go policy", func() string {
			repo := newShopRepo()
			commitFile(repo, initPolicyPath, initExistingGoPolicy)
			commitFile(repo, ".lousy-agents/coach.typescript.json", initExistingTSPolicy)
			return repo
		}, ".lousy-agents/coach.typescript.json", "coach codesignal --baseline --project-config .lousy-agents/coach.typescript.json",
			[]string{"--project-language", "typescript"}),
		Entry("a TypeScript repository asked nothing", func() string {
			repo := newTempGitRepo()
			commitFile(repo, "src/app.ts", "export const app = 1\n")
			commitFile(repo, initPolicyPath, initExistingTSPolicy)
			return repo
		}, initPolicyPath, "coach codesignal --baseline", []string(nil)),
	)

	It("AC-2.6: gives an authoring command with a free path where a Go policy holds the default one", func() {
		repo := newShopRepo()
		commitFile(repo, initPolicyPath, initExistingGoPolicy)

		_, stderr, exitCode := runCoachInit(repo, "--project-language", "typescript")

		Expect(exitCode).To(Equal(2))
		Expect(string(stderr)).To(ContainSubstring(
			"coach codesignal --baseline --suggest-project-config --project-language typescript --output .lousy-agents/coach.typescript.json"))
	})

	It("AC-2.6: makes the directory first where a Go project.json leaves none for the policy", func() {
		repo := newShopRepo()
		commitFile(repo, "project.json", initExistingGoPolicy)

		_, stderr, exitCode := runCoachInit(repo, "--project-language", "typescript")

		Expect(exitCode).To(Equal(2))
		Expect(string(stderr)).To(ContainSubstring(
			"mkdir -p .lousy-agents && coach codesignal --baseline --suggest-project-config --project-language typescript --output .lousy-agents/coach.typescript.json"))
	})

	It("AC-2.9: refuses --init=false rather than running --init", func() {
		repo := newShopRepo()

		stdout, stderr, exitCode := runCoachBinary(commandPath, repo, nil, "codesignal", "--init=false", "--baseline")

		Expect(exitCode).To(Equal(2))
		Expect(stdout).To(BeEmpty())
		Expect(string(stderr)).To(HavePrefix(initErrorPrefix))
		Expect(string(stderr)).To(ContainSubstring("--init=false"))
	})
})
