package main

import (
	"fmt"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/internal/tstestutil"
)

// A project that scans with an unsupported TypeScript is walked from the scaffold it came from to a scan that completes.
// At each stage the wording reaches every surface it can be reached on: the readiness text and its JSON
// prepare_compiler detail, the scan's stderr, and the --prepare-compiler line. The pin step is simulated: the test does
// not run mise, so it installs the supported compiler where a global pin would make it available.
// expectWordingOnEverySurface checks the wording on each surface a compiler check reports on: the readiness text and JSON,
// the scan's stderr, and --prepare-compiler's stderr.
func expectWordingOnEverySurface(repo, want string) {
	doc, text := checkProjectBothFormats(repo, pathWithStubNode("v24.9.9"))
	// The readiness text lays a multi-line detail out one line at a time, each indented, so the command stands alone on its line.
	Expect(text).To(ContainSubstring(detailBlockLines(want)), "readiness text lays the wording out line by line: %s", text)
	Expect(text).NotTo(ContainSubstring(`\n`), "no backslash-n reaches the readiness text: %s", text)
	var prepare *readinessNextActionDoc
	for i := range doc.NextActions {
		if doc.NextActions[i].Kind == "prepare_compiler" {
			prepare = &doc.NextActions[i]
		}
	}
	Expect(prepare).NotTo(BeNil(), "%+v", doc.NextActions)
	Expect(prepare.Detail).To(Equal(want), "%+v", prepare)

	_, stderr, exitCode := runCoachCodesignalBaselineEnv(repo, pathWithStubNodeBeforeHost("v24.9.9"), "--project-language", "typescript")
	Expect(exitCode).To(Equal(2), "stderr: %s", stderr)
	Expect(string(stderr)).To(ContainSubstring(forUserWithMise(want, "coach codesignal --baseline --project-language typescript")), "scan stderr: %s", stderr)

	_, prepareStderr, _, prepareExit := runCoachBinaryWithControllingTerminal(commandPath, repo, stubToolchainEnv(pathWithStubNode("v24.9.9")), "",
		"codesignal", "--baseline", "--prepare-compiler", "--project-language", "typescript")
	Expect(prepareExit).To(Equal(2), "stderr: %s", prepareStderr)
	Expect(string(prepareStderr)).To(ContainSubstring("nothing was set up. "+want), "--prepare-compiler stderr, with one space before the wording: %s", prepareStderr)
}

