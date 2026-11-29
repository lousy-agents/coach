package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/pkg/codesignal"
)

// Two adjacent functions that each write through a parameter are two state.hidden_input_mutation signals with their
// own subjects (#994), so a changed flag that follows the lines a scan read can be asserted for one function and not
// the other. The density rules report a file once, so their rows can say only that the file changed.
const (
	adjacentMutators = "package model\n\ntype T struct{ F, G int }\n\nfunc SetA(x *T) {\n\tx.F = 1\n}\n\nfunc SetB(x *T) {\n\tx.G = 1\n}\n"
	// consecutiveMutators puts the two writes on consecutive lines, so a changed range that is one line too long at
	// either end reaches the other function's write.
	consecutiveMutators = "package model\n\ntype T struct{ F, G int }\n\nfunc SetA(x *T) { x.F = 1 }\nfunc SetB(x *T) { x.G = 1 }\n"
	mutatorsHelper      = "\nfunc Helper() int {\n\treturn 1\n}\n"
	mutatorPath         = "pkg/model/m.go"
)

func withSetAEdited(source string) string { return strings.Replace(source, "x.F = 1", "x.F = 22", 1) }

// mutationByFunction reads each hidden-input signal of path by its subject.
func mutationByFunction[V any](report codesignal.Report, path string, value func(codesignal.Signal) V) map[string]V {
	found := map[string]V{}
	for _, signal := range report.Signals {
		if signal.RuleID == hiddenInputMutationRuleID && signal.Path == path {
			found[signal.Subject] = value(signal)
		}
	}
	return found
}

func changedFlag(signal codesignal.Signal) bool { return signal.Changed }

func lifecycleOf(signal codesignal.Signal) codesignal.Lifecycle { return signal.Lifecycle }

func scanDiff(repo, base string, extra ...string) codesignal.Report {
	GinkgoHelper()
	stdout, stderr, exitCode := runCoachCodesignalRaw(repo, base, append([]string{"--format=json"}, extra...)...)
	Expect(exitCode).To(BeElementOf(0, 3), "stderr: %s", stderr)
	return *decodeCoachReport(stdout)
}

func scanBaseline(repo string, extra ...string) codesignal.Report {
	GinkgoHelper()
	stdout, stderr, exitCode := runCoachCodesignalBaselineRaw(repo, append([]string{"--format=json"}, extra...)...)
	Expect(exitCode).To(BeElementOf(0, 3), "stderr: %s", stderr)
	return *decodeCoachReport(stdout)
}

func writeCRLFOnDisk(repo, contents string) {
	GinkgoHelper()
	target := filepath.Join(repo, mutatorPath)
	Expect(os.MkdirAll(filepath.Dir(target), 0o755)).To(Succeed())
	Expect(os.WriteFile(target, []byte(strings.ReplaceAll(contents, "\n", "\r\n")), 0o644)).To(Succeed())
}

