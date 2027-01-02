package main

import (
	"regexp"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// A project that declares a TypeScript version Coach does not support, with no supported compiler found, is told the one
// command that scans it without changing the project: a global mise pin of the supported compiler. The wording is the
// same in the readiness output and in the scan's stderr. No message suggests npm install. The exact sentences are pinned
// once the wording is confirmed; these rows pin its structure.
var _ = Describe("A project declaring an unsupported TypeScript version is told the mise pin of the supported compiler", Label("ts-project-backend"), func() {
	const miseCommand = "mise use -g npm:typescript@7.1.2"
	const miseLink = "https://mise.jdx.dev/getting-started.html"
	const supportedSentence = "Coach analyses with TypeScript 7.0.2 or 7.1.2."
	const a0Declared = "Coach analyses with TypeScript 7.0.2 or 7.1.2. This project declares ^5.0.0 (installed 5.9.3). To scan it without changing the project, make 7.1.2 available through mise, with this command:\n  mise use -g npm:typescript@7.1.2\nThat is a global mise pin: a bare tsc in any directory without its own mise pin, including this project, becomes 7.1.2; undo with mise unuse -g npm:typescript. If mise is not installed, install and activate it first: https://mise.jdx.dev/getting-started.html"
	const a0Undeclared = "Coach analyses with TypeScript 7.0.2 or 7.1.2; this project's package.json does not declare typescript. To scan it without changing package.json, the lockfile or node_modules, run this command:\n  mise use -g npm:typescript@7.1.2\nThen rerun this scan. That is a global mise pin: a bare tsc in any directory without its own mise pin, including this project, becomes 7.1.2; undo with mise unuse -g npm:typescript. If mise is not installed, install and activate it first: https://mise.jdx.dev/getting-started.html"
	npmInstall := regexp.MustCompile(`(?i)npm install`)

	unsupportedRepo := func() string {
		repo := newTempGitRepo()
		commitFile(repo, "package.json", `{"name":"example","version":"1.0.0","devDependencies":{"typescript":"^5.0.0"}}`+"\n")
		commitFile(repo, "tsconfig.json", `{"compilerOptions":{"module":"commonjs","moduleResolution":"node10"}}`+"\n")
		commitFile(repo, "src/a.ts", "export const A = 1;\n")
		commitFile(repo, coachConfigPath, `{"schema_version":"1","roots":["."]}`+"\n")
		writeInstalledTypescript(repo, "5.9.3")
		return repo
	}

	It("the readiness text names the mise pin of TypeScript 7.1.2, with its link, and never npm install", func() {
		repo := unsupportedRepo()

		_, text := checkProjectBothFormats(repo, pathWithStubNode("v24.9.9"))

		Expect(text).To(ContainSubstring(detailBlockLines(a0Declared)), "readiness text lays the wording out line by line: %s", text)
		Expect(text).To(ContainSubstring(miseCommand), "text: %s", text)
		Expect(text).To(ContainSubstring(miseLink), "text: %s", text)
		Expect(npmInstall.MatchString(text)).To(BeFalse(), "no message suggests npm install: %s", text)
	})

	It("the readiness JSON carries the same mise pin in its prepare_compiler next action", func() {
		repo := unsupportedRepo()

		doc, _ := checkProjectBothFormats(repo, pathWithStubNode("v24.9.9"))

		var prepare *readinessNextActionDoc
		for i := range doc.NextActions {
			if doc.NextActions[i].Kind == "prepare_compiler" {
				prepare = &doc.NextActions[i]
			}
		}
		Expect(prepare).NotTo(BeNil(), "an unsupported declaration with no supported compiler reports prepare_compiler: %+v", doc.NextActions)
		Expect(prepare.Detail).To(Equal(a0Declared), "%+v", prepare)
		Expect(prepare.Detail).To(ContainSubstring(miseLink), "%+v", prepare)
		Expect(npmInstall.MatchString(prepare.Detail)).To(BeFalse(), "%+v", prepare)
	})

	It("the scan's stderr carries the same mise pin, names no npm install, and still exits 2", func() {
		repo := unsupportedRepo()

		_, stderr, exitCode := runCoachCodesignalBaselineEnv(repo, pathWithStubNodeBeforeHost("v24.9.9"), "--project-language", "typescript")

		message := string(stderr)
		Expect(exitCode).To(Equal(2), "stderr: %s", message)
		Expect(message).To(ContainSubstring(forUserWithMise(a0Declared, "coach codesignal --baseline --project-language typescript")), "stderr: %s", message)
		Expect(message).To(ContainSubstring(miseCommand), "stderr: %s", message)
		Expect(strings.Contains(strings.ToLower(message), "npm install")).To(BeFalse(), "stderr: %s", message)
	})

	It("a project that declares no TypeScript is told the global pin in the variant wording, on the readiness text and the scan's stderr", func() {
		repo := newTempGitRepo()
		commitFile(repo, "package.json", `{"name":"example","version":"1.0.0"}`+"\n")
		commitFile(repo, "tsconfig.json", `{"compilerOptions":{"module":"commonjs","moduleResolution":"node10"}}`+"\n")
		commitFile(repo, "src/a.ts", "export const A = 1;\n")
		commitFile(repo, coachConfigPath, `{"schema_version":"1","roots":["."]}`+"\n")
		writeInstalledTypescript(repo, "5.9.3")

		_, text := checkProjectBothFormats(repo, pathWithStubNode("v24.9.9"))
		_, stderr, exitCode := runCoachCodesignalBaselineEnv(repo, pathWithStubNodeBeforeHost("v24.9.9"), "--project-language", "typescript")

		Expect(text).To(ContainSubstring(detailBlockLines(a0Undeclared)), "readiness text lays the wording out line by line: %s", text)
		Expect(exitCode).To(Equal(2), "stderr: %s", stderr)
		Expect(string(stderr)).To(ContainSubstring(forUserWithMise(a0Undeclared, "coach codesignal --baseline --project-language typescript")), "stderr: %s", stderr)
		Expect(npmInstall.MatchString(string(stderr))).To(BeFalse(), "stderr: %s", stderr)
	})
})
