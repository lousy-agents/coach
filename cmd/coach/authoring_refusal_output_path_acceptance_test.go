package main

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// The refusal names the one terminal command to run once. When the user asked for a policy at another path, the command and
// the file to commit are that path, not the default one.
var _ = Describe("The guided policy refusal names the path the user asked for", func() {
	refusal := func(extra ...string) string {
		repo := newTempGitRepo()
		commitFile(repo, "src/a.ts", "export const A = 1;\n")
		args := append([]string{"codesignal", "--baseline", "--project-language", "typescript", "--suggest-project-config", "--no-interactive"}, extra...)
		_, stderr, exitCode := runCoachBinary(commandPath, repo, nil, args...)
		ExpectWithOffset(1, exitCode).To(Equal(2), "stderr: %s", stderr)
		return string(stderr)
	}

	It("keeps the default path when --output is not given", func() {
		message := refusal()

		Expect(message).To(ContainSubstring("Run this once in a terminal: coach codesignal --baseline --project-language typescript --suggest-project-config. Then commit .lousy-agents/coach.json and rerun: coach codesignal --baseline."))
	})

	It("names --output and the file to commit when --output is given", func() {
		message := refusal("--output", "policies/custom.json")

		Expect(message).To(ContainSubstring("Run this once in a terminal: coach codesignal --baseline --project-language typescript --suggest-project-config --output policies/custom.json. Then commit policies/custom.json and rerun: coach codesignal --baseline --project-language typescript --project-config policies/custom.json."))
		Expect(message).NotTo(ContainSubstring(".lousy-agents/coach.json"), "the default path is not the one asked for: %s", message)
	})
})
