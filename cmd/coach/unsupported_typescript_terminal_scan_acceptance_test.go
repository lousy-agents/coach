package main

import (
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// On a terminal, a scan that stops at a compiler gap offers the interactive setup. Its stderr still carries the unsupported
// TypeScript wording, so the user who runs the scan in a terminal is told the global pin as well.
var _ = Describe("A scan run in a terminal still tells an unsupported TypeScript project the global pin", Label("ts-project-backend"), func() {
	const wordingHead = "Coach analyses with TypeScript 7.0.2. This project declares ^5.4.0"

	It("a range that excludes 7.0.2, with nothing installed, carries the wording on the terminal scan's stderr", func() {
		repo := newTempGitRepo()
		commitFile(repo, "package.json", `{"name":"app","private":true,"devDependencies":{"typescript":"^5.4.0"}}`+"\n")
		commitFile(repo, "tsconfig.json", `{"compilerOptions":{}}`+"\n")
		commitFile(repo, "src/a.ts", "export const A = 1;\n")
		commitFile(repo, "project.json", `{"schema_version":"1","roots":["."]}`+"\n")

		_, stderr, _, exitCode := runCoachBinaryWithControllingTerminal(commandPath, repo, stubToolchainEnv(pathWithStubNode("v24.9.9")), "",
			"codesignal", "--baseline", "--project-config", "project.json", "--project-language", "typescript")

		Expect(exitCode).To(Equal(2), "stderr: %s", stderr)
		Expect(string(stderr)).To(ContainSubstring(wordingHead), "the terminal scan carries the wording: stderr: %s", stderr)
		Expect(string(stderr)).To(ContainSubstring("\n  mise use -g npm:typescript@7.0.2\n"), "the command is on its own line: stderr: %s", stderr)
		Expect(strings.Count(string(stderr), "mise use -g npm:typescript@7.0.2")).To(Equal(1), "the command appears once: stderr: %s", stderr)
	})

	It("a version mismatch carries the wording on the terminal scan's stderr", func() {
		repo := newTempGitRepo()
		commitFile(repo, "package.json", `{"name":"app","private":true,"devDependencies":{"typescript":"^5.4.0"}}`+"\n")
		commitFile(repo, "tsconfig.json", `{"compilerOptions":{}}`+"\n")
		commitFile(repo, "src/a.ts", "export const A = 1;\n")
		commitFile(repo, "project.json", `{"schema_version":"1","roots":["."]}`+"\n")
		writeInstalledTypescript(repo, "5.4.0")

		_, stderr, _, exitCode := runCoachBinaryWithControllingTerminal(commandPath, repo, stubToolchainEnv(pathWithStubNode("v24.9.9")), "",
			"codesignal", "--baseline", "--project-config", "project.json", "--project-language", "typescript")

		Expect(exitCode).To(Equal(2), "stderr: %s", stderr)
		Expect(string(stderr)).To(ContainSubstring(wordingHead+" (installed 5.4.0)"), "the terminal scan carries the wording: stderr: %s", stderr)
	})
})
