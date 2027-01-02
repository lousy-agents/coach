package main

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("coach codesignal --init on a repository with Go and TypeScript", func() {
	It("AC-3.5: proposes for Go when it has more source files, and lists TypeScript's rules as off", func() {
		repo := newShopRepo()
		commitFile(repo, "web/src/app.ts", "export const one = 1\n")
		commitFile(repo, "web/src/app.test.ts", "export const two = 2\n")

		report, _ := runCoachInitLanguages(repo, nil)

		Expect(report.Language).To(Equal("go"))
		Expect(report.OtherLanguages).To(HaveLen(1))
		Expect(report.OtherLanguages[0].Language).To(Equal("typescript"))
		Expect(report.OtherLanguages[0].Files).To(Equal(1))
		Expect(report.OtherLanguages[0].Command).To(Equal("coach codesignal --init --project-language typescript"))
		text, _, _ := runCoachInit(repo)
		Expect(string(text)).To(ContainSubstring("Off: TypeScript import rules (1 file). Why: one policy reads one language.\n" +
			"  Turn on: coach codesignal --init --project-language typescript\n"))
	})

	It("AC-3.5: proposes for Go on a tie", func() {
		repo := newSinglePackageRepo()
		commitFile(repo, "web/app.ts", "export const one = 1\n")

		report, _ := runCoachInitLanguages(repo, nil)

		Expect(report.Language).To(Equal("go"))
		Expect(report.OtherLanguages).To(HaveLen(1))
	})

	It("AC-3.5: proposes for TypeScript when it has more source files, and lists Go's rules as off", Label("ts-project-backend"), func() {
		repo := newTypeScriptShopRepo()
		commitFile(repo, "tools/go.mod", "module example.com/tools\n\ngo 1.25\n")
		commitFile(repo, "tools/main.go", "package main\n\nfunc main() {}\n")

		report, _ := runCoachInitLanguages(repo, nil)

		Expect(report.Language).To(Equal("typescript"))
		Expect(report.Status).To(Equal("proposed"))
		Expect(report.OtherLanguages).To(HaveLen(1))
		Expect(report.OtherLanguages[0].Command).To(Equal("coach codesignal --init --project-language go"))
	})

	It("AC-2.8: proposes TypeScript beside an adopted Go policy, and names its own file", Label("ts-project-backend"), func() {
		skipWithoutRealTypeScriptCompiler()
		repo := newShopRepo()
		commitTypeScriptShop(repo)
		commitFile(repo, "package.json", tsRealCompilerPackageJSON(realTypescriptVersion()))
		installRealTypescriptCompiler(repo, true)
		commitFile(repo, initPolicyPath, initExistingGoPolicy)

		report, _ := runCoachInitLanguages(repo, nil, "--project-language", "typescript")

		Expect(report.Status).To(Equal("proposed"))
		Expect(report.PolicyPath).To(Equal(".lousy-agents/coach.typescript.json"))
		text, _, _ := runCoachInit(repo, "--project-language", "typescript")
		Expect(string(text)).To(ContainSubstring("coach codesignal --init --project-language typescript --output .lousy-agents/coach.typescript.json"))
		Expect(string(text)).To(ContainSubstring("coach codesignal --baseline --project-config .lousy-agents/coach.typescript.json"))
	})
})
