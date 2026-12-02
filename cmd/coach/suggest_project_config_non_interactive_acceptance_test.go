package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// goSuggestRefusal is the whole of the Go refusal: one text for every signal that refuses, so an agent cannot tell from
// it which signal to remove.
func goSuggestRefusal(next string) string {
	return "coach codesignal --baseline --suggest-project-config: this invocation is non-interactive (stdin is not a terminal, --no-interactive, or a non-empty CI environment variable); refusing to write a policy config. This file is the policy later scans judge the code by, so a person should review and commit it. " + next
}

// runCoachWithTerminalStdinAndStdoutFile runs coach with a controlling terminal on stdin and stdout redirected to a
// regular file, as `coach … > out.json` in a person's terminal does.
func runCoachWithTerminalStdinAndStdoutFile(repo string, env []string, args ...string) (stdout, stderr []byte, exitCode int) {
	master, slave := openPTYPair()
	defer master.Close()
	outFile, err := os.CreateTemp("", "coach-stdout-*")
	Expect(err).NotTo(HaveOccurred())
	DeferCleanup(os.Remove, outFile.Name())
	errFile, err := os.CreateTemp("", "coach-stderr-*")
	Expect(err).NotTo(HaveOccurred())
	DeferCleanup(os.Remove, errFile.Name())

	command := exec.Command(commandPath, args...)
	command.Dir = repo
	command.Env = env
	command.Stdin = slave
	command.Stdout = outFile
	command.Stderr = errFile
	command.SysProcAttr = &syscall.SysProcAttr{Setsid: true, Setctty: true}
	runErr := command.Run()
	Expect(slave.Close()).To(Succeed())
	Expect(outFile.Close()).To(Succeed())
	Expect(errFile.Close()).To(Succeed())
	stdout, err = os.ReadFile(outFile.Name())
	Expect(err).NotTo(HaveOccurred())
	stderr, err = os.ReadFile(errFile.Name())
	Expect(err).NotTo(HaveOccurred())
	if runErr == nil {
		return stdout, stderr, 0
	}
	var exitErr *exec.ExitError
	Expect(errors.As(runErr, &exitErr)).To(BeTrue(), "expected an ExitError, got: %s (stderr: %s)", runErr, stderr)
	return stdout, stderr, exitErr.ExitCode()
}

