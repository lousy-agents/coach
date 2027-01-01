package main

import (
	"os"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const (
	initExistingGoPolicy = `{"schema_version":"1","roots":["."]}` + "\n"
	initExistingTSPolicy = `{"schema_version":"1","language":"typescript","roots":["."]}` + "\n"
)

var _ = Describe("coach codesignal --init beside an existing policy", func() {
	DescribeTable("AC-2.4: writes nothing and reports already_configured",
		func(arrange func(repo string), path, kind, command string) {
			repo := newShopRepo()
			arrange(repo)
			before := gitStatusOf(repo)

			report := runCoachInitJSON(repo, "--output", path)

			Expect(report.Status).To(Equal("already_configured"))
			Expect(report.PolicyPath).To(Equal(path))
			Expect(report.Policy).To(BeNil())
			Expect(report.Written).To(BeNil())
			Expect(report.NextAction.Kind).To(Equal(kind))
			Expect(report.NextAction.RequiresPerson).To(BeFalse())
			Expect(report.NextAction.Command).To(HaveValue(Equal(command)))
			Expect(gitStatusOf(repo)).To(Equal(before))
		},
		Entry("committed", func(repo string) { commitFile(repo, initPolicyPath, initExistingGoPolicy) },
			initPolicyPath, "scan", "coach codesignal --baseline"),
		Entry("on disk and not committed", func(repo string) { writeRepoFile(repo, initPolicyPath, initExistingGoPolicy) },
			initPolicyPath, "scan", "coach codesignal --baseline"),
		Entry("committed and deleted", func(repo string) {
			commitFile(repo, initPolicyPath, initExistingGoPolicy)
			Expect(os.Remove(filepath.Join(repo, initPolicyPath))).To(Succeed())
		}, initPolicyPath, "restore_policy", "git restore "+initPolicyPath),
		Entry("a root project.json", func(repo string) { commitFile(repo, "project.json", initExistingGoPolicy) },
			"project.json", "scan", "coach codesignal --baseline"),
	)

	It("AC-2.4: names git restore in text", func() {
		repo := newShopRepo()
		commitFile(repo, initPolicyPath, initExistingGoPolicy)
		Expect(os.Remove(filepath.Join(repo, initPolicyPath))).To(Succeed())

		stdout, stderr, exitCode := runCoachInit(repo)

		Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
		Expect(string(stdout)).To(ContainSubstring("git restore " + initPolicyPath))
	})

	It("AC-2.4: takes a project.json that is no Coach policy for no policy", func() {
		repo := newShopRepo()
		commitFile(repo, "project.json", `{"name":"shop","targets":{}}`+"\n")

		Expect(runCoachInitJSON(repo).Status).To(Equal("proposed"))
	})

	DescribeTable("AC-2.5: exits 2 with the error on standard error only",
		func(arrange func(repo string)) {
			repo := newShopRepo()
			arrange(repo)

			stdout, stderr, exitCode := runCoachInit(repo, "--format", "json")

			Expect(exitCode).To(Equal(2))
			Expect(stdout).To(BeEmpty())
			Expect(string(stderr)).To(HavePrefix(initErrorPrefix))
			Expect(string(stderr)).To(ContainSubstring(initPolicyPath))
		},
		Entry("an invalid policy on disk", func(repo string) { writeRepoFile(repo, initPolicyPath, `{"roots":[]}`) }),
		Entry("an invalid committed policy that is deleted", func(repo string) {
			commitFile(repo, initPolicyPath, `{"roots":[]}`)
			Expect(os.Remove(filepath.Join(repo, initPolicyPath))).To(Succeed())
		}),
		Entry("a directory at the policy path", func(repo string) {
			Expect(os.MkdirAll(filepath.Join(repo, initPolicyPath), 0o755)).To(Succeed())
		}),
	)

	When("the root policy holds TypeScript", func() {
		It("AC-2.8: proposes the Go policy at .lousy-agents/coach.go.json", func() {
			repo := newShopRepo()
			commitFile(repo, initPolicyPath, initExistingTSPolicy)

			report := runCoachInitJSON(repo)

			Expect(report.Status).To(Equal("proposed"))
			Expect(report.PolicyPath).To(Equal(".lousy-agents/coach.go.json"))
		})

		It("AC-2.8: reports the Go policy already there, with the flag that reads it", func() {
			repo := newShopRepo()
			commitFile(repo, initPolicyPath, initExistingTSPolicy)
			commitFile(repo, ".lousy-agents/coach.go.json", initExistingGoPolicy)

			report := runCoachInitJSON(repo)

			Expect(report.Status).To(Equal("already_configured"))
			Expect(report.PolicyPath).To(Equal(".lousy-agents/coach.go.json"))
			Expect(report.NextAction.Command).To(HaveValue(Equal("coach codesignal --baseline --project-config .lousy-agents/coach.go.json")))
		})
	})
})
