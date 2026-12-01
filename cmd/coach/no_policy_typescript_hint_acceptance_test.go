package main

import (
	"os"
	"path/filepath"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const noPolicyTypeScriptHint = "coach codesignal: this scan checked files one by one; it did not analyse the TypeScript project, because no project policy was found. Next: coach codesignal --baseline --project-language typescript --suggest-project-config"

// A TypeScript repository with no project policy gets the next step on stderr after the report. The exit code is unchanged
// (message-only). A Go repository, a repository that has a policy, and one with no tracked .ts or .tsx file get no such line.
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

	stderrLines := func(stderr []byte) []string {
		return strings.Split(strings.TrimRight(string(stderr), "\n"), "\n")
	}

	It("prints the next-step line on stderr, once, and exits 0", func() {
		repo := typeScriptRepo(nil)

		_, stderr, exitCode := runCoachCodesignalBaselineRaw(repo)

		Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
		Expect(stderrLines(stderr)).To(ContainElement(noPolicyTypeScriptHint), "stderr: %s", stderr)
	})

	It("prints the same one line, once, every time it fires", func() {
		repo := typeScriptRepo(nil)

		_, stderr, _ := runCoachCodesignalBaselineRaw(repo)

		Expect(strings.Count(string(stderr), noPolicyTypeScriptHint)).To(Equal(1), "stderr: %s", stderr)
	})

	It("is text-only: a JSON scan prints no hint on stdout or stderr, and exits 0 as it would without the hint", func() {
		repo := typeScriptRepo(nil)

		stdout, stderr, exitCode := runCoachCodesignalBaselineRaw(repo, "--format=json")

		Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
		Expect(string(stdout)).NotTo(ContainSubstring("no project policy was found"), "stdout is the JSON report only")
		Expect(string(stderr)).NotTo(ContainSubstring("no project policy was found"), "stderr: %s", stderr)
	})

	It("never fires on the self-review hook's path, a --worktree JSON scan", func() {
		repo := typeScriptRepo(nil)

		_, stderr, _ := runCoachBinary(commandPath, repo, nil, "codesignal", "--worktree", "--no-interactive", "--fail-on-incomplete-coverage", "--format", "json")

		Expect(string(stderr)).NotTo(ContainSubstring("no project policy was found"), "stderr: %s", stderr)
	})

	DescribeTable("prints no such line in these cases",
		func(build func() string) {
			repo := build()

			_, stderr, _ := runCoachCodesignalBaselineRaw(repo)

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

		stdout, stderr, _ := runCoachCodesignalBaselineRaw(repo)

		Expect(string(stdout)).To(ContainSubstring("committed at HEAD and absent on disk"), "the report warns about the missing policy: stdout: %s", stdout)
		Expect(string(stderr)).NotTo(ContainSubstring("no project policy was found"), "the hint would contradict the warning: stderr: %s", stderr)
	})

	It("prints no hint under --no-interactive, where the step it names would exit 2", func() {
		repo := typeScriptRepo(nil)

		_, stderr, exitCode := runCoachCodesignalBaselineRaw(repo, "--no-interactive")

		Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
		Expect(string(stderr)).NotTo(ContainSubstring("no project policy was found"), "stderr: %s", stderr)
	})

	It("prints no hint for a text --base scan of the same repository (a control for the baseline clause)", func() {
		repo := typeScriptRepo(nil)

		_, stderr, _ := runCoachCodesignalRaw(repo, "HEAD~1")

		Expect(string(stderr)).NotTo(ContainSubstring("no project policy was found"), "stderr: %s", stderr)
	})

	It("prints the hint for a repository whose only TypeScript sources are .tsx (a control for the .tsx suffix)", func() {
		repo := newTempGitRepo()
		commitFile(repo, "package.json", `{"name":"example","version":"1.0.0"}`+"\n")
		commitFile(repo, "tsconfig.json", `{"compilerOptions":{}}`+"\n")
		commitFile(repo, "src/page.tsx", "export default function Page() {\n  return null;\n}\n")

		_, stderr, _ := runCoachCodesignalBaselineRaw(repo)

		Expect(strings.Split(strings.TrimRight(string(stderr), "\n"), "\n")).To(ContainElement(noPolicyTypeScriptHint), "stderr: %s", stderr)
	})
})
