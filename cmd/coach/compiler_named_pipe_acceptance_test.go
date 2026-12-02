//go:build unix

package main

import (
	"os"
	"path/filepath"
	"syscall"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// A named pipe where a file of the compiler should be would block whatever opens it. The compiler is compared with the published
// package before anything is run, and a file that is not a regular file is refused by what it is, so the scan answers at once
// and does not wait on it (#1178).
var _ = Describe("a compiler holding a named pipe is refused without being opened (#1178)", Label("ts-project-backend"), func() {
	BeforeEach(skipWithoutRealTypeScriptCompiler)

	DescribeTable("the scan ends at once, and says the compiler is not the published package",
		func(mode string) {
			repo := newTempGitRepo()
			commitFiles(repo, map[string]string{
				"package.json":  tsRootPackageJSON(""),
				"tsconfig.json": `{"include":["src"]}`,
				"src/a.ts":      "export const a = 1;\n",
				"project.json":  tsExtendsDirectoryPolicy,
			})
			installRealTypescriptCompiler(repo, true)
			api := filepath.Join(repo, "node_modules/typescript/dist/api/sync/api.js")
			Expect(os.Remove(api)).To(Succeed())
			Expect(syscall.Mkfifo(api, 0o644)).To(Succeed())

			run := runUntrusted(repo, "codesignal", "--"+mode, "--project-config", "project.json", "--project-language", "typescript", "--no-interactive", "--format=json")

			Expect(run.timedOut).To(BeFalse(), "the scan waited on the named pipe for %s", untrustedReadLimit)
			Expect(string(run.stderr)).To(ContainSubstring("does not match the published"), "%.400s", run.stderr)
			Expect(run.exitCode).NotTo(BeZero())
		},
		Entry("--baseline", "baseline"),
		Entry("--worktree", "worktree"),
	)
})
