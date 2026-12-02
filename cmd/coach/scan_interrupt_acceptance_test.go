//go:build unix

package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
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
		if slices.Contains(strings.Split(string(cmdline), "\x00"), analyzerTestHookFlagPrefix+analyzerTestHookHang) {
			pids = append(pids, pid)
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

	DescribeTable("leaves no analyzer running when SIGINT or SIGTERM reaches coach's process group, and coach still ends by that signal", expectInterruptedScanStopsTheAnalyzer,
		Entry("a repository baseline, SIGINT", baselineScanArguments, syscall.SIGINT),
		Entry("a repository baseline, SIGTERM", baselineScanArguments, syscall.SIGTERM),
		Entry("a diff against a base revision, SIGINT", diffScanArguments, syscall.SIGINT),
	)
})

func scanCommonArguments(mode ...string) []string {
	return append(mode, "--project-config", "project.json", "--project-language", "typescript", "--format=json", "--no-interactive")
}

func expectInterruptedScanStopsTheAnalyzer(scanArguments func(repo string) []string, interrupt syscall.Signal) {
	repo := newTempGitRepo()
	commitRealTSLayerFixture(repo, realTypescriptVersion())
	installRealTypescriptCompiler(repo, true)
	coach := buildTestHookCoach(analyzerTestHookHang, false)
	arguments := scanArguments(repo)

	var stdout, stderr bytes.Buffer
	command := exec.Command(coach, append([]string{"codesignal"}, arguments...)...)
	command.Dir = repo
	command.Stdout = &stdout
	command.Stderr = &stderr
	command.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	ExpectWithOffset(1, command.Start()).To(Succeed())
	DeferCleanup(killScanAndAnalyzers, command)
	finished := make(chan error, 1)
	go func() { finished <- command.Wait() }()

	EventuallyWithOffset(1, hungAnalyzerPIDs, 60*time.Second, 100*time.Millisecond).ShouldNot(BeEmpty(), "the hung analyzer is running before the interrupt")
	ExpectWithOffset(1, syscall.Kill(-command.Process.Pid, interrupt)).To(Succeed())

	EventuallyWithOffset(1, finished, 15*time.Second).Should(Receive(), func() string { return "coach ends after the interrupt; stderr: " + stderr.String() })
	status, ok := command.ProcessState.Sys().(syscall.WaitStatus)
	ExpectWithOffset(1, ok).To(BeTrue())
	ExpectWithOffset(1, status.Signaled()).To(BeTrue(), "coach ends by the signal, as it does when nothing handles it; stderr: %s", stderr.String())
	ExpectWithOffset(1, status.Signal()).To(Equal(interrupt))
	EventuallyWithOffset(1, hungAnalyzerPIDs, 5*time.Second, 100*time.Millisecond).Should(BeEmpty(), "the analyzer outlived the interrupted scan")
}

func baselineScanArguments(string) []string { return scanCommonArguments("--baseline") }

func diffScanArguments(repo string) []string {
	commitFile(repo, "src/added_after_the_base.ts", "export const added = 1;\n")
	return scanCommonArguments("--base", "HEAD~1")
}

func killScanAndAnalyzers(command *exec.Cmd) {
	_ = syscall.Kill(-command.Process.Pid, syscall.SIGKILL)
	for _, pid := range hungAnalyzerPIDs() {
		_ = syscall.Kill(pid, syscall.SIGKILL)
	}
}
