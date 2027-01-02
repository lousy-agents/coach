package main

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const tsBaseURLCause = "ts_base_url_unresolved_import"

func commitBaseURLFixture(repo, specifier, tsconfig, base string) {
	GinkgoHelper()
	commitTypeScriptTypeOnlyFixture(repo, "import { Name } from \""+specifier+"\";\n\nexport const used = Name;\n", goLayerPolicyConfigJSON)
	commitFile(repo, "tsconfig.json", tsconfig)
	if base != "" {
		commitFile(repo, "config/base.json", base)
	}
	installRealTypescriptCompiler(repo, true)
}

var _ = Describe("coach codesignal on a TypeScript project that declares baseUrl (#1632)", Label("ts-project-backend"), func() {
	BeforeEach(func() {
		skipWithoutRealTypeScriptCompiler()
	})

	DescribeTable("ALIAS-1: reports the forbidden handlers -> db import written through it",
		func(specifier, tsconfig, base string) {
			repo := newTempGitRepo()
			commitBaseURLFixture(repo, specifier, tsconfig, base)

			report, raw := runTypeScriptBaseline(repo, "--format=json")

			Expect(report.ProjectChanges).To(HaveLen(1), "got %s", raw)
			Expect(report.ProjectChanges[0].RuleID).To(Equal("architecture.layer_violation"))
			Expect(report.ProjectChanges[0].MachineEvidence).To(HaveKeyWithValue("importee", "pkg/db/d.ts"))
			Expect(report.ProjectCoverage.Complete).To(BeTrue(), "%+v", report.ProjectCoverage)
		},
		Entry("baseUrl alone", "db/d", `{"compilerOptions":{"module":"commonjs","baseUrl":"pkg"}}`, ""),
		Entry("baseUrl with paths", "@/db/d", `{"compilerOptions":{"module":"commonjs","baseUrl":"pkg","paths":{"@/*":["*"]}}}`, ""),
		Entry("baseUrl and paths inherited through extends", "@/db/d", `{"extends":"./config/base.json"}`,
			`{"compilerOptions":{"module":"commonjs","baseUrl":"../pkg","paths":{"@/*":["*"]}}}`),
	)

	It("ALIAS-2: fails --fail-on-incomplete-coverage on an alias that names no file, naming baseUrl", func() {
		repo := newTempGitRepo()
		commitBaseURLFixture(repo, "@/db/gone", `{"compilerOptions":{"module":"commonjs","baseUrl":"pkg","paths":{"@/*":["*"]}}}`, "")

		stdout, stderr, exitCode := runCoachCodesignalBaselineRaw(repo, "--project-config", "project.json", "--project-language", "typescript", "--format=json", "--fail-on-incomplete-coverage")

		Expect(exitCode).NotTo(Equal(0), "stderr: %s stdout: %s", stderr, stdout)
		report := decodeCoachReport(stdout)
		Expect(report.ProjectCoverage.Complete).To(BeFalse())
		Expect(projectDiagnosticsByCode(report)[tsBaseURLCause]).To(ContainElement(And(ContainSubstring("@/db/gone"), ContainSubstring("baseUrl"), ContainSubstring(`"paths"`))))
	})

	It("ALIAS-1: --init sees the direction that imports through baseUrl follow", func() {
		repo := newTypeScriptShopRepo()
		commitFile(repo, "tsconfig.json", `{"compilerOptions":{"module":"esnext","moduleResolution":"bundler","noEmit":true,"baseUrl":"src","paths":{"@/*":["*"]}},"include":["src"]}`)
		commitFile(repo, "src/routes/orders.ts", "import { query } from '@/db/client'\n\nexport const orders = () => query('orders')\n")
		commitFile(repo, "src/services/billing.ts", "import { query } from 'db/client'\n\nexport const bill = () => query('bill')\n")

		report, _ := runCoachInitLanguages(repo, nil)

		Expect(report.Status).To(Equal("proposed"))
		Expect(report.Policy.ForbiddenImports).To(Equal([]struct{ From, To string }{{"src-db", "src-routes"}, {"src-db", "src-services"}}))
	})
})
