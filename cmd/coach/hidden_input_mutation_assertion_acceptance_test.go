package main

import (
	"os"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const issue988Repro = `export function validateFrozen(action: string, violations: readonly Violation[]): void {
  (violations as Violation[]).push({ rule_id: "LP-003", message: action });
}
export function validatePlain(action: string, violations: Violation[]): void {
  violations.push({ rule_id: "LP-003", message: action });
}
`

var _ = Describe("state.hidden_input_mutation reports a parameter mutated through a type assertion (GitHub issue #988)", func() {
	It("reports validateFrozen:violations at medium confidence for the issue's lab, and still reports the plain push", func() {
		repo := newTempGitRepo()
		commitFile(repo, "validate.ts", issue988Repro)

		stdout, stderr, exitCode := runCoachBinary(commandPath, repo, os.Environ(), "codesignal", "--baseline", "--no-interactive", "--format", "json")

		Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
		signals := hiddenInputSignals(decodeCoachReport(stdout), "validate.ts")
		subjects := map[string]string{}
		for _, signal := range signals {
			subjects[signal.Subject] = string(signal.Confidence)
		}
		Expect(subjects).To(HaveKeyWithValue("validateFrozen:violations", "medium"), "the issue expects medium, since the parameter is declared readonly")
		Expect(subjects).To(HaveKey("validatePlain:violations"), "the issue says the plain push is reported; it states no confidence for it")
		Expect(signals).To(HaveLen(2))
	})
})