var _ = Describe("An unsupported TypeScript project is told the global pin on every surface, and a scan completes once the pin is in place", Label("ts-project-backend"), func() {
	journeyA0Paragraph := func(declared, installed string) string {
		// A range that admits 7.0.2 alone is told 7.0.2; one that admits neither is told the newest.
		target := "7.1.2"
		if declared == "~7.0.2" || declared == "7.0.2" {
			target = "7.0.2"
		}
		return fmt.Sprintf("Coach analyses with TypeScript 7.0.2 or 7.1.2. This project declares %[1]s (installed %[2]s). To scan it without changing the project, make %[3]s available through mise, with this command:\n  mise use -g npm:typescript@%[3]s\nThat is a global mise pin: a bare tsc in any directory without its own mise pin, including this project, becomes %[3]s; undo with mise unuse -g npm:typescript. If mise is not installed, install and activate it first: https://mise.jdx.dev/getting-started.html", declared, installed, target)
	}
	const journeyUndeclared = "Coach analyses with TypeScript 7.0.2 or 7.1.2; this project's package.json does not declare typescript. To scan it without changing package.json, the lockfile or node_modules, run this command:\n  mise use -g npm:typescript@7.1.2\nThen rerun this scan. That is a global mise pin: a bare tsc in any directory without its own mise pin, including this project, becomes 7.1.2; undo with mise unuse -g npm:typescript. If mise is not installed, install and activate it first: https://mise.jdx.dev/getting-started.html"

	// scaffold is the stock create-vite react-ts shape: a declared typescript range, a tsconfig and a source file.
	scaffold := func(declared string) string {
		repo := newTempGitRepo()
		commitFile(repo, "package.json", fmt.Sprintf(`{"name":"app","private":true,"devDependencies":{"typescript":%q}}`+"\n", declared))
		commitFile(repo, "tsconfig.json", `{"compilerOptions":{"module":"commonjs","moduleResolution":"node10","jsx":"preserve"}}`+"\n")
		commitFile(repo, "src/main.ts", "export const main = 1;\n")
		commitFile(repo, coachConfigPath, `{"schema_version":"1","roots":["."]}`+"\n")
		return repo
	}

	It("the scaffold declares ~7.0.2 and the install resolves to 7.0.3: every surface names the pin, with the declared range and the installed version", func() {
		repo := scaffold("~7.0.2")
		writeInstalledTypescript(repo, "7.0.3")

		expectWordingOnEverySurface(repo, journeyA0Paragraph("~7.0.2", "7.0.3"))
	})

	It("after the pin is in place (the supported compiler is available), the scan completes", func() {
		skipWithoutRealTypeScriptCompiler()
		repo := scaffold("~7.0.2")
		tstestutil.InstallTypeScriptCompilerVersion(repo, "7.0.2")

		stdout, stderr, exitCode := runCoachCodesignalBaselineRaw(repo, "--project-language", "typescript")

		Expect(exitCode).To(Equal(0), "stdout: %s stderr: %s", stdout, stderr)
		Expect(string(stderr)).NotTo(ContainSubstring("Coach analyses with TypeScript 7.0.2 or 7.1.2"), "stderr: %s", stderr)
	})

	It("the scaffold declares ~7.0.2 and the install resolves to 7.0.99: the same wording on every surface", func() {
		repo := scaffold("~7.0.2")
		writeInstalledTypescript(repo, "7.0.99")

		expectWordingOnEverySurface(repo, journeyA0Paragraph("~7.0.2", "7.0.99"))
	})

	It("the project declares exact 7.0.2 and 5.4.0 is installed: the same wording on every surface", func() {
		repo := scaffold("7.0.2")
		writeInstalledTypescript(repo, "5.4.0")

		expectWordingOnEverySurface(repo, journeyA0Paragraph("7.0.2", "5.4.0"))
	})

	It("a project that declares no TypeScript gets the variant wording on every surface", func() {
		repo := newTempGitRepo()
		commitFile(repo, "package.json", `{"name":"app","private":true}`+"\n")
		commitFile(repo, "tsconfig.json", `{"compilerOptions":{"module":"commonjs","moduleResolution":"node10"}}`+"\n")
		commitFile(repo, "src/main.ts", "export const main = 1;\n")
		commitFile(repo, coachConfigPath, `{"schema_version":"1","roots":["."]}`+"\n")
		writeInstalledTypescript(repo, "5.9.3")

		expectWordingOnEverySurface(repo, journeyUndeclared)
	})
})

