package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// Gate 6: a person with a TypeScript ^5 project, no compiler Coach can use, and no mise is told, in order, what to do: install
// and activate mise, pin 7.0.2, rerun the scan. A person who has mise is told the pin command without a line above it that
// says nothing is executable. A project that only needs its dependencies installed is told that, on the scan itself.
var _ = Describe("The scan's compiler message is a numbered route a literal reader can follow", Label("ts-project-backend"), func() {
	const numbered = "coach codesignal: the TypeScript project analysis did not run. This project declares TypeScript ^5, which cannot supply 7.0.2, and mise is not installed." + miseRouteSteps + "coach codesignal --baseline"
	const notExecutable = "no compiler-setup choice is executable here"

	repoDeclaring := func(declared string) string {
		repo := newTempGitRepo()
		commitFile(repo, "package.json", `{"name":"example","version":"1.0.0","devDependencies":{"typescript":"`+declared+`"}}`+"\n")
		commitFile(repo, "tsconfig.json", `{"compilerOptions":{},"include":["src"]}`+"\n")
		commitFile(repo, "src/a.ts", "export const A = 1;\n")
		commitFile(repo, coachConfigPath, `{"schema_version":"1","language":"typescript","roots":["."]}`+"\n")
		return repo
	}

	// miseUnpinned is a user with mise installed and no global pin: the real mise binary on PATH, in an empty HOME.
	miseUnpinned := func() []string {
		toolchain := newTSToolchain(false)
		mise, err := exec.LookPath("mise")
		Expect(err).NotTo(HaveOccurred(), "the real mise is needed for this row: install it")
		bin := strings.TrimPrefix(toolchain.env[1], "PATH=")
		Expect(os.Symlink(mise, filepath.Join(bin, "mise"))).To(Succeed())
		return append(toolchain.env, "MISE_OFFLINE=1")
	}

	BeforeEach(func() {
		skipWithoutRealTypeScriptCompiler()
	})

	It("with no mise, at a terminal, says the three numbered steps and never says nothing is executable", func() {
		repo := repoDeclaring("^5")

		_, stderr, _, exitCode := runCoachBinaryWithControllingTerminal(commandPath, repo, newTSToolchain(false).env, "", "codesignal", "--baseline")

		Expect(exitCode).To(Equal(2), "stderr: %s", stderr)
		Expect(string(stderr)).To(ContainSubstring(numbered), "stderr: %s", stderr)
		Expect(string(stderr)).NotTo(ContainSubstring(notExecutable), "stderr: %s", stderr)
	})

	It("with no mise, says in step 2 that the pin edits the global mise config, that Coach changes nothing in the project, and how to undo it, with the command alone on its line", func() {
		repo := repoDeclaring("^5")

		_, stderr, exitCode := runCoachBinary(commandPath, repo, newTSToolchain(false).env, "codesignal", "--baseline", "--no-interactive")

		Expect(exitCode).To(Equal(2), "stderr: %s", stderr)
		Expect(string(stderr)).To(MatchRegexp(`(?m)^   mise use -g npm:typescript@7\.0\.2$`), "stderr: %s", stderr)
		Expect(string(stderr)).To(ContainSubstring("in your global mise config. That changes tsc for every directory without its own mise pin, including this one. Coach changes no files in this project. Once the project's dependencies are installed, its npm scripts and npx use the project's own TypeScript; until then they also resolve to 7.0.2. Undo with mise unuse -g npm:typescript."), "stderr: %s", stderr)
	})

	It("with no mise, without a terminal, says the same three steps", func() {
		repo := repoDeclaring("^5")

		_, stderr, exitCode := runCoachBinary(commandPath, repo, newTSToolchain(false).env, "codesignal", "--baseline", "--no-interactive")

		Expect(exitCode).To(Equal(2), "stderr: %s", stderr)
		Expect(string(stderr)).To(ContainSubstring(numbered), "stderr: %s", stderr)
		Expect(string(stderr)).NotTo(ContainSubstring(notExecutable), "stderr: %s", stderr)
	})

	It("with mise installed and no pin, gives the pin command with no line above it that says nothing is executable", func() {
		repo := repoDeclaring("^5")

		_, stderr, _, exitCode := runCoachBinaryWithControllingTerminal(commandPath, repo, miseUnpinned(), "", "codesignal", "--baseline")

		Expect(exitCode).To(Equal(2), "stderr: %s", stderr)
		Expect(string(stderr)).To(ContainSubstring("\n  mise use -g npm:typescript@7.0.2\n"), "stderr: %s", stderr)
		Expect(string(stderr)).NotTo(ContainSubstring(notExecutable), "stderr: %s", stderr)
		Expect(string(stderr)).NotTo(ContainSubstring("and mise is not installed."), "mise is installed here, so the no-mise route is not the one said: stderr: %s", stderr)
		Expect(string(stderr)).NotTo(ContainSubstring("If mise is not installed"), "mise is installed here, so the install sentence is noise: stderr: %s", stderr)
		Expect(string(stderr)).To(ContainSubstring("\nThen rerun: coach codesignal --baseline"), "the scan fails with exit 2, so it says the step that follows the pin: stderr: %s", stderr)
	})

	It("for a project whose declaration only needs an install, the scan itself says to run the package manager's install and rerun the scan", func() {
		repo := repoDeclaring("~7.0.2")

		_, stderr, _, exitCode := runCoachBinaryWithControllingTerminal(commandPath, repo, newTSToolchain(false).env, "", "codesignal", "--baseline")

		Expect(exitCode).To(Equal(2), "stderr: %s", stderr)
		Expect(string(stderr)).To(ContainSubstring("coach codesignal: Coach cannot install TypeScript for this project. Run your package manager's install (npm, pnpm, or Bun), then rerun: coach codesignal --baseline"), "stderr: %s", stderr)
		Expect(string(stderr)).NotTo(ContainSubstring(notExecutable), "stderr: %s", stderr)
	})
})
