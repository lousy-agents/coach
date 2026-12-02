package main

import (
	"os"
	"path/filepath"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const noPolicyTypeScriptHint = "coach codesignal: this scan checked files one by one. It did not analyze the TypeScript project because no project policy was found. Next, in a terminal: coach codesignal --baseline --project-language typescript --suggest-project-config (it asks you to review and approve a policy). Then commit .lousy-agents/coach.json and rerun: coach codesignal --baseline"

// A TypeScript repository with no project policy gets the next step on stderr after the report. The exit code is unchanged
// (message-only). A Go repository, a repository that has a policy, and one with no tracked TypeScript source (.ts, .tsx, .mts or .cts, not a declaration file) get no such line.
// The rows run with the CI environment variable removed, so they test the hint itself rather than CI's suppression of it;
// one row pins that suppression.
var _ = Describe("A baseline scan of a TypeScript repository with no project policy names the next step on stderr", func() {
	typeScriptRepo := func(extra map[string]string) string {
		repo := newTempGitRepo()
		commitFile(repo, "package.json", `{"name":"example","version":"1.0.0"}`+"\n")
		commitFile(repo, "tsconfig.json", `{"compilerOptions":{}}`+"\n")
		commitFile(repo, "src/a.ts", "export const A = 1;\n")
		for name, contents := range extra {
			commitFile(repo, name, contents)
		}
		return repo
	}

	envWithoutCI := func() []string {
		var env []string
		for _, entry := range os.Environ() {
			if !strings.HasPrefix(entry, "CI=") {
				env = append(env, entry)
			}
		}
		return env
	}

	// The hint is printed only on an interactive terminal, so these rows attach one.
	runHintScan := func(repo string, extraArgs ...string) (stdout, stderr []byte, exitCode int) {
		args := append([]string{"codesignal", "--baseline"}, extraArgs...)
		stdout, stderr, _, exitCode = runCoachBinaryWithControllingTerminal(commandPath, repo, envWithoutCI(), "", args...)
		return stdout, stderr, exitCode
	}

	stderrLines := func(stderr []byte) []string {
		return strings.Split(strings.TrimRight(string(stderr), "\n"), "\n")
	}

	It("prints the next-step line on stderr, once, and exits 0", func() {
		repo := typeScriptRepo(nil)

		_, stderr, exitCode := runHintScan(repo)

		Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
		Expect(stderrLines(stderr)).To(ContainElement(noPolicyTypeScriptHint), "stderr: %s", stderr)
	})

	It("prints the same one line, once, every time it fires", func() {
		repo := typeScriptRepo(nil)

		_, stderr, _ := runHintScan(repo)

		Expect(strings.Count(string(stderr), noPolicyTypeScriptHint)).To(Equal(1), "stderr: %s", stderr)
	})

	It("is text-only: a JSON scan prints no hint on stdout or stderr, and exits 0 as it would without the hint", func() {
		repo := typeScriptRepo(nil)

		stdout, stderr, exitCode := runHintScan(repo, "--format=json")

		Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
		Expect(string(stdout)).NotTo(ContainSubstring("no project policy was found"), "stdout is the JSON report only")
		Expect(string(stderr)).NotTo(ContainSubstring("no project policy was found"), "stderr: %s", stderr)
	})

	It("never fires on the self-review hook's path, a --worktree JSON scan", func() {
		repo := typeScriptRepo(nil)

		_, stderr, _ := runCoachBinary(commandPath, repo, envWithoutCI(), "codesignal", "--worktree", "--no-interactive", "--fail-on-incomplete-coverage", "--format", "json")

		Expect(string(stderr)).NotTo(ContainSubstring("no project policy was found"), "stderr: %s", stderr)
	})

	DescribeTable("prints no such line in these cases",
		func(build func() string) {
			repo := build()

			_, stderr, _ := runHintScan(repo)

			Expect(string(stderr)).NotTo(ContainSubstring("no project policy was found"), "stderr: %s", stderr)
		},
		Entry("a Go repository with no policy", func() string {
			repo := newTempGitRepo()
			commitFile(repo, "go.mod", goModuleFile)
			commitFile(repo, "pkg/a/a.go", "package a\n\nfunc A() {}\n")
			return repo
		}),
		Entry("a TypeScript repository that has a project policy", func() string {
			return typeScriptRepo(map[string]string{coachConfigPath: `{"schema_version":"1","roots":["."]}` + "\n"})
		}),
		Entry("a repository whose only TypeScript-family sources are not .ts or .tsx", func() string {
			repo := newTempGitRepo()
			commitFile(repo, "package.json", `{"name":"example","version":"1.0.0"}`+"\n")
			commitFile(repo, "src/a.js", "module.exports = 1;\n")
			return repo
		}),
	)

	It("prints no hint when the policy is committed at HEAD but missing on disk, because the report already warns about it", func() {
		repo := typeScriptRepo(map[string]string{coachConfigPath: `{"schema_version":"1","roots":["."]}` + "\n"})
		Expect(os.Remove(filepath.Join(repo, coachConfigPath))).To(Succeed())

		stdout, stderr, _ := runHintScan(repo)

		Expect(string(stdout)).To(ContainSubstring("committed at HEAD and absent on disk"), "the report warns about the missing policy: stdout: %s", stdout)
		Expect(string(stderr)).NotTo(ContainSubstring("no project policy was found"), "the hint would contradict the warning: stderr: %s", stderr)
	})

	It("prints the same line under --no-interactive, which says the next step needs a terminal", func() {
		repo := typeScriptRepo(nil)

		_, stderr, exitCode := runHintScan(repo, "--no-interactive")

		Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
		Expect(stderrLines(stderr)).To(ContainElement(noPolicyTypeScriptHint), "stderr: %s", stderr)
	})

	It("prints the same line under a CI environment variable", func() {
		repo := typeScriptRepo(nil)

		_, stderr, _, exitCode := runCoachBinaryWithControllingTerminal(commandPath, repo, append(envWithoutCI(), "CI=true"), "", "codesignal", "--baseline")

		Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
		Expect(stderrLines(stderr)).To(ContainElement(noPolicyTypeScriptHint), "stderr: %s", stderr)
	})

	It("prints the same line with no controlling terminal and CI unset, as a pipeline run would", func() {
		repo := typeScriptRepo(nil)

		_, stderr, exitCode := runCoachBinary(commandPath, repo, envWithoutCI(), "codesignal", "--baseline")

		Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
		Expect(stderrLines(stderr)).To(ContainElement(noPolicyTypeScriptHint), "stderr: %s", stderr)
	})

	It("prints no hint for a text --base scan of the same repository (a control for the baseline clause)", func() {
		repo := typeScriptRepo(nil)

		_, stderr, _, _ := runCoachBinaryWithControllingTerminal(commandPath, repo, envWithoutCI(), "", "codesignal", "--base", "HEAD~1")

		Expect(string(stderr)).NotTo(ContainSubstring("no project policy was found"), "stderr: %s", stderr)
	})

	It("prints the hint for a repository whose only TypeScript sources are .tsx (a control for the .tsx suffix)", func() {
		repo := newTempGitRepo()
		commitFile(repo, "package.json", `{"name":"example","version":"1.0.0"}`+"\n")
		commitFile(repo, "tsconfig.json", `{"compilerOptions":{}}`+"\n")
		commitFile(repo, "src/page.tsx", "export default function Page() {\n  return null;\n}\n")

		_, stderr, _ := runHintScan(repo)

		Expect(stderrLines(stderr)).To(ContainElement(noPolicyTypeScriptHint), "stderr: %s", stderr)
	})
})
