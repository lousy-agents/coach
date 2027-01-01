//go:build unix

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// The compiler is read by a node child the scan starts, so a compiler file that is a FIFO blocks the child and not the
// scan's own reads. A signal still has to end the scan: the context it cancels kills the child, and the grace period of
// scan_interrupt.go is the backstop for a call that ignores the context. No call reachable from a repository's files
// ignores it now that every config read is bounded, so this row ends by the cancelled context, well before the grace,
// and the grace itself is held by the unit specs of scan_interrupt.go (#1178).
var _ = Describe("a signal ends a scan whose compiler cannot be read (#1178)", Label("ts-project-backend"), func() {
	BeforeEach(skipWithoutRealTypeScriptCompiler)

	DescribeTable("SIGTERM and SIGINT end the scan within a second",
		func(signal syscall.Signal) {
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
			command := exec.Command("sh", "-c", `ulimit -v 4000000; exec "$0" "$@"`, commandPath, "codesignal", "--worktree", "--project-config", "project.json", "--project-language", "typescript", "--no-interactive", "--format=json")
			command.Dir = repo
			command.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
			Expect(command.Start()).To(Succeed())
			DeferCleanup(func() { _ = syscall.Kill(-command.Process.Pid, syscall.SIGKILL) })
			done := make(chan struct{})
			go func() { _ = command.Wait(); close(done) }()
			Consistently(done, 2*time.Second).ShouldNot(BeClosed(), "the scan returned before any signal: the compiler did not block it")

			_ = syscall.Kill(command.Process.Pid, signal)

			Eventually(done, time.Second).Should(BeClosed(), "the scan was still running 1 s after %s", signal)
		},
		Entry("SIGTERM", syscall.SIGTERM),
		Entry("SIGINT", syscall.SIGINT),
	)
})
