package main

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const layerBypassRuleID = "architecture.layer_bypass"

// GitHub issue #1111, criterion 9: a layer_bypass whose route is registered in a test file follows --scope too. A route
// registered in a test file that reaches a query without the required layer is no finding under the default scope, and is
// one, stamped test_only, under --scope all; the same shape in a production file is reported, and stamped production,
// under both.
var _ = Describe("The layer bypass rule follows --scope for TypeScript (GitHub issue #1111)", Label("ts-project-backend"), func() {
	BeforeEach(func() {
		skipWithoutRealTypeScriptCompiler()
	})

	repoWithBypassIn := func(path string) string {
		repo := newTempGitRepo()
		commitFile(repo, "package.json", tsRealCompilerPackageJSON(realTypescriptVersion()))
		commitFile(repo, "tsconfig.json", tsProjectTSConfigJSON)
		commitFile(repo, "pkg/db/d.ts", tsRealDbFile)
		commitFile(repo, "pkg/service/svc.ts", tsServiceNoopFile)
		commitFile(repo, "vendor/prisma-client/package.json", tsPrismaClientPackageJSON)
		commitFile(repo, "vendor/prisma-client/index.ts", tsPrismaClientIndexTS)
		commitFile(repo, path, tsHandlersBypassFile)
		commitFile(repo, "project.json", tsLayerBypassRequiredConfigJSON)
		installRealTypescriptCompiler(repo, true)
		return repo
	}

	scan := func(repo string, scope ...string) []byte {
		args := append([]string{"--project-config", "project.json", "--project-language", "typescript", "--format=json"}, scope...)
		stdout, stderr, exitCode := runCoachCodesignalBaselineRaw(repo, args...)
		Expect(exitCode).To(Equal(0), "stderr: %s stdout: %.400s", stderr, stdout)
		return stdout
	}

	When("the route that bypasses the required layer is registered in a test file", func() {
		It("reports no bypass at the default scope", func() {
			stdout := scan(repoWithBypassIn("pkg/handlers/bypass.test.ts"))

			Expect(projectChangesOf(stdout, layerBypassRuleID)).To(BeEmpty(), "the test file is out of scope: %.800s", stdout)
		})

		It("reports the bypass, stamped test_only, under --scope all", func() {
			stdout := scan(repoWithBypassIn("pkg/handlers/bypass.test.ts"), "--scope", "all")

			changes := projectChangesOf(stdout, layerBypassRuleID)
			Expect(changes).To(HaveLen(1), "%.800s", stdout)
			Expect(changes[0].PrimaryAnchor.Path).To(Equal("pkg/handlers/bypass.test.ts"))
			Expect(changes[0].SourceScope).To(Equal("test_only"))
		})
	})

	When("the route that bypasses the required layer is registered in a production file", func() {
		DescribeTable("the bypass is reported, and stamped production, under both scopes",
			func(scope []string) {
				stdout := scan(repoWithBypassIn("pkg/handlers/bypass.ts"), scope...)

				changes := projectChangesOf(stdout, layerBypassRuleID)
				Expect(changes).To(HaveLen(1), "%.800s", stdout)
				Expect(changes[0].PrimaryAnchor.Path).To(Equal("pkg/handlers/bypass.ts"))
				Expect(changes[0].SourceScope).To(Equal("production"))
			},
			Entry("under the default scope", []string(nil)),
			Entry("under --scope all", []string{"--scope", "all"}),
		)
	})
})

// The Go bypass search loads the module's packages without their tests, so a test file is on no path under either scope. The
// row pins that, so a change that loaded tests would have to choose its scope behavior first.
var _ = Describe("The layer bypass rule for Go never reads a test file's calls, under either scope (GitHub issue #1111)", func() {
	const policy = `{"schema_version":"1","roots":["."],"layers":[{"name":"handlers","prefixes":["pkg/handlers"]},{"name":"service","prefixes":["pkg/service"]},{"name":"db","prefixes":["pkg/db"]}],"required_layer":"service"}` + "\n"

	DescribeTable("a handler in a test file that calls the db without the service is no bypass",
		func(scope []string) {
			repo := newTempGitRepo()
			commitFile(repo, "go.mod", "module example.com/bypassapp\n\ngo 1.25\n")
			commitFile(repo, "pkg/db/db.go", "package db\n\nfunc Query() string { return \"q\" }\n")
			commitFile(repo, "pkg/service/service.go", "package service\n\nfunc Noop() {}\n")
			commitFile(repo, "pkg/handlers/handlers_test.go", "package handlers\n\nimport (\n\t\"net/http\"\n\n\t\"example.com/bypassapp/pkg/db\"\n)\n\nfunc Handle(w http.ResponseWriter, r *http.Request) { _ = db.Query() }\n\nfunc init() { http.HandleFunc(\"/x\", Handle) }\n")
			commitFile(repo, "project.json", policy)

			args := append([]string{"--project-config", "project.json", "--format=json"}, scope...)
			stdout, stderr, exitCode := runCoachCodesignalBaselineRaw(repo, args...)

			Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
			Expect(projectChangesOf(stdout, layerBypassRuleID)).To(BeEmpty(), "%.800s", stdout)
		},
		Entry("under the default scope", []string(nil)),
		Entry("under --scope all", []string{"--scope", "all"}),
	)
})