// A non-interactive invocation never authors the policy a later scan reads, for Go as for TypeScript: by the
// --no-interactive flag, a non-empty CI, or, for Go, no controlling terminal on stdin, which an agent's shell cannot
// supply by unsetting a variable (#1171).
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

	const defaultRoute = "Ask a person to run this in a terminal where CI is unset, without --no-interactive: coach codesignal --baseline --suggest-project-config\nThen review and commit .lousy-agents/coach.json, and rerun your scan here (for example: coach codesignal --baseline).\n"

	DescribeTable("refuses with exit 2 on stderr, writes no policy, and says the same thing whichever signal refused",
		func(call invocation) {
			repo := repoFor(call.language)

			stdout, stderr, exitCode := run(repo, call)

			Expect(exitCode).To(Equal(2), "stdout: %s stderr: %s", stdout, stderr)
			Expect(stdout).To(BeEmpty(), "no candidate may reach stdout when nothing was authored")
			Expect(string(stderr)).NotTo(ContainSubstring("cannot be combined"), "a refusal, not a flag-combination error")
			Expect(policyPath(repo)).NotTo(BeAnExistingFile(), "a non-interactive invocation must write no policy")
			if call.language == "go" {
				Expect(string(stderr)).To(Equal(goSuggestRefusal(defaultRoute)))
			} else {
				Expect(string(stderr)).To(ContainSubstring("this invocation is non-interactive (--no-interactive, or a non-empty CI environment variable)"))
				Expect(string(stderr)).To(ContainSubstring("Run this once in a terminal: coach codesignal --baseline --project-language typescript --suggest-project-config."), "the TypeScript refusal names the one terminal command (A2b); stderr: %s", stderr)
			}
		},
		Entry("Go, CI=1 alone, on a terminal", invocation{language: "go", terminal: true, env: []string{"CI=1"}}),
		Entry("Go, --no-interactive alone, on a terminal", invocation{language: "go", terminal: true, flags: []string{"--no-interactive"}}),
		Entry("Go, CI=1 alone, with no terminal (an agent's shell)", invocation{language: "go", env: []string{"CI=1"}}),
		Entry("Go, --no-interactive alone, with no terminal", invocation{language: "go", flags: []string{"--no-interactive"}}),
		Entry("Go, no terminal alone: CI unset and no flag, as an agent that unset CI", invocation{language: "go"}),
		Entry("TypeScript, CI=1 alone, on a terminal", invocation{language: "typescript", terminal: true, env: []string{"CI=1"}}),
		Entry("TypeScript, --no-interactive alone, on a terminal", invocation{language: "typescript", terminal: true, flags: []string{"--no-interactive"}}),
	)

	DescribeTable("names the --output path in the command, and the scan to rerun, with the --project-config it needs to read a path other than the default, and the command it names writes the policy",
		func(output string, makeDir bool, wantNext, missingDir, written string) {
			repo := repoFor("go")
			if makeDir {
				Expect(os.MkdirAll(filepath.Join(repo, filepath.Dir(filepath.Clean(output))), 0o755)).To(Succeed())
			}

			_, stderr, exitCode := run(repo, invocation{language: "go", flags: []string{"--output", output}, env: []string{"CI=1"}})

			Expect(exitCode).To(Equal(2), "stderr: %s", stderr)
			Expect(string(stderr)).To(Equal(goSuggestRefusal(wantNext)))
			Expect(filepath.Join(repo, output)).NotTo(BeAnExistingFile())

			if missingDir != "" {
				Expect(os.MkdirAll(filepath.Join(repo, missingDir), 0o755)).To(Succeed(), "doing what the refusal says first")
			}
			printed := refusalAuthoringCommand(string(stderr))
			transcript, followed := runInShellOnTerminal(repo, "env -u CI "+commandPath+printed[len("coach"):])
			Expect(followed).To(Equal(0), "the printed command %q must work on a terminal: %s", printed, transcript)
			Expect(filepath.Join(repo, written)).To(BeAnExistingFile())
		},
		Entry("a path with a space, in a directory that exists, is one quoted word everywhere it is named", "policy dir/coach.json", true,
			"Ask a person to run this in a terminal where CI is unset, without --no-interactive: coach codesignal --baseline --suggest-project-config --output 'policy dir/coach.json'\nThen review and commit 'policy dir/coach.json', and rerun your scan here (for example: coach codesignal --baseline --project-config 'policy dir/coach.json').\n", "", "policy dir/coach.json"),
		Entry("a directory that does not exist yet is named first, because --output does not create it", "policy dir/coach.json", false,
			"Ask a person to run this in a terminal where CI is unset, without --no-interactive, after making sure 'policy dir' exists at the repository root: coach codesignal --baseline --suggest-project-config --output 'policy dir/coach.json'\nThen review and commit 'policy dir/coach.json', and rerun your scan here (for example: coach codesignal --baseline --project-config 'policy dir/coach.json').\n", "policy dir", "policy dir/coach.json"),
		Entry("a file at the repository root names no directory to make", "policy.json", false,
			"Ask a person to run this in a terminal where CI is unset, without --no-interactive: coach codesignal --baseline --suggest-project-config --output policy.json\nThen review and commit policy.json, and rerun your scan here (for example: coach codesignal --baseline --project-config policy.json).\n", "", "policy.json"),
		Entry("the default path, spelled with ./ and its directory not made yet, is named by the command without --output, which makes the directory", "./.lousy-agents/coach.json", false,
			defaultRoute, "", ".lousy-agents/coach.json"),
		Entry("the default path, its directory already made, is named by the same command", ".lousy-agents/coach.json", true,
			defaultRoute, "", ".lousy-agents/coach.json"),
	)

	DescribeTable("when something that is not a file is already at the target, says so and names moving it aside first",
		func(flags []string, existing string, place func(repo, existing string), wantNext string) {
			repo := repoFor("go")
			place(repo, existing)

			_, stderr, exitCode := run(repo, invocation{language: "go", flags: flags})

			Expect(exitCode).To(Equal(2), "stderr: %s", stderr)
			Expect(string(stderr)).To(Equal(goSuggestRefusal(wantNext)))
			Expect(string(stderr)).NotTo(ContainSubstring("the policy is already there"))
		},
		Entry("a directory at the default path", nil, ".lousy-agents/coach.json", placeDirectory,
			".lousy-agents/coach.json already exists and is not a file, so no policy can be written there. Move it aside, then ask a person to run this in a terminal where CI is unset, without --no-interactive: coach codesignal --baseline --suggest-project-config\nThen review and commit .lousy-agents/coach.json, and rerun your scan here (for example: coach codesignal --baseline).\n"),
		Entry("a directory at an --output path", []string{"--output", "d/p.json"}, "d/p.json", placeDirectory,
			"d/p.json already exists and is not a file, so no policy can be written there. Move it aside, then ask a person to run this in a terminal where CI is unset, without --no-interactive: coach codesignal --baseline --suggest-project-config --output d/p.json\nThen review and commit d/p.json, and rerun your scan here (for example: coach codesignal --baseline --project-config d/p.json).\n"),
		// Kills targetKind's IsRegular() -> !IsDir() mutant, and its os.Lstat -> os.Stat mutant: both read this link as the
		// regular file it points to.
		Entry("a symbolic link to a regular file at the default path", nil, ".lousy-agents/coach.json", placeLinkToFile,
			".lousy-agents/coach.json already exists and is not a file, so no policy can be written there. Move it aside, then ask a person to run this in a terminal where CI is unset, without --no-interactive: coach codesignal --baseline --suggest-project-config\nThen review and commit .lousy-agents/coach.json, and rerun your scan here (for example: coach codesignal --baseline).\n"),
		// Kills the os.Lstat -> os.Stat mutant, which reads a dangling link as nothing there and names a command that then
		// refuses with output_exists.
		Entry("a dangling symbolic link at an --output path", []string{"--output", "p.json"}, "p.json", placeDanglingLink,
			"p.json already exists and is not a file, so no policy can be written there. Move it aside, then ask a person to run this in a terminal where CI is unset, without --no-interactive: coach codesignal --baseline --suggest-project-config --output p.json\nThen review and commit p.json, and rerun your scan here (for example: coach codesignal --baseline --project-config p.json).\n"),
	)

	DescribeTable("when a file is already at the target, says only that, and what to do if it is the policy",
		func(flags []string, existing, wantNext string) {
			repo := repoFor("go")
			commitFile(repo, existing, `{"schema_version":"1","roots":["."]}`+"\n")

			_, stderr, exitCode := run(repo, invocation{language: "go", flags: flags})

			Expect(exitCode).To(Equal(2), "stderr: %s", stderr)
			Expect(string(stderr)).To(Equal(goSuggestRefusal(wantNext)))
		},
		Entry("the default path", nil, ".lousy-agents/coach.json",
			".lousy-agents/coach.json already exists.\nIf it is your policy, review and commit .lousy-agents/coach.json, and rerun your scan here (for example: coach codesignal --baseline).\n"),
		Entry("an --output path", []string{"--output", "policy.json"}, "policy.json",
			"policy.json already exists.\nIf it is your policy, review and commit policy.json, and rerun your scan here (for example: coach codesignal --baseline --project-config policy.json).\n"),
	)

	It("does not advertise --no-interactive on the Go suggest usage line, where the flag can only refuse", func() {
		stdout, _, exitCode := runCoachRaw("codesignal", "--help")

		Expect(exitCode).To(Equal(0))
		Expect(string(stdout)).To(ContainSubstring("   or: coach codesignal --baseline --suggest-project-config [--output <path>]\n"))
	})

	It("the Go control: on a terminal with neither signal it writes the candidate", func() {
		repo := repoFor("go")

		stdout, stderr, exitCode := run(repo, invocation{language: "go", terminal: true})

		Expect(exitCode).To(Equal(0), "stdout: %s stderr: %s", stdout, stderr)
		written, err := os.ReadFile(policyPath(repo))
		Expect(err).NotTo(HaveOccurred())
		Expect(string(written)).To(ContainSubstring(`"roots"`))
	})

	It("the Go control: on a terminal with CI set to the empty string it writes, because only a non-empty CI refuses", func() {
		repo := repoFor("go")

		stdout, stderr, exitCode := run(repo, invocation{language: "go", terminal: true, env: []string{"CI="}})

		Expect(exitCode).To(Equal(0), "stdout: %s stderr: %s", stdout, stderr)
		Expect(policyPath(repo)).To(BeAnExistingFile())
	})

	It("the Go control: on a terminal with stdout redirected to a file it still writes, because the check reads stdin", func() {
		repo := repoFor("go")

		stdout, stderr, exitCode := runCoachWithTerminalStdinAndStdoutFile(repo, envWithout("CI"), "codesignal", "--baseline", "--suggest-project-config")

		Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
		Expect(string(stdout)).To(ContainSubstring(`"roots"`), "the candidate reached the redirected stdout")
		Expect(policyPath(repo)).To(BeAnExistingFile())
	})
})

