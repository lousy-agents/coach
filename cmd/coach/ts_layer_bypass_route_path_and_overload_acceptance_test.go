package main

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// A call to get, post or the like with a string-literal path is a route registration whatever the path text says, as on main,
// so a handler it names is searched. A handler name is searched through the declaration that holds its body: the
// implementation of an overload set. A name with no body anywhere in the snapshot is a handler the search did not enter. These
// rows were written by a reviewing key, not the builder (#1147).
var _ = Describe("A named route handler is searched through its body, whatever the route path looks like", Label("ts-project-backend"), func() {
	const head = "import { PrismaClient } from \"@prisma/client\";\n\nconst prisma = new PrismaClient();\n\nexport async function getUsers(req: unknown, res: unknown): Promise<void> {\n  const users = await prisma.user.findMany();\n  console.log(users, req, res);\n}\ninterface App {\n  get(path: unknown, ...handlers: unknown[]): void;\n}\ndeclare const app: App;\n\n"

	scan := func(registration string) (text []byte, ruleIDs map[string]bool, gap bool, exitCode int) {
		repo := boundedBypassRepo(map[string]string{"pkg/handlers/users.ts": head + registration})
		args := []string{"--project-config", "project.json", "--project-language", "typescript", "--fail-on-incomplete-coverage"}
		jsonOut, _, exitCode := runCoachCodesignalBaselineRaw(repo, append(append([]string{}, args...), "--format=json")...)
		text, _, _ = runCoachCodesignalBaselineRaw(repo, append(append([]string{}, args...), "--format=text")...)
		report := decodeCoachReport(jsonOut)
		return text, projectChangeRuleIDs(report.ProjectChanges), hasProjectCoverageDiagnostic(report, "ts_reachability_unresolved_handler_gap"), exitCode
	}
	expectNoAllClear := func(text []byte) {
		ExpectWithOffset(1, string(text)).NotTo(ContainSubstring("no direct bypass found"), "%s", text)
		ExpectWithOffset(1, string(text)).NotTo(ContainSubstring("no direct layer bypass found"), "%s", text)
	}

	BeforeEach(func() {
		skipWithoutRealTypeScriptCompiler()
	})

	DescribeTable("a handler registered under any string-literal path is searched, so its bypass is found",
		func(registration string) {
			text, ruleIDs, _, _ := scan(registration)

			Expect(ruleIDs).To(HaveKey("architecture.layer_bypass"), "the handler calls the data layer directly: %s", text)
			expectNoAllClear(text)
		},
		Entry("a path with no leading slash", "app.get(\"users\", getUsers);\n"),
		Entry("an empty path, as under a mount prefix", "app.get(\"\", getUsers);\n"),
		Entry("a path with a parameter and no leading slash", "app.get(\"users/:id\", getUsers);\n"),
		Entry("a path written as a pattern", "app.get(\"(.*)\", getUsers);\n"),
		Entry("a path written as a template literal with a substitution", "const id = \"1\";\napp.get(`/users/${id}`, getUsers);\n"),
	)

	It("searches an overloaded handler through its implementation, so a bypass in the implementation is found", func() {
		text, ruleIDs, _, _ := scan("export function h(req: unknown): void;\nexport function h(req: unknown, res?: unknown): void {\n  void prisma.user.findMany();\n  console.log(req, res);\n}\napp.get(\"/users\", h);\n")

		Expect(ruleIDs).To(HaveKey("architecture.layer_bypass"), "the implementation calls the data layer directly: %s", text)
		expectNoAllClear(text)
	})

	It("counts a handler declared only as an ambient function as not searched, and makes no all-clear claim", func() {
		text, _, gap, exitCode := scan("declare function h(req: unknown, res: unknown): void;\napp.get(\"/users\", h);\n")

		Expect(exitCode).To(Equal(0), "changed by the strict exclusion (unread route handlers do not fail the strict flag in this release): stdout: %.600s", text)
		Expect(gap).To(BeTrue(), "%s", text)
		expectNoAllClear(text)
	})
})
