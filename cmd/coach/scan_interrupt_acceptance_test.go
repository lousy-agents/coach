//go:build unix

package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// hungAnalyzerPIDs are the processes started with the argv test hook that makes the TypeScript analyzer hang.
func hungAnalyzerPIDs() []int {
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return nil
	}
	var pids []int
	for _, entry := range entries {
		pid, err := strconv.Atoi(entry.Name())
		if err != nil {
			continue
		}
		cmdline, err := os.ReadFile(filepath.Join("/proc", entry.Name(), "cmdline"))
		if err != nil {
			continue
		}
		for _, argument := range strings.Split(string(cmdline), "\x00") {
			if argument == analyzerTestHookFlagPrefix+analyzerTestHookHang {
				pids = append(pids, pid)
			}
		}
	}
	return pids
}

var _ = Describe("a terminal interrupt during a TypeScript project scan stops the analyzer too (#1109)", Label("ts-project-backend"), func() {
	BeforeEach(func() {
		skipWithoutRealTypeScriptCompiler()
		if _, err := os.Stat("/proc/self/cmdline"); err != nil {
			Skip("the analyzer is found through /proc")
		}
	})

	It("leaves no analyzer running when SIGINT reaches coach's process group, and coach still ends by that signal", func() {
		repo := newTempGitRepo()
		commitRealTSLayerFixture(repo, realTypescriptVersion())
		installRealTypescriptCompiler(repo, true)
		coach := buildTestHookCoach(analyzerTestHookHang, false)

		var stdout, stderr bytes.Buffer
		command := exec.Command(coach, "codesignal", "--baseline", "--project-config", "project.json", "--project-language", "typescript", "--format=json", "--no-interactive")
		command.Dir = repo
		command.Stdout = &stdout
		command.Stderr = &stderr
		command.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
		Expect(command.Start()).To(Succeed())
		DeferCleanup(func() {
			_ = syscall.Kill(-command.Process.Pid, syscall.SIGKILL)
			for _, pid := range hungAnalyzerPIDs() {
				_ = syscall.Kill(pid, syscall.SIGKILL)
			}
		})
		finished := make(chan error, 1)
		go func() { finished <- command.Wait() }()

		Eventually(hungAnalyzerPIDs, 60*time.Second, 100*time.Millisecond).ShouldNot(BeEmpty(), "the hung analyzer is running before the interrupt")
		Expect(syscall.Kill(-command.Process.Pid, syscall.SIGINT)).To(Succeed())

		Eventually(finished, 15*time.Second).Should(Receive(), "coach ends after the interrupt; stderr: %s", stderr.String())
		status, ok := command.ProcessState.Sys().(syscall.WaitStatus)
		Expect(ok).To(BeTrue())
		Expect(status.Signaled()).To(BeTrue(), "coach ends by the signal, as it does when nothing handles it; stderr: %s", stderr.String())
		Expect(status.Signal()).To(Equal(syscall.SIGINT))
		Eventually(hungAnalyzerPIDs, 5*time.Second, 100*time.Millisecond).Should(BeEmpty(), "the analyzer outlived the interrupted scan")
	})
})
