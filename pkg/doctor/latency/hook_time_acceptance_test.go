package latency_test

import (
	"fmt"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("how long a hook takes that makes the check before an edit, in a process of its own", Ordered, ContinueOnFailure, Label(wallTime), func() {
	var project, hook string

	BeforeAll(func() {
		if !*timeCalls {
			Skip("mise run doctor-latency times the calls")
		}
		project = GinkgoT().TempDir()
		Expect(madeRepository(mediumRepository).writeTo(project)).To(Succeed())
		hook = buildHook("example_overlay_test.go")
	})

	asked := func(name, content string, expected func(hookAnswer) bool) func() error {
		call := toolCall("PreToolUse", project, name, content)
		return func() error {
			if answer := askHook(hook, project, call); !expected(answer) {
				return fmt.Errorf("the hook answered %+v", answer)
			}
			return nil
		}
	}

	It("keeps its budget", Label(enforced), func() {
		heldToBudget[theHook] = true
		taken := timedAgainstBudget(theHook, hookBudget, asked("CLAUDE.md", brokenInstructions, hookAnswer.stopsTheEdit))

		if !taken.isWithin(hookBudget.limit()) {
			// The profiler of this process sees nothing of the hook's, so it profiles the same check here.
			sameCheck := pendingEdit("CLAUDE.md", brokenInstructions).timedOnDisk(project)
			failOver(theHook, hookBudget, taken, profileOf(theHook, sameCheck))
		}
	})

	DescribeTable("is reported for each kind of file, and fails nothing yet (#1516)", func(file editedFile) {
		answers := func(a hookAnswer) bool { return a.stopsTheEdit() || a.letsItGoOn() }

		taken, err := timed(timedRuns, asked(file.path, file.contentOnDisk(project), answers))
		Expect(err).NotTo(HaveOccurred())
		GinkgoWriter.Printf("%s with an import added to %s: %s; %s\n", hookOfExample, file.kind, taken, notHeld(taken))
	}, entriesOfFiles(editedFiles))
})

// notHeld says of a hook's times that nothing holds them to the limit, and whether they are over it.
func notHeld(taken sample) string {
	if taken.isWithin(hookBudget.limit()) {
		return "reported only"
	}
	return fmt.Sprintf("reported only, and OVER %.0f ms (#1516)", milliseconds(hookBudget.limit()))
}

func entriesOfFiles(files []editedFile) []TableEntry {
	var entries []TableEntry
	for _, file := range files {
		entries = append(entries, Entry(file.kind, file))
	}
	return entries
}
