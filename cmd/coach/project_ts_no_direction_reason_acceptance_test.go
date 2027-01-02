package main

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const noDirectionReason = "no two parts of the code depend on each other in one direction only"

// newShopWithUnrelatedParts is a TypeScript shop whose parts import nothing of each other that resolves.
func newShopWithUnrelatedParts(routesImport string) string {
	GinkgoHelper()
	repo := newTypeScriptShopRepo()
	commitFile(repo, "src/services/billing.ts", "export const bill = () => 1\n")
	commitFile(repo, "src/routes/orders.ts", "import '"+routesImport+"'\n\nexport const orders = () => 1\n")
	return repo
}

var _ = Describe("why coach codesignal --init proposes no rule for a TypeScript project (TRUE-1)", Label("ts-project-backend"), func() {
	It("TRUE-1: names the import under a part that did not resolve, and does not say the parts are unrelated", func() {
		repo := newShopWithUnrelatedParts("../database/client")

		report, _ := runCoachInitLanguages(repo, nil)

		Expect(report.Status).To(Equal("no_rules"))
		Expect(report.Rules[0].Reason).NotTo(ContainSubstring(noDirectionReason))
		Expect(report.Rules[0].Reason).To(And(ContainSubstring(`"../database/client"`), ContainSubstring("src/routes/orders.ts"), ContainSubstring("did not resolve")))
		Expect(report.NextAction.Kind).To(Equal("scan"))
	})

	DescribeTable("TRUE-1: still says so where every import of code under the parts resolved",
		func(file, contents string) {
			repo := newShopWithUnrelatedParts("node:path")
			commitFile(repo, file, contents)

			report, _ := runCoachInitLanguages(repo, nil)

			Expect(report.Rules[0].Reason).To(Equal(noDirectionReason))
		},
		Entry("a stylesheet that names no file is not code", "src/services/billing.ts", "import './billing.css'\n\nexport const bill = () => 1\n"),
		Entry("an import that names no file outside every part is not under one", "src/index.ts", "import './gone'\n"),
	)
})

var _ = Describe("what coach codesignal --init asks for where an import it could not follow may be correct (TRUE-1)", Label("ts-project-backend"), func() {
	DescribeTable("TRUE-1: offers a scan, not a fix and rerun that cannot succeed",
		func(configure func(repo string), specifier string) {
			repo := newShopWithUnrelatedParts(specifier)
			configure(repo)

			report, _ := runCoachInitLanguages(repo, nil)

			Expect(report.Status).To(Equal("no_rules"))
			Expect(report.Rules[0].Reason).NotTo(ContainSubstring(noDirectionReason))
			Expect(report.Rules[0].Reason).NotTo(ContainSubstring("Fix the path"))
			Expect(report.Rules[0].Reason).NotTo(ContainSubstring("Fix and commit"))
			Expect(report.Rules[0].Reason).To(ContainSubstring(specifier))
			Expect(report.NextAction.Kind).To(Equal("scan"))
			Expect(report.NextAction.Command).To(HaveValue(Equal("coach codesignal --baseline")))
		},
		Entry("a committed .vue file", func(repo string) {
			commitFile(repo, "src/services/App.vue", "<template/>\n")
		}, "../services/App.vue"),
		Entry("a generated file left out of git", func(repo string) {
			commitFile(repo, ".gitignore", "node_modules/\nsrc/generated/\n")
			commitFile(repo, "src/services/keep.ts", "export {}\n")
		}, "../generated/client"),
		Entry("a .vue file through a baseUrl alias", func(repo string) {
			commitFile(repo, "tsconfig.json", `{"compilerOptions":{"module":"esnext","moduleResolution":"bundler","noEmit":true,"baseUrl":"src","paths":{"@/*":["*"]}},"include":["src"]}`)
			commitFile(repo, "src/services/App.vue", "<template/>\n")
		}, "@/services/App.vue"),
	)
})