// A compiler that is missing, not unsupported, gets the same wording when the declaration makes an install useless: a
// range that excludes 7.0.2 (rejected), or no TypeScript declared at all. The step stays not executable, and the
// readiness detail is the wording. A range that an install can realize keeps its own reasons (#1103 owns that case).
var _ = Describe("A missing TypeScript compiler whose declaration an install cannot satisfy is told the wording in its detail", Label("ts-project-backend"), func() {
	missingA0 := func(declared string) string {
		return fmt.Sprintf("Coach analyses with TypeScript 7.0.2 or 7.1.2. This project declares %s (no TypeScript installed). To scan it without changing the project, make 7.1.2 available through mise, with this command:\n  mise use -g npm:typescript@7.1.2\nThat is a global mise pin: a bare tsc in any directory without its own mise pin, including this project, becomes 7.1.2; undo with mise unuse -g npm:typescript. If mise is not installed, install and activate it first: https://mise.jdx.dev/getting-started.html", declared)
	}
	const undeclaredMissing = "Coach analyses with TypeScript 7.0.2 or 7.1.2; this project's package.json does not declare typescript. To scan it without changing package.json, the lockfile or node_modules, run this command:\n  mise use -g npm:typescript@7.1.2\nThen rerun this scan. That is a global mise pin: a bare tsc in any directory without its own mise pin, including this project, becomes 7.1.2; undo with mise unuse -g npm:typescript. If mise is not installed, install and activate it first: https://mise.jdx.dev/getting-started.html"

	// detailOf reads the prepare_compiler action's detail and step state from the readiness JSON, and the text.
	detailOf := func(repo string) (detail string, executable bool, text string) {
		doc, readiness := checkProjectBothFormats(repo, pathWithStubNode("v24.9.9"))
		var prepare *readinessNextActionDoc
		for i := range doc.NextActions {
			if doc.NextActions[i].Kind == "prepare_compiler" {
				prepare = &doc.NextActions[i]
			}
		}
		Expect(prepare).NotTo(BeNil(), "%+v", doc.NextActions)
		return prepare.Detail, prepare.Executable, readiness
	}
	missingRepo := func(packageJSON string) string {
		repo := newTempGitRepo()
		commitFile(repo, "package.json", packageJSON)
		commitFile(repo, "tsconfig.json", `{"compilerOptions":{"module":"commonjs","moduleResolution":"node10"}}`+"\n")
		commitFile(repo, "src/a.ts", "export const A = 1;\n")
		commitFile(repo, coachConfigPath, `{"schema_version":"1","roots":["."]}`+"\n")
		return repo
	}

	It("a range that excludes 7.0.2, with nothing installed: the step stays not executable and its detail is the wording for that range, on every surface", func() {
		repo := missingRepo(`{"name":"app","private":true,"devDependencies":{"typescript":"^5.4.0"}}` + "\n")

		detail, executable, text := detailOf(repo)

		Expect(executable).To(BeFalse(), "the install cannot help, so the step is not executable")
		Expect(detail).To(Equal(missingA0("^5.4.0")), "readiness text: %s", text)
		expectWordingOnEverySurface(repo, missingA0("^5.4.0"))
	})

	It("no TypeScript declared and nothing installed: the step stays not executable and its detail is the undeclared wording, on every surface", func() {
		repo := missingRepo(`{"name":"app","private":true}` + "\n")

		detail, executable, text := detailOf(repo)

		Expect(executable).To(BeFalse())
		Expect(detail).To(Equal(undeclaredMissing), "readiness text: %s", text)
		expectWordingOnEverySurface(repo, undeclaredMissing)
	})

	DescribeTable("a range that excludes 7.0.2, however it is written, with nothing installed gets the wording on every surface",
		func(declared string) {
			repo := missingRepo(fmt.Sprintf(`{"name":"app","private":true,"devDependencies":{"typescript":%q}}`+"\n", declared))

			detail, executable, text := detailOf(repo)

			Expect(executable).To(BeFalse(), "the install cannot help, so the step is not executable")
			Expect(detail).To(Equal(missingA0(declared)), "readiness text: %s", text)
			expectWordingOnEverySurface(repo, missingA0(declared))
		},
		Entry("a caret range below 7.0.2", "^5"),
		Entry("a tilde range below 7.0.2", "~5.4"),
		Entry("a comparator range below 7.0.2", ">=5 <6"),
		Entry("an x-range below 7.0.2", "5.x"),
	)

	DescribeTable("a range that admits 7.0.2, with nothing installed, gets no wording on any surface",
		func(declared string) {
			repo := missingRepo(fmt.Sprintf(`{"name":"app","private":true,"devDependencies":{"typescript":%q}}`+"\n", declared))

			detail, _, _ := detailOf(repo)
			Expect(detail).NotTo(ContainSubstring("Coach analyses with TypeScript 7.0.2 or 7.1.2"), "detail: %s", detail)

			_, stderr, _ := runCoachCodesignalBaselineRaw(repo, "--project-language", "typescript")
			Expect(string(stderr)).NotTo(ContainSubstring("Coach analyses with TypeScript 7.0.2 or 7.1.2"), "scan stderr: %s", stderr)
		},
		Entry("a comparator the supported compiler satisfies", ">=5"),
		Entry("a caret range the supported compiler satisfies", "^7"),
		Entry("any version", "*"),
	)

	It("a range an install can satisfy, with nothing installed, does not get the wording: #1103 owns that case", func() {
		repo := missingRepo(`{"name":"app","private":true,"devDependencies":{"typescript":"~7.0.2"}}` + "\n")

		detail, _, _ := detailOf(repo)

		Expect(detail).NotTo(ContainSubstring("Coach analyses with TypeScript 7.0.2 or 7.1.2"), "detail: %s", detail)
		_, prepareStderr, _, _ := runCoachBinaryWithControllingTerminal(commandPath, repo, stubToolchainEnv(pathWithStubNode("v24.9.9")), "",
			"codesignal", "--baseline", "--prepare-compiler", "--project-language", "typescript")
		Expect(string(prepareStderr)).To(Equal("coach codesignal --baseline --prepare-compiler --project-language typescript: no executable mise compiler-setup choice is currently offered; nothing was set up.\n"), "the install can satisfy the range, so the --prepare-compiler line carries no wording")
	})
})

// detailBlockLines is a multi-line detail as the readiness text lays it out: each line on its own line, indented.
func detailBlockLines(wording string) string {
	var b strings.Builder
	for _, line := range strings.Split(wording, "\n") {
		b.WriteString("      " + line + "\n")
	}
	return b.String()
}
