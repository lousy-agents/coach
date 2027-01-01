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

// hungAnalyzerPIDsOf are the processes started with the argv test hook that makes the TypeScript analyzer hang and
// handed the compiler under the given package directory. Parallel processes run other scans with the same hook, so
// the compiler, a copy each of these specs keeps in a cache of its own, is what tells this scan's analyzer from theirs, and it
// stays in the argv of an analyzer that outlives its scan.
func hungAnalyzerPIDsOf(compiler string) []int {
	dirs := []string{compiler}
	if resolved, err := filepath.EvalSymlinks(compiler); err == nil && resolved != compiler {
		dirs = append(dirs, resolved)
	}
	handedTheCompiler := func(arg string) bool {
		module, found := strings.CutPrefix(arg, "--compiler-module=")
		return found && slices.ContainsFunc(dirs, func(dir string) bool {
			return module == dir || strings.HasPrefix(module, dir+string(filepath.Separator))
		})
	}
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
		args := strings.Split(string(cmdline), "\x00")
		if slices.Contains(args, analyzerTestHookFlagPrefix+analyzerTestHookHang) && slices.ContainsFunc(args, handedTheCompiler) {
			pids = append(pids, pid)
		}
	}
	return pids
}

// startDecoyAnalyzer starts a process whose argv carries what the analyzer's does: the hang hook and the compiler it
// was handed, so the search for a scan's analyzer can be tried without node.
func startDecoyAnalyzer(compiler string) int {
	GinkgoHelper()
	decoy := exec.Command("sh", "-c", "sleep 600; exit 0", "--compiler-module="+compiler, analyzerTestHookFlagPrefix+analyzerTestHookHang)
	decoy.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	Expect(decoy.Start()).To(Succeed())
	DeferCleanup(func() {
		_ = syscall.Kill(-decoy.Process.Pid, syscall.SIGKILL)
		_, _ = decoy.Process.Wait()
	})
	return decoy.Process.Pid
}

var _ = Describe("finding the analyzer one interrupted scan started, when parallel processes run others", func() {
	BeforeEach(func() {
		if _, err := os.Stat("/proc/self/cmdline"); err != nil {
			Skip("the analyzer is found through /proc")
		}
	})

	It("counts the hung analyzer handed this scan's compiler and no hung analyzer another scan started", func() {
		compiler := filepath.Join(GinkgoT().TempDir(), "node_modules", "typescript")
		mine := startDecoyAnalyzer(compiler)
		theirs := startDecoyAnalyzer(filepath.Join(GinkgoT().TempDir(), "node_modules", "typescript"))

		Eventually(func() []int { return hungAnalyzerPIDsOf(compiler) }).Should(ContainElement(mine))
		Expect(hungAnalyzerPIDsOf(compiler)).NotTo(ContainElement(theirs))
	})
})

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
	own, _ := ownCoachCompiler()
	compiler := own.CompilerDir
	coach := buildTestHookCoach(analyzerTestHookHang, false)
	analyzers := func() []int { return hungAnalyzerPIDsOf(compiler) }
	arguments := scanArguments(repo)

	var stdout, stderr bytes.Buffer
	command := exec.Command(coach, append([]string{"codesignal"}, arguments...)...)
	command.Dir = repo
	command.Stdout = &stdout
	command.Stderr = &stderr
	command.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	ExpectWithOffset(1, command.Start()).To(Succeed())
	DeferCleanup(killScanAndAnalyzers, command, compiler)
	finished := make(chan error, 1)
	go func() { finished <- command.Wait() }()

	EventuallyWithOffset(1, analyzers, 60*time.Second, 100*time.Millisecond).ShouldNot(BeEmpty(), "the hung analyzer is running before the interrupt")
	ExpectWithOffset(1, syscall.Kill(-command.Process.Pid, interrupt)).To(Succeed())

	EventuallyWithOffset(1, finished, 15*time.Second).Should(Receive(), func() string { return "coach ends after the interrupt; stderr: " + stderr.String() })
	status, ok := command.ProcessState.Sys().(syscall.WaitStatus)
	ExpectWithOffset(1, ok).To(BeTrue())
	ExpectWithOffset(1, status.Signaled()).To(BeTrue(), "coach ends by the signal, as it does when nothing handles it; stderr: %s", stderr.String())
	ExpectWithOffset(1, status.Signal()).To(Equal(interrupt))
	EventuallyWithOffset(1, analyzers, 5*time.Second, 100*time.Millisecond).Should(BeEmpty(), "the analyzer outlived the interrupted scan")
}

func baselineScanArguments(string) []string { return scanCommonArguments("--baseline") }

func diffScanArguments(repo string) []string {
	commitFile(repo, "src/added_after_the_base.ts", "export const added = 1;\n")
	return scanCommonArguments("--base", "HEAD~1")
}

func killScanAndAnalyzers(command *exec.Cmd, compiler string) {
	_ = syscall.Kill(-command.Process.Pid, syscall.SIGKILL)
	for _, pid := range hungAnalyzerPIDsOf(compiler) {
		_ = syscall.Kill(pid, syscall.SIGKILL)
	}
}
