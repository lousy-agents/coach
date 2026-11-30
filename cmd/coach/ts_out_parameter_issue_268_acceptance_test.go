package main

import (
	"os"
	"regexp"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// The files of GitHub issue #268: its flagged function, its "Required red state" pair, and its readonly contrast, scanned
// with its own command. Where the issue elides fields (`...`) the call keeps the three it shows.
const (
	issue268Flagged = `function validateSingleAction(
    action: string,
    statement: PolicyStatement,
    statementIndex: number,
    violations: ValidationViolation[],
): void {
    if (action === "*") {
        violations.push({
            rule_id: "LP-001",
            severity: "error",
            message: "Global wildcard action (*) is not permitted",
        });
    }
}
`
	issue268Pair = `function collect(out: string[]): void { out.push("a"); }
function collectAndReturn(out: string[]): string[] { out.push("a"); return out; }
`
	issue268Readonly = `function frozen(violations: readonly ValidationViolation[]): void {
    (violations as ValidationViolation[]).push({ rule_id: "LP-003", severity: "error", message: "m" });
}
`
	// The advice, since #1066, of a mutation of a function that declares a result, and of a function that declares void
	// but whose parameter is readonly.
	issue268ReturnsAndWritesAdvice = "This returns a result and also changes out, so a caller who uses only the result misses the change. That is temporal coupling. Return the change too, or split the function, unless filling out is the documented contract."
	issue268OnlyEffectAdvice       = "Callers that read violations after this call depend on it having run first, and nothing in the signature says so. That is temporal coupling. Return the new value instead, unless filling violations is this function's documented contract."
)

var issue268Return = regexp.MustCompile(`(?i)\breturn\b`)

var _ = Describe("state.hidden_input_mutation on a declared out-parameter of a void TypeScript function (GitHub issue #268)", func() {
	scan := func() map[string]struct{ confidence, advice string } {
		GinkgoHelper()
		repo := newTempGitRepo()
		commitFile(repo, "src/use-cases/validate-permission-policy.ts", issue268Flagged)
		commitFile(repo, "src/pair.ts", issue268Pair)
		commitFile(repo, "src/readonly.ts", issue268Readonly)

		stdout, stderr, exitCode := runCoachBinary(commandPath, repo, os.Environ(), "codesignal", "--baseline", "--format", "json", "--no-interactive")

		Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
		found := map[string]struct{ confidence, advice string }{}
		for _, signal := range decodeCoachReport(stdout).Signals {
			if signal.RuleID == hiddenInputMutationRuleID {
				found[signal.Subject] = struct{ confidence, advice string }{string(signal.Confidence), signal.Recommendation}
			}
		}
		return found
	}

	It("reports the flagged function, whose parameter is a declared output, with lower confidence and advice that does not tell it to return", func() {
		flagged := scan()["validateSingleAction:violations"]

		Expect(flagged.confidence).To(Equal("low"))
		Expect(flagged.advice).NotTo(BeEmpty())
		Expect(flagged.advice).To(ContainSubstring("temporal coupling"))
		Expect(issue268Return.MatchString(flagged.advice)).To(BeFalse(), "a void function cannot return the value: %q", flagged.advice)
	})

	It("tells the issue's two functions apart: the void one is lower, the one that returns keeps today's confidence and gets the advice for a function that returns a value", func() {
		found := scan()

		Expect(found["collect:out"].confidence).To(Equal("low"))
		Expect(found["collectAndReturn:out"].confidence).To(Equal("medium"))
		Expect(found["collectAndReturn:out"].advice).To(Equal(issue268ReturnsAndWritesAdvice))
	})

	It("keeps a mutation of a readonly parameter at medium, with the advice for a write that is the only effect, since it contradicts the declared contract", func() {
		found := scan()["frozen:violations"]

		Expect(found.confidence).To(Equal("medium"))
		Expect(found.advice).To(Equal(issue268OnlyEffectAdvice))
	})
})
