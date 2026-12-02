package main

import (
	"os"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// A non-interactive invocation, by the --no-interactive flag or a non-empty CI, never authors the policy a later scan
// reads, for Go as for TypeScript: an unattended run would otherwise write the policy that judges the code with no person
// reading it first (#1171).
var _ = Describe("coach codesignal --baseline --suggest-project-config refuses a non-interactive invocation for Go as for TypeScript (#1171)", func() {
	type invocation struct {
		language string
		terminal bool
		flags    []string
		env      []string
	}

	run := func(repo string, call invocation) (stdout, stderr []byte, exitCode int) {
		args := append([]string{"codesignal", "--baseline", "--suggest-project-config"}, call.flags...)
		if call.language == "typescript" {
			args = append(args, "--project-language", "typescript")
		}
		env := append(envWithout("CI"), call.env...)
		if call.terminal {
			stdout, stderr, _, exitCode = startCoachBinaryWithControllingTerminal(commandPath, repo, env, args...).wait()
			return stdout, stderr, exitCode
		}
		return runCoachBinary(commandPath, repo, env, args...)
	}

	repoFor := func(language string) string {
		repo := newTempGitRepo()
		if language == "typescript" {
			commitFile(repo, "package.json", `{"name":"example","version":"1.0.0"}`+"\n")
			commitFile(repo, "tsconfig.json", `{"compilerOptions":{}}`+"\n")
			return repo
		}
		commitFile(repo, "go.mod", goModuleFile)
		commitFile(repo, "app.go", "package app\n\nfunc App() {}\n")
		return repo
	}

	policyPath := func(repo string) string { return filepath.Join(repo, ".lousy-agents", "coach.json") }

	DescribeTable("refuses with exit 2 on stderr, writes no policy, and names the command to run in a terminal",
		func(call invocation) {
			repo := repoFor(call.language)

			stdout, stderr, exitCode := run(repo, call)

			Expect(exitCode).To(Equal(2), "stdout: %s stderr: %s", stdout, stderr)
			Expect(stdout).To(BeEmpty(), "no candidate may reach stdout when nothing was authored")
			Expect(string(stderr)).To(ContainSubstring("this invocation is non-interactive (--no-interactive, or a non-empty CI environment variable)"))
			Expect(string(stderr)).NotTo(ContainSubstring("cannot be combined"), "a refusal, not a flag-combination error")
			Expect(policyPath(repo)).NotTo(BeAnExistingFile(), "a non-interactive invocation must write no policy")
			if call.language == "go" {
				Expect(string(stderr)).To(ContainSubstring("refusing to write a policy config. In a terminal, run: coach codesignal --baseline --suggest-project-config\nThen review, commit .lousy-agents/coach.json, rerun here.\n"), "stderr: %s", stderr)
			} else {
				Expect(string(stderr)).To(ContainSubstring("refusing to enter guided policy authoring"), "the TypeScript refusal is unchanged; stderr: %s", stderr)
			}
		},
		Entry("Go, CI=1 alone, on a terminal", invocation{language: "go", terminal: true, env: []string{"CI=1"}}),
		Entry("Go, --no-interactive alone, on a terminal", invocation{language: "go", terminal: true, flags: []string{"--no-interactive"}}),
		Entry("Go, CI=1 alone, with no terminal (an agent's shell)", invocation{language: "go", env: []string{"CI=1"}}),
		Entry("Go, --no-interactive alone, with no terminal", invocation{language: "go", flags: []string{"--no-interactive"}}),
		Entry("TypeScript, CI=1 alone, on a terminal", invocation{language: "typescript", terminal: true, env: []string{"CI=1"}}),
		Entry("TypeScript, --no-interactive alone, on a terminal", invocation{language: "typescript", terminal: true, flags: []string{"--no-interactive"}}),
	)

	It("names the --output path in the command, and the --project-config a scan needs to read it", func() {
		repo := repoFor("go")

		_, stderr, exitCode := run(repo, invocation{language: "go", flags: []string{"--output", "policy dir/coach.json"}, env: []string{"CI=1"}})

		Expect(exitCode).To(Equal(2), "stderr: %s", stderr)
		Expect(string(stderr)).To(ContainSubstring("In a terminal, run: coach codesignal --baseline --suggest-project-config --output 'policy dir/coach.json'\nThen review, commit policy dir/coach.json, rerun here with --project-config 'policy dir/coach.json'.\n"), "stderr: %s", stderr)
		Expect(filepath.Join(repo, "policy dir", "coach.json")).NotTo(BeAnExistingFile())
	})

	DescribeTable("the Go control: with neither signal it still writes the candidate",
		func(call invocation) {
			repo := repoFor("go")

			stdout, stderr, exitCode := run(repo, call)

			Expect(exitCode).To(Equal(0), "stdout: %s stderr: %s", stdout, stderr)
			Expect(policyPath(repo)).To(BeAnExistingFile())
			written, err := os.ReadFile(policyPath(repo))
			Expect(err).NotTo(HaveOccurred())
			Expect(string(written)).To(ContainSubstring(`"roots"`))
		},
		Entry("on a terminal", invocation{language: "go", terminal: true}),
		Entry("with no terminal", invocation{language: "go"}),
	)
})
