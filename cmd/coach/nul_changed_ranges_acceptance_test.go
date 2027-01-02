package main

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// Git calls a file with a NUL near its start binary and prints no hunks for it (coach#1640).
var _ = Describe("coach codesignal --base for a TypeScript file holding a NUL character", func() {
	const nulFile = "export const sep = \"\x00\";\n"
	const addedFunction = `export function pick(a: number, b: number) {
  for (let i = 0; i < a; i++) {
    if (i > b) {
      for (let j = 0; j < i; j++) {
        if (j > b) {
          if (a > b && b > 0 || j === 1) {
            return j;
          }
        } else if (j === 2) {
          return i;
        }
      }
    }
  }
  return 0;
}
`

	DescribeTable("NUL-1: marks a function added to it as changed",
		func(uncommitted bool, args ...string) {
			repo := newTempGitRepo()
			base := commitFile(repo, "n.ts", nulFile)
			if uncommitted {
				writeWorktreeFile(repo, "n.ts", nulFile+addedFunction)
			} else {
				commitFile(repo, "n.ts", nulFile+addedFunction)
			}

			stdout, stderr, exitCode := runCoachCodesignalRaw(repo, base, append([]string{"--format=json"}, args...)...)

			Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
			var changed []bool
			for _, signal := range decodeCoachReport(stdout).Signals {
				if signal.Subject == "pick" {
					changed = append(changed, signal.Changed)
				}
			}
			Expect(changed).To(HaveExactElements(true))
		},
		Entry("--base", false),
		Entry("--worktree, on a committed change", false, "--worktree"),
		Entry("--worktree, on an uncommitted change", true, "--worktree"),
	)
})
