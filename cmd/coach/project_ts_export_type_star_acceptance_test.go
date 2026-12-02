package main

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/pkg/projectmodel"
)

// `export type * from` and `export type * as ns from` (TypeScript 5.0) are valid, and Prisma's prisma-client generator
// writes them (GitHub issue #1198). The upstream grammar Coach parses with rejects them, so these rows state what a user
// sees: the file counts as analysed, and the re-export keeps its type-only meaning for the layer rules, exactly as a
// native `export type { … } from` does.
const (
	tsExportTypeStarHandler       = "export type * from \"../db/d\";\n"
	tsExportTypeStarAsNSHandler   = "export type * as db from \"../db/d\";\n"
	tsExportStarValueHandler      = "export * from \"../db/d\";\n"
	tsExportTypeStarAndBrokenCode = "export type * from \"../db/d\";\n\nexport const broken = ;\n"
)

func commitExportTypeStarFixture(repo, handlerPath, handlerSource, policy string) {
	commitFile(repo, "package.json", tsRealCompilerPackageJSON(realTypescriptVersion()))
	commitFile(repo, "tsconfig.json", tsProjectTSConfigJSON)
	commitFile(repo, "pkg/db/d.ts", tsTypeOnlyDbFile)
	commitFile(repo, handlerPath, handlerSource)
	commitFile(repo, "project.json", policy)
	installRealTypescriptCompiler(repo, true)
}

func scanExportTypeStarFixture(repo string) scanOutcome {
	stdout, stderr, exitCode := runCoachCodesignalBaselineRaw(repo, "--project-config", "project.json", "--project-language", "typescript", "--format=json", "--fail-on-incomplete-coverage")
	return scanOutcome{stdout: stdout, stderr: stderr, exitCode: exitCode}
}

var _ = Describe("coach codesignal reads a TypeScript `export type * from` re-export as the type-only re-export it is (GitHub issue #1198)", Label("ts-project-backend"), func() {
	BeforeEach(func() {
		skipWithoutRealTypeScriptCompiler()
	})

	DescribeTable("with exclude_type_only_edges off, the forbidden re-export is a layer violation marked type-only, and the coverage is complete",
		func(handlerPath, handlerSource string) {
			repo := newTempGitRepo()
			commitExportTypeStarFixture(repo, handlerPath, handlerSource, goLayerPolicyConfigJSON)

			outcome := scanExportTypeStarFixture(repo)
			Expect(outcome.exitCode).To(Equal(0), "stderr: %s stdout: %.600s", outcome.stderr, outcome.stdout)

			report := decodeCoachReport(outcome.stdout)
			Expect(report.ProjectCoverage).NotTo(BeNil())
			Expect(report.ProjectCoverage.Complete).To(BeTrue(), "%+v", report.ProjectCoverage)
			Expect(report.ProjectChanges).To(HaveLen(1), "got %+v", report.ProjectChanges)
			change := report.ProjectChanges[0]
			Expect(change.RuleID).To(Equal("architecture.layer_violation"))
			Expect(change.MachineEvidence).To(HaveKeyWithValue("importer", handlerPath))
			Expect(change.MachineEvidence).To(HaveKeyWithValue("importee", "pkg/db/d.ts"))
			Expect(change.MachineEvidence).To(HaveKeyWithValue("removed_if_set", "exclude_type_only_edges"), "the same marker a native export type { … } from carries")
		},
		Entry("export type * from, in a .ts file", "pkg/handlers/h.ts", tsExportTypeStarHandler),
		Entry("export type * as ns from, in a .ts file", "pkg/handlers/h.ts", tsExportTypeStarAsNSHandler),
		Entry("export type * from, in a .tsx file", "pkg/handlers/h.tsx", tsExportTypeStarHandler),
		Entry("export type * as ns from, in a .tsx file", "pkg/handlers/h.tsx", tsExportTypeStarAsNSHandler),
		Entry("a native export type { … } from (control)", "pkg/handlers/h.ts", tsExportTypeFromHandler),
	)

	DescribeTable("with exclude_type_only_edges on, the type-only re-export is dropped, and a value re-export is not",
		func(handlerSource string, wantViolations int) {
			repo := newTempGitRepo()
			commitExportTypeStarFixture(repo, "pkg/handlers/h.ts", handlerSource, policyWithExcludeTypeOnlyEdges("true"))

			outcome := scanExportTypeStarFixture(repo)
			Expect(outcome.exitCode).To(Equal(0), "stderr: %s stdout: %.600s", outcome.stderr, outcome.stdout)

			report := decodeCoachReport(outcome.stdout)
			Expect(report.ProjectCoverage).NotTo(BeNil())
			Expect(report.ProjectCoverage.Complete).To(BeTrue(), "%+v", report.ProjectCoverage)
			Expect(report.ProjectChanges).To(HaveLen(wantViolations), "got %+v", report.ProjectChanges)
		},
		Entry("export type * from", tsExportTypeStarHandler, 0),
		Entry("export type * as ns from", tsExportTypeStarAsNSHandler, 0),
		Entry("export * from, a value re-export (control)", tsExportStarValueHandler, 1),
	)

	It("still makes the coverage incomplete when the file also holds a genuine syntax error", func() {
		repo := newTempGitRepo()
		commitExportTypeStarFixture(repo, "pkg/handlers/h.ts", tsExportTypeStarAndBrokenCode, goLayerPolicyConfigJSON)

		outcome := scanExportTypeStarFixture(repo)
		Expect(outcome.exitCode).To(Equal(3), "stderr: %s stdout: %.600s", outcome.stderr, outcome.stdout)

		coverage := decodeCoachReport(outcome.stdout).ProjectCoverage
		Expect(coverage).NotTo(BeNil())
		Expect(containsFileDiagnostic(coverage.Diagnostics, projectmodel.DiagFileSyntaxError, "pkg/handlers/h.ts")).To(BeTrue(), "%+v", coverage.Diagnostics)
		Expect(coverage.Complete).To(BeFalse(), "%+v", coverage)
	})
})
