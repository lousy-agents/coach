package main

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// A project that declares TypeScript "^5" has a compiler that no supported-set pin satisfies, so the compiler gap stands
// even with 5.9.3 installed. With no mise pin there is no origin to offer, so no setup choice exists. Then the readiness
// report must not promise an executable prepare_compiler step, and --prepare-compiler must not report success.
var _ = Describe("A TypeScript project declaring typescript ^5 with no mise pin offers no prepare_compiler setup", func() {
	nothingToOfferRepo := func() string {
		repo := newTempGitRepo()
		commitFile(repo, "package.json", `{"name":"example","version":"1.0.0","devDependencies":{"typescript":"^5"}}`+"\n")
		commitFile(repo, "tsconfig.json", `{"compilerOptions":{}}`+"\n")
		commitFile(repo, "project.json", `{"schema_version":"1","roots":["."]}`+"\n")
		writeInstalledTypescript(repo, "5.9.3")
		return repo
	}

	It("reports the prepare_compiler next action with executable=false, in JSON and text", func() {
		repo := nothingToOfferRepo()

		doc, text := checkProjectBothFormats(repo, pathWithStubNode("v24.9.9"))

		var prepare *readinessNextActionDoc
		for i := range doc.NextActions {
			if doc.NextActions[i].Kind == "prepare_compiler" {
				prepare = &doc.NextActions[i]
			}
		}
		Expect(prepare).NotTo(BeNil(), "a compiler gap with no supported pin reports prepare_compiler: %+v", doc.NextActions)
		Expect(prepare.Executable).To(BeFalse(), "there is no choice to run, so the step is not executable: %+v", prepare)
		Expect(text).To(ContainSubstring("prepare_compiler (executable=false)"), "text: %s", text)
	})

	It("does not exit 0 when --prepare-compiler on a terminal has no choice to offer", func() {
		repo := nothingToOfferRepo()

		stdout, stderr, _, exitCode := runCoachBinaryWithControllingTerminal(commandPath, repo, stubToolchainEnv(pathWithStubNode("v24.9.9")), "",
			"codesignal", "--baseline", "--prepare-compiler", "--project-language", "typescript")

		Expect(exitCode).NotTo(Equal(0), "nothing is set up, so the command must not report success: stdout=%s stderr=%s", stdout, stderr)
	})
})
