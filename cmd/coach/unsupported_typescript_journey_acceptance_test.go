package main

import (
	"fmt"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// A project that scans with an unsupported TypeScript is walked from the scaffold it came from to a scan that completes.
// At each stage the wording reaches every surface it can be reached on: the readiness text and its JSON
// prepare_compiler detail, the scan's stderr, and the --prepare-compiler line. The pin step is simulated: the test does
// not run mise, so it installs the supported compiler where a global pin would make it available.
var _ = Describe("An unsupported TypeScript project is told the global pin on every surface, and a scan completes once the pin is in place", Label("ts-project-backend"), func() {
	journeyA0Paragraph := func(declared, installed string) string {
		return fmt.Sprintf("Coach analyses with TypeScript 7.0.2. This project declares %s (installed %s). To scan it without changing the project, make 7.0.2 available through mise: mise use -g npm:typescript@7.0.2. That is a global mise pin: a bare tsc outside projects with their own pin becomes 7.0.2; undo with mise unuse -g npm:typescript. If mise is not installed: https://mise.jdx.dev/getting-started.html", declared, installed)
	}
	const journeyUndeclared = "Coach analyses with TypeScript 7.0.2; this project does not declare typescript. To scan it without changing package.json, the lockfile or node_modules, run: mise use -g npm:typescript@7.0.2, then rerun this scan. That is a global mise pin: a bare tsc outside projects with their own pin becomes 7.0.2; undo with mise unuse -g npm:typescript. If mise is not installed: https://mise.jdx.dev/getting-started.html"

	// scaffold is the stock create-vite react-ts shape: a declared typescript range, a tsconfig and a source file.
	scaffold := func(declared string) string {
		repo := newTempGitRepo()
		commitFile(repo, "package.json", fmt.Sprintf(`{"name":"app","private":true,"devDependencies":{"typescript":%q}}`+"\n", declared))
		commitFile(repo, "tsconfig.json", `{"compilerOptions":{"module":"commonjs","moduleResolution":"node10","jsx":"preserve"}}`+"\n")
		commitFile(repo, "src/main.ts", "export const main = 1;\n")
		commitFile(repo, coachConfigPath, `{"schema_version":"1","roots":["."]}`+"\n")
		return repo
	}

	// expectOnEverySurface checks the wording on each surface a version mismatch reports on.
	expectOnEverySurface := func(repo, want string) {
		doc, text := checkProjectBothFormats(repo, pathWithStubNode("v24.9.9"))
		Expect(text).To(ContainSubstring(want), "readiness text: %s", text)
		var prepare *readinessNextActionDoc
		for i := range doc.NextActions {
			if doc.NextActions[i].Kind == "prepare_compiler" {
				prepare = &doc.NextActions[i]
			}
		}
		Expect(prepare).NotTo(BeNil(), "%+v", doc.NextActions)
		Expect(prepare.Detail).To(Equal(want), "%+v", prepare)

		_, stderr, exitCode := runCoachCodesignalBaselineRaw(repo, "--project-language", "typescript")
		Expect(exitCode).To(Equal(2), "stderr: %s", stderr)
		Expect(string(stderr)).To(ContainSubstring(want), "scan stderr: %s", stderr)

		_, prepareStderr, _, prepareExit := runCoachBinaryWithControllingTerminal(commandPath, repo, stubToolchainEnv(pathWithStubNode("v24.9.9")), "",
			"codesignal", "--baseline", "--prepare-compiler", "--project-language", "typescript")
		Expect(prepareExit).To(Equal(2), "stderr: %s", prepareStderr)
		Expect(string(prepareStderr)).To(ContainSubstring(want), "--prepare-compiler stderr: %s", prepareStderr)
	}

	It("the scaffold declares ~7.0.2 and the install resolves to 7.0.3: every surface names the pin, with the declared range and the installed version", func() {
		repo := scaffold("~7.0.2")
		writeInstalledTypescript(repo, "7.0.3")

		expectOnEverySurface(repo, journeyA0Paragraph("~7.0.2", "7.0.3"))
	})

	It("after the pin is in place (the supported compiler is available), the scan completes", func() {
		skipWithoutRealTypeScriptCompiler()
		repo := scaffold("~7.0.2")
		installRealTypescriptCompiler(repo, true)
		Expect(realTypescriptVersion()).To(Equal("7.0.2"), "the pin makes the supported compiler available")

		stdout, stderr, exitCode := runCoachCodesignalBaselineRaw(repo, "--project-language", "typescript")

		Expect(exitCode).To(Equal(0), "stdout: %s stderr: %s", stdout, stderr)
		Expect(string(stderr)).NotTo(ContainSubstring("Coach analyses with TypeScript 7.0.2"), "stderr: %s", stderr)
	})

	It("the scaffold declares ~7.0.2 and the install resolves to 7.0.99: the same wording on every surface", func() {
		repo := scaffold("~7.0.2")
		writeInstalledTypescript(repo, "7.0.99")

		expectOnEverySurface(repo, journeyA0Paragraph("~7.0.2", "7.0.99"))
	})

	It("the project declares exact 7.0.2 and 5.4.0 is installed: the same wording on every surface", func() {
		repo := scaffold("7.0.2")
		writeInstalledTypescript(repo, "5.4.0")

		expectOnEverySurface(repo, journeyA0Paragraph("7.0.2", "5.4.0"))
	})

	It("a project that declares no TypeScript gets the variant wording on every surface", func() {
		repo := newTempGitRepo()
		commitFile(repo, "package.json", `{"name":"app","private":true}`+"\n")
		commitFile(repo, "tsconfig.json", `{"compilerOptions":{"module":"commonjs","moduleResolution":"node10"}}`+"\n")
		commitFile(repo, "src/main.ts", "export const main = 1;\n")
		commitFile(repo, coachConfigPath, `{"schema_version":"1","roots":["."]}`+"\n")
		writeInstalledTypescript(repo, "5.9.3")

		expectOnEverySurface(repo, journeyUndeclared)
	})
})