// refusalAuthoringCommand is the command a Go refusal asks a person to run: the last time the refusal's first line
// names coach, because the line starts with the command that refused.
func refusalAuthoringCommand(refusal string) string {
	line, _, _ := strings.Cut(refusal, "\n")
	return line[strings.LastIndex(line, "coach codesignal"):]
}

func placeDirectory(repo, existing string) {
	GinkgoHelper()
	commitFile(repo, existing+"/keep.txt", "not a policy\n")
}

func placeLinkToFile(repo, existing string) {
	GinkgoHelper()
	commitFile(repo, "real-policy.json", `{"schema_version":"1","roots":["."]}`+"\n")
	placeLink(repo, existing, "real-policy.json")
}

func placeDanglingLink(repo, existing string) {
	GinkgoHelper()
	placeLink(repo, existing, "missing.json")
}

// placeLink makes existing a symbolic link to target, a path relative to the repository root.
func placeLink(repo, existing, target string) {
	GinkgoHelper()
	link := filepath.Join(repo, filepath.FromSlash(existing))
	Expect(os.MkdirAll(filepath.Dir(link), 0o755)).To(Succeed())
	relative, err := filepath.Rel(filepath.Dir(link), filepath.Join(repo, target))
	Expect(err).NotTo(HaveOccurred())
	Expect(os.Symlink(relative, link)).To(Succeed())
}
