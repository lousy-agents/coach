package main

import (
	"fmt"
	"os/exec"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("coach codesignal --init where the proposal would not load", func() {
	It("AC-1.1: reports no_rules, not a policy that a scan refuses", func() {
		repo := newShopRepo()
		// A policy names at most 256 roots.
		for i := range 256 {
			writeRepoFile(repo, fmt.Sprintf("tools/t%03d/go.mod", i), fmt.Sprintf("module example.com/t%03d\n\ngo 1.25\n", i))
		}
		for _, args := range [][]string{{"add", "-A"}, {"commit", "-qm", "add tool modules"}} {
			command := exec.Command("git", args...)
			command.Dir, command.Env = repo, commitEnv
			output, err := command.CombinedOutput()
			Expect(err).NotTo(HaveOccurred(), "git %v: %s", args, output)
		}

		report := runCoachInitJSON(repo, "--output", initPolicyPath)

		Expect(report.Status).To(Equal("no_rules"))
		Expect(report.Policy).To(BeNil())
		Expect(report.Rules).To(HaveLen(2))
		Expect(report.Rules[0].Reason).To(ContainSubstring("a scan would refuse the policy"))
		Expect(gitStatusOf(repo)).To(BeEmpty())
	})
})
