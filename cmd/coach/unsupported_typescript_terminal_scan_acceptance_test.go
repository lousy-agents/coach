package main

import (
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// On a terminal, a scan that stops at a compiler gap offers the interactive setup. Its stderr still carries the unsupported
// TypeScript wording, so the user who runs the scan in a terminal is told the global pin as well.
var _ = Describe("A scan run in a terminal still tells an unsupported TypeScript project the global pin", Label("ts-project-backend"), func() {
	const routeHead = "coach codesignal: the TypeScript project analysis did not run. This project declares TypeScript ^5.4.0"

	It("a range that excludes 7.0.2, with nothing installed, carries the wording on the terminal scan's stderr", func() {
		repo := newTempGitRepo()
		commitFile(repo, "package.json", `{"name":"app","private":true,"devDependencies":{"typescript":"^5.4.0"}}`+"\n")
		commitFile(repo, "tsconfig.json", `{"compilerOptions":{}}`+"\n")
		commitFile(repo, "src/a.ts", "export const A = 1;\n")
		commitFile(repo, "project.json", `{"schema_version":"1","roots":["."]}`+"\n")

		_, stderr, _, exitCode := runCoachBinaryWithControllingTerminal(commandPath, repo, stubToolchainEnv(pathWithStubNode("v24.9.9")), "",
			"codesignal", "--baseline", "--project-config", "project.json", "--project-language", "typescript")

		Expect(exitCode).To(Equal(2), "stderr: %s", stderr)
		Expect(string(stderr)).To(ContainSubstring(routeHead+", which cannot supply 7.0.2 or 7.1.2, and mise is not installed.\n1) Install and activate mise"), "the terminal scan says the numbered route: stderr: %s", stderr)
		Expect(string(stderr)).To(ContainSubstring("\n   mise use -g npm:typescript@7.1.2\n3) Rerun in this directory: coach codesignal --baseline"), "the pin command is step 2: stderr: %s", stderr)
		Expect(strings.Count(string(stderr), "mise use -g npm:typescript@7.1.2")).To(Equal(1), "the command appears once: stderr: %s", stderr)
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
		Expect(string(stderr)).To(ContainSubstring(routeHead+" (installed 5.4.0), which cannot supply 7.0.2 or 7.1.2, and mise is not installed."), "the terminal scan says the numbered route and names the installed version: stderr: %s", stderr)
	})
})
