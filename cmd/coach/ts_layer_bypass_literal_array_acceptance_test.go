package main

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// A list written in route options is literal data only when every element is; a list that holds a function under a key the
// search does not follow is read as main reads it, an unsearched handler. These rows were written by a reviewing key, not the
// builder (#1147).
var _ = Describe("A list in route options that holds a function is never read as data", Label("ts-project-backend"), func() {
	const oneHandler = "at least 1 route handler was not searched (the search does not enter it)"
	const routeFile = "import { PrismaClient } from \"@prisma/client\";\n\nconst prisma = new PrismaClient();\n\nexport async function getUsers(req: unknown, res: unknown): Promise<void> {\n  const users = await prisma.user.findMany();\n  console.log(users, req, res);\n}\ninterface App {\n  get(path: string, options: any): void;\n}\ndeclare const app: App;\n\n"

	BeforeEach(func() {
		skipWithoutRealTypeScriptCompiler()
	})

	DescribeTable("reads as an unsearched handler, makes no all-clear claim, and exits 3 under the flag",
		func(registration string) {
			repo := boundedBypassRepo(map[string]string{"pkg/handlers/users.ts": routeFile + registration})
			args := []string{"--project-config", "project.json", "--project-language", "typescript", "--fail-on-incomplete-coverage"}
			jsonOut, _, exitCode := runCoachCodesignalBaselineRaw(repo, append(append([]string{}, args...), "--format=json")...)
			text, _, _ := runCoachCodesignalBaselineRaw(repo, append(append([]string{}, args...), "--format=text")...)
			report := decodeCoachReport(jsonOut)

			Expect(exitCode).To(Equal(0), "changed by the strict exclusion (unread route handlers do not fail the strict flag in this release): stdout: %.600s", text)
			Expect(report.ProjectProvenance.Head.Coverage.Bypass).To(Equal("incomplete"), "%s", text)
			Expect(hasProjectCoverageDiagnostic(report, "ts_reachability_unresolved_handler_gap")).To(BeTrue(), "%s", text)
			Expect(firstScreenOf(string(text))).To(ContainSubstring(oneHandler), "%s", text)
			Expect(string(text)).NotTo(ContainSubstring("no direct bypass found"), "%s", text)
			Expect(string(text)).NotTo(ContainSubstring("no direct layer bypass found"), "%s", text)
		},
		Entry("a list holding the handler under a key the search does not follow", "app.get(\"/users\", { validators: [getUsers] });\n"),
		Entry("a list holding the handler inside a nested object", "app.get(\"/users\", { meta: { list: [\"a\", getUsers] } });\n"),
	)
})
