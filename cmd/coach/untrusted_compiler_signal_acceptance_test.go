//go:build unix

package main

import (
	"os/exec"
	"syscall"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// The analyzer is a node child in a process group of its own, so a signal to coach does not reach it. The context the
// signal cancels has to kill it, and the grace period of scan_interrupt.go, held by that file's unit specs, is the
// backstop for a call that ignores the context (#1178). The analyzer is made to hang by a test build: coach runs its
// own copy of the compiler and checks every file of it before use, so no file a fixture could plant blocks a scan.
var _ = Describe("a signal ends a scan whose compiler cannot be read (#1178)", Label("ts-project-backend"), func() {
	BeforeEach(skipWithoutRealTypeScriptCompiler)

	DescribeTable("SIGTERM and SIGINT end a --worktree scan within a second",
		func(signal syscall.Signal) {
			repo := newTempGitRepo()
			commitFiles(repo, map[string]string{
				"package.json":  tsRootPackageJSON(""),
				"tsconfig.json": `{"include":["src"]}`,
				"src/a.ts":      "export const a = 1;\n",
				"project.json":  tsExtendsDirectoryPolicy,
			})
			installRealTypescriptCompiler(repo, true)
			own, _ := ownCoachCompiler()
			command := exec.Command(buildTestHookCoach(analyzerTestHookHang, false), append([]string{"codesignal"}, scanCommonArguments("--worktree")...)...)
			command.Dir = repo
			command.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
			Expect(command.Start()).To(Succeed())
			DeferCleanup(killScanAndAnalyzers, command, own.CompilerDir)
			done := make(chan struct{})
			go func() { _ = command.Wait(); close(done) }()
			Eventually(func() []int { return hungAnalyzerPIDsOf(own.CompilerDir) }, time.Minute, 100*time.Millisecond).ShouldNot(BeEmpty(), "the hung analyzer is running before the signal")

			Expect(syscall.Kill(command.Process.Pid, signal)).To(Succeed())

			Eventually(done, time.Second).Should(BeClosed(), "the scan was still running 1 s after %s", signal)
			Eventually(func() []int { return hungAnalyzerPIDsOf(own.CompilerDir) }, 5*time.Second, 100*time.Millisecond).Should(BeEmpty(), "the analyzer outlived the scan")
		},
		Entry("SIGTERM", syscall.SIGTERM),
		Entry("SIGINT", syscall.SIGINT),
	)
})
