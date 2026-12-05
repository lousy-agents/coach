package main

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/pkg/codesignal"
)

// tsUnenteredHandlerFile models a handler the search cannot enter, so a row about an unsearched handler finds it by this
// name rather than by its shape. The handler is a member access (handlers.listUsers), which the search never enters, and its
// body calls the data layer directly, so a bypass could be in it.
const tsUnenteredHandlerFile = "import { PrismaClient } from \"@prisma/client\";\n\nconst prisma = new PrismaClient();\n\ninterface App {\n  get(path: string, handler: (req: unknown, res: unknown) => void): void;\n}\ndeclare const app: App;\n\nconst handlers = {\n  listUsers: async (req: unknown, res: unknown) => {\n    const users = await prisma.user.findMany();\n    console.log(users, req, res);\n  },\n};\n\napp.get(\"/users\", handlers.listUsers);\n"

// A call left unfollowed makes the search bounded whatever else the walk left unverified (#1136, Key A's blockers on the second
// head). The incomplete-coverage warning is withheld only when helper calls are the sole gap, and never for a search cut short.
var _ = Describe("The TypeScript bypass bound holds beside another gap and under a search cut short", Label("ts-project-backend"), func() {
	scan := func(repo string) (text []byte, report *codesignal.Report, exitCode int) {
		args := []string{"--project-config", "project.json", "--project-language", "typescript", "--fail-on-incomplete-coverage"}
		jsonOut, _, exitCode := runCoachCodesignalBaselineRaw(repo, append(append([]string{}, args...), "--format=json")...)
		text, _, _ = runCoachCodesignalBaselineRaw(repo, append(append([]string{}, args...), "--format=text")...)
		return text, decodeCoachReport(jsonOut), exitCode
	}
	diagnosticKinds := func(report *codesignal.Report) []string {
		var kinds []string
		for _, diagnostic := range report.Diagnostics {
			kinds = append(kinds, diagnostic.Kind)
		}
		return kinds
	}

	BeforeEach(func() {
		skipWithoutRealTypeScriptCompiler()
	})

	When("the search was cut short and the helper files carry calls the walk leaves unfollowed", func() {
		It("is incomplete, exits 3, and keeps the incomplete-coverage warning", func() {
			repo := boundedBypassRepo(map[string]string{
				"pkg/handlers/users.ts": tsBoundedHelperHandlerFile,
				"pkg/util/users.ts":     tsBoundedHelperFile,
			})
			commitFile(repo, "project.json", tsLayerBypassAmbiguousConfigJSON)

			_, report, exitCode := scan(repo)

			Expect(exitCode).To(Equal(3))
			Expect(report.ProjectProvenance.Head.Coverage.Bypass).To(Equal("incomplete"))
			Expect(diagnosticKinds(report)).To(ContainElement("project_layer_bypass_coverage_incomplete"), "a cut-short search is not excused by a helper-call gap")
		})
	})
})
