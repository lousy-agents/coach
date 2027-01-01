package main

import (
	"os"
	"path/filepath"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const (
	terminalMismatchWordingHead = "Coach analyses with TypeScript 7.0.2 or 7.1.2. This project declares 7.0.2 (installed 5.4.0)"
	terminalCancelledLine       = "coach codesignal: compiler setup was cancelled or not confirmed; no report was produced and no setup command ran."
	terminalStillGapLine        = "coach codesignal: compiler setup succeeded, but the readiness recheck still reports a gap; no report was produced."
)

// terminalProjectPackageMismatchRepo declares an exact supported compiler that the install lacks, with the lockfile and
// an installed unsupported 5.4.0, so the terminal menu offers project-package and the scan reports a version mismatch.
func terminalProjectPackageMismatchRepo() string {
	repo := newTempGitRepo()
	commitFile(repo, "project.json", singleRootPolicyJSON)
	commitFile(repo, "package.json", `{"name":"example","version":"1.0.0","devDependencies":{"typescript":"7.0.2"}}`+"\n")
	commitFile(repo, "package-lock.json", `{"name":"example","lockfileVersion":3}`+"\n")
	commitFile(repo, "src/a.ts", "export const A = 1;\n")
	writeInstalledTypescriptUnder(repo, ".", "5.4.0")
	return repo
}

// terminalNpmWhoseCiSucceeds is a stub npm that reports a version and lets `npm ci` succeed without touching
// node_modules, so the setup finishes and the readiness recheck still finds the unsupported compiler.
func terminalNpmWhoseCiSucceeds() string {
	dir := GinkgoT().TempDir()
	script := "#!/bin/sh\nif [ \"$1\" = \"--version\" ]; then echo 11.4.1; exit 0; fi\nif [ \"$1\" = \"ci\" ]; then exit 0; fi\nexit 1\n"
	Expect(os.WriteFile(filepath.Join(dir, "npm"), []byte(script), 0o755)).To(Succeed())
	return dir + string(os.PathListSeparator) + pathWithStubNode("v24.9.9")
}

func expectWordingAfter(stderr []byte, outcomeLine string) {
	text := string(stderr)
	outcome := strings.Index(text, outcomeLine)
	Expect(outcome).To(BeNumerically(">=", 0), "the scan names its outcome: stderr: %s", text)
	Expect(strings.Count(text, terminalMismatchWordingHead)).To(Equal(1), "the wording appears once: stderr: %s", text)
	Expect(strings.Index(text, terminalMismatchWordingHead)).To(BeNumerically(">", outcome),
		"the unsupported-TypeScript wording follows the outcome it explains: stderr: %s", text)
}

var _ = Describe("A terminal scan whose compiler setup produces no report still names the unsupported TypeScript wording", func() {
	When("the user cancels the setup menu", func() {
		It("prints the cancelled outcome, then the wording, and exits 2", func() {
			repo := terminalProjectPackageMismatchRepo()

			_, stderr, _, exitCode := runCoachBinaryWithControllingTerminal(commandPath, repo, stubToolchainEnv(terminalNpmWhoseCiSucceeds()), "cancel\n",
				"codesignal", "--baseline", "--project-config", "project.json", "--project-language", "typescript")

			Expect(exitCode).To(Equal(2), "stderr: %s", stderr)
			expectWordingAfter(stderr, terminalCancelledLine)
		})
	})

	When("the confirmed setup succeeds but the readiness recheck still reports the gap", func() {
		It("prints the still-gap outcome, then the wording, and exits 2", func() {
			repo := terminalProjectPackageMismatchRepo()

			_, stderr, _, exitCode := runCoachBinaryWithControllingTerminal(commandPath, repo, stubToolchainEnv(terminalNpmWhoseCiSucceeds()), "project_package\nconfirm\n",
				"codesignal", "--baseline", "--project-config", "project.json", "--project-language", "typescript")

			Expect(exitCode).To(Equal(2), "stderr: %s", stderr)
			expectWordingAfter(stderr, terminalStillGapLine)
		})
	})
})
