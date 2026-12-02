//go:build unix

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/pkg/codesignal"
)

// A repository the scan is pointed at supplies the files it reads by path. None of them may make the scan run out of
// memory, block, or read a file outside the repository, and a file that is not safe to read is named and leaves the
// project coverage incomplete (#1178).
const untrustedReadLimit = 30 * time.Second

type untrustedRun struct {
	report   *codesignal.Report
	stdout   []byte
	stderr   []byte
	exitCode int
	timedOut bool
}

// runUntrusted runs the built coach with a memory cap, so an unbounded read is a failed run and not a dead host, and
// kills it when it has not returned within untrustedReadLimit.
func runUntrusted(repo string, args ...string) untrustedRun {
	GinkgoHelper()
	ctx, cancel := context.WithTimeout(context.Background(), untrustedReadLimit)
	defer cancel()
	command := exec.CommandContext(ctx, "sh", append([]string{"-c", `ulimit -v 4000000; exec "$0" "$@"`, commandPath}, args...)...)
	command.Dir = repo
	command.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	command.Cancel = func() error { return syscall.Kill(-command.Process.Pid, syscall.SIGKILL) }
	var stdout, stderr bytes.Buffer
	command.Stdout, command.Stderr = &stdout, &stderr
	err := command.Run()
	run := untrustedRun{stdout: stdout.Bytes(), stderr: stderr.Bytes(), timedOut: ctx.Err() != nil}
	if exitErr, ok := err.(*exec.ExitError); ok {
		run.exitCode = exitErr.ExitCode()
	}
	if !run.timedOut && run.exitCode != 2 {
		run.report = &codesignal.Report{}
		_ = json.Unmarshal(stdout.Bytes(), run.report)
	}
	return run
}

func untrustedCheckout(target, shape string) string {
	GinkgoHelper()
	outside := filepath.Join(GinkgoT().TempDir(), "outside.json")
	Expect(os.WriteFile(outside, []byte(`{"devDependencies":{"typescript":"0.0.0"}}`), 0o644)).To(Succeed())

	repo := newTempGitRepo()
	commitFiles(repo, map[string]string{
		"package.json":  tsRootPackageJSON(""),
		"tsconfig.json": `{"include":["src"]}`,
		"src/a.ts":      "export const a = 1;\n",
		"project.json":  tsExtendsDirectoryPolicy,
	})
	path := filepath.Join(repo, target)
	Expect(os.Remove(path)).To(Succeed())
	switch shape {
	case "a symlink to /dev/zero":
		Expect(os.Symlink("/dev/zero", path)).To(Succeed())
	case "a symlink to a file outside the repository":
		Expect(os.Symlink(outside, path)).To(Succeed())
	case "a file over 1 MiB":
		Expect(os.WriteFile(path, []byte(`{"pad":"`+strings.Repeat("x", 2<<20)+`"}`), 0o644)).To(Succeed())
	}
	runGitInRepo(repo, "add", "-A")
	runGitInRepo(repo, "commit", "-q", "--allow-empty", "-m", "replace "+target)
	if shape == "a FIFO" {
		Expect(syscall.Mkfifo(path, 0o644)).To(Succeed())
	}
	installRealTypescriptCompiler(repo, true)
	Expect(os.WriteFile(filepath.Join(repo, "src/a.ts"), []byte("export const a = 2;\n"), 0o644)).To(Succeed())
	return repo
}

func diagnosticsNaming(report *codesignal.Report, file string) []string {
	var named []string
	for _, diagnostic := range report.Diagnostics {
		if strings.Contains(diagnostic.Message, file) || strings.Contains(diagnostic.Path, file) {
			named = append(named, diagnostic.Kind)
		}
	}
	if report.ProjectCoverage != nil {
		for _, diagnostic := range report.ProjectCoverage.Diagnostics {
			if strings.Contains(diagnostic.Message, file) || strings.Contains(diagnostic.Path, file) {
				named = append(named, diagnostic.Code)
			}
		}
	}
	return named
}

var _ = Describe("coach codesignal reads the files a repository supplies without being hurt by them (#1178)", Label("ts-project-backend"), func() {
	BeforeEach(skipWithoutRealTypeScriptCompiler)

	DescribeTable("a root package.json that is not safe to read is named, and the scan returns with the project coverage incomplete",
		func(shape, mode string) {
			repo := untrustedCheckout("package.json", shape)

			run := runUntrusted(repo, "codesignal", "--"+mode, "--project-config", "project.json", "--project-language", "typescript", "--no-interactive", "--format=json")

			Expect(run.timedOut).To(BeFalse(), "the scan did not return within %s", untrustedReadLimit)
			Expect(run.exitCode).NotTo(Equal(2), "the scan crashed: %.300s", run.stderr)
			Expect(run.report).NotTo(BeNil())
			Expect(run.report.ProjectCoverage).NotTo(BeNil(), "stdout: %.300s", run.stdout)
			Expect(run.report.ProjectCoverage.Complete).To(BeFalse(), "a package.json that was not read is not a complete scan")
			Expect(diagnosticsNaming(run.report, "package.json")).NotTo(BeEmpty(), "nothing names package.json, got %+v", run.report.Diagnostics)
		},
		Entry("--baseline, a symlink to /dev/zero", "a symlink to /dev/zero", "baseline"),
		Entry("--worktree, a symlink to /dev/zero", "a symlink to /dev/zero", "worktree"),
		Entry("--baseline, a symlink to a file outside the repository", "a symlink to a file outside the repository", "baseline"),
		Entry("--worktree, a symlink to a file outside the repository", "a symlink to a file outside the repository", "worktree"),
		Entry("--baseline, a FIFO", "a FIFO", "baseline"),
		Entry("--worktree, a FIFO", "a FIFO", "worktree"),
		Entry("--baseline, a file over 1 MiB", "a file over 1 MiB", "baseline"),
		Entry("--worktree, a file over 1 MiB", "a file over 1 MiB", "worktree"),
	)

	DescribeTable("SIGTERM and SIGINT end a scan that has a FIFO in the checkout promptly",
		func(signal syscall.Signal) {
			repo := untrustedCheckout("package.json", "a FIFO")
			command := exec.Command("sh", "-c", `ulimit -v 4000000; exec "$0" "$@"`, commandPath, "codesignal", "--worktree", "--project-config", "project.json", "--project-language", "typescript", "--no-interactive", "--format=json")
			command.Dir = repo
			command.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
			Expect(command.Start()).To(Succeed())
			DeferCleanup(func() { _ = syscall.Kill(-command.Process.Pid, syscall.SIGKILL) })
			time.Sleep(1 * time.Second)
			_ = syscall.Kill(command.Process.Pid, signal)

			done := make(chan struct{})
			go func() { _ = command.Wait(); close(done) }()
			Eventually(done, 10*time.Second).Should(BeClosed(), "the scan was still running 10 s after %s", signal)
		},
		Entry("SIGTERM", syscall.SIGTERM),
		Entry("SIGINT", syscall.SIGINT),
	)
})