var _ = Describe("coach codesignal --worktree marks the function that was edited, and not its neighbour (#261)", func() {
	bothUnchanged := map[string]bool{"SetA:x": false, "SetB:x": false}

	Describe("in a checkout that uses CRLF", func() {
		crlfCheckout := func() string {
			repo := newTempGitRepo()
			runGitInRepo(repo, "config", "core.autocrlf", "true")
			commitFile(repo, "go.mod", goModuleFile)
			writeCRLFOnDisk(repo, adjacentMutators+mutatorsHelper)
			runGitInRepo(repo, "add", "--", mutatorPath)
			runGitInRepo(repo, "commit", "-q", "-m", "add m.go")
			return repo
		}

		It("marks the edited function only", func() {
			repo := crlfCheckout()
			writeCRLFOnDisk(repo, withSetAEdited(adjacentMutators+mutatorsHelper))

			report := scanDiff(repo, "HEAD", "--worktree")

			Expect(mutationByFunction(report, mutatorPath, changedFlag)).To(Equal(map[string]bool{"SetA:x": true, "SetB:x": false}))
		})

		It("marks neither function when the edit is in another function", func() {
			repo := crlfCheckout()
			writeCRLFOnDisk(repo, adjacentMutators+strings.Replace(mutatorsHelper, "return 1", "return 2", 1))

			report := scanDiff(repo, "HEAD", "--worktree")

			Expect(mutationByFunction(report, mutatorPath, changedFlag)).To(Equal(bothUnchanged), "CRLF endings are not an edit")
		})
	})

	Describe("when a clean filter would hide the edit from git", func() {
		It("marks the function edited on disk, and not the other", func() {
			scripts := GinkgoT().TempDir()
			repo := newTempGitRepo()
			commitFile(repo, "go.mod", goModuleFile)
			base := commitFile(repo, mutatorPath, adjacentMutators)
			commitFile(repo, "pkg/model/seed.go", "package model\n")
			committed := filepath.Join(scripts, "committed.go")
			Expect(os.WriteFile(committed, []byte(adjacentMutators), 0o644)).To(Succeed())
			Expect(os.WriteFile(filepath.Join(repo, ".git/info/attributes"), []byte(mutatorPath+" filter=probe\n"), 0o644)).To(Succeed())
			runGitInRepo(repo, "config", "filter.probe.clean", "cat "+committed)
			overwriteOnDisk(repo, mutatorPath, withSetAEdited(adjacentMutators))

			report := scanDiff(repo, base, "--worktree")

			Expect(mutationByFunction(report, mutatorPath, changedFlag)).To(Equal(map[string]bool{"SetA:x": true, "SetB:x": false}))
		})
	})

	Describe("when git colors its diff output", func() {
		It("marks the function a committed diff edited, and not the other", func() {
			repo := newTempGitRepo()
			commitFile(repo, "go.mod", goModuleFile)
			base := commitFile(repo, mutatorPath, adjacentMutators)
			commitFile(repo, mutatorPath, withSetAEdited(adjacentMutators))
			runGitInRepo(repo, "config", "color.diff", "always")

			report := scanDiff(repo, base)

			Expect(mutationByFunction(report, mutatorPath, changedFlag)).To(Equal(map[string]bool{"SetA:x": true, "SetB:x": false}))
		})
	})

	DescribeTable("when the two functions are one-line functions on consecutive lines",
		func(oldWrite, newWrite string, want map[string]bool) {
			repo := newTempGitRepo()
			commitFile(repo, "go.mod", goModuleFile)
			base := commitFile(repo, mutatorPath, consecutiveMutators)
			overwriteOnDisk(repo, mutatorPath, strings.Replace(consecutiveMutators, oldWrite, newWrite, 1))

			report := scanDiff(repo, base, "--worktree")

			Expect(mutationByFunction(report, mutatorPath, changedFlag)).To(Equal(want))
		},
		Entry("an edit on the first function's line marks it, and not the line below", "x.F = 1", "x.F = 22", map[string]bool{"SetA:x": true, "SetB:x": false}),
		Entry("an edit on the second function's line marks it, and not the line above", "x.G = 1", "x.G = 22", map[string]bool{"SetA:x": false, "SetB:x": true}),
	)

	Describe("when the working tree adds a function after the committed range", func() {
		It("marks the added function, and not the committed one", func() {
			repo := newTempGitRepo()
			commitFile(repo, "go.mod", goModuleFile)
			committed := "package model\n\ntype T struct{ F, G int }\n\nfunc SetA(x *T) {\n\tx.F = 1\n}\n"
			base := commitFile(repo, mutatorPath, committed)
			commitFile(repo, mutatorPath, committed+"\n// committed edit\n")
			overwriteOnDisk(repo, mutatorPath, adjacentMutators+"\n// committed edit\n")

			report := scanDiff(repo, base, "--worktree")

			Expect(mutationByFunction(report, mutatorPath, changedFlag)).To(Equal(map[string]bool{"SetA:x": false, "SetB:x": true}))
		})
	})

	Describe("with a new file", func() {
		It("marks every function of an untracked file, and none of a committed file the range left alone", func() {
			repo := newTempGitRepo()
			commitFile(repo, "go.mod", goModuleFile)
			commitFile(repo, "pkg/model/stable.go", adjacentMutators)
			base := commitFile(repo, "pkg/model/seed.go", "package model\n")
			commitFile(repo, "pkg/model/stable.go", adjacentMutators+"\n// committed edit below the functions\n")
			writeUntrackedFile(repo, "pkg/model/fresh.go", strings.Replace(adjacentMutators, "type T", "type U", 1))

			report := scanDiff(repo, base, "--worktree")

			Expect(mutationByFunction(report, "pkg/model/fresh.go", changedFlag)).To(Equal(map[string]bool{"SetA:x": true, "SetB:x": true}))
			Expect(mutationByFunction(report, "pkg/model/stable.go", changedFlag)).To(Equal(bothUnchanged))
		})
	})

	Describe("when a path is staged and edited again", func() {
		It("reports the functions of the bytes on disk, not of the staged or committed version", func() {
			staged := "package model\n\ntype T struct{ F, G int }\n\nfunc SetX(x *T) {\n\tx.F = 1\n}\n\nfunc SetY(x *T) {\n\tx.G = 1\n}\n"
			repo := newTempGitRepo()
			commitFile(repo, "go.mod", goModuleFile)
			commitFile(repo, mutatorPath, "package model\n")
			stageWorktreeFile(repo, mutatorPath, staged)
			modifyTrackedFile(repo, mutatorPath, adjacentMutators)
			expectDirtyPorcelain(repo, "MM "+mutatorPath)

			report := scanBaseline(repo, "--worktree")

			Expect(mutationByFunction(report, mutatorPath, changedFlag)).To(HaveLen(2))
			Expect(mutationByFunction(report, mutatorPath, changedFlag)).To(HaveKey("SetA:x"))
			Expect(mutationByFunction(report, mutatorPath, changedFlag)).To(HaveKey("SetB:x"))
		})
	})

	Describe("when a file the committed range removed is written again on disk", func() {
		It("reads the functions it kept as existing and the one it added as introduced", func() {
			repo := newTempGitRepo()
			commitFile(repo, "go.mod", goModuleFile)
			base := commitFile(repo, mutatorPath, "package model\n\ntype T struct{ F, G int }\n\nfunc SetA(x *T) {\n\tx.F = 1\n}\n")
			removeFile(repo, mutatorPath)
			writeUntrackedFile(repo, mutatorPath, adjacentMutators)
			expectDirtyPorcelain(repo, fmt.Sprintf("?? %s", mutatorPath))

			report := scanDiff(repo, base, "--worktree")

			Expect(mutationByFunction(report, mutatorPath, lifecycleOf)).To(Equal(map[string]codesignal.Lifecycle{
				"SetA:x": "existing", "SetB:x": "introduced",
			}))
		})
	})
})
