package main

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/pkg/codesignal"
)

// Each cause the TypeScript search adds beside the unread handler can change layer-bypass findings and no others, so a base
// that is incomplete through one of them alone reads as scoped to architecture.layer_bypass, as every other search cause does.

var _ = Describe("a base side incomplete through a TypeScript search cause names layer_bypass alone (#1211)", Label("ts-project-backend"), func() {
	BeforeEach(func() {
		skipWithoutRealTypeScriptCompiler()
	})

	DescribeTable("the headline is scoped, the base coverage is incomplete, and the witness reads unknown",
		func(name, baseSource string, vendorExpress bool, extra, headChanges map[string]string) {
			repo := newTempGitRepo()
			commitUntracedRouteLab(repo, name, baseSource, vendorExpress)
			for path, contents := range extra {
				commitFile(repo, path, contents)
			}
			base := runGitInRepo(repo, "rev-parse", "HEAD")
			commitFiles(repo, headChanges)

			jsonOut, stderr, _ := runCoachCodesignalRaw(repo, base, "--project-config", "project.json", "--project-language", "typescript", "--format=json")
			text, _, _ := runCoachCodesignalRaw(repo, base, "--project-config", "project.json", "--project-language", "typescript", "--format=text")

			report := decodeCoachReport(jsonOut)
			Expect(firstScreenOf(string(text))).To(ContainSubstring(scopedBaseHeadline(base)), "stderr: %s", stderr)
			Expect(report.BaseProjectCoverage).NotTo(BeNil())
			Expect(report.BaseProjectCoverage.Complete).To(BeFalse())
			Expect(bypassChanges(report)).NotTo(BeEmpty())
			for _, change := range bypassChanges(report) {
				Expect(change.Lifecycle).To(Equal(codesignal.Lifecycle("unknown")))
			}
		},
		Entry("ts_reachability_untraced_route_receiver_gap", "pkg/handlers/register.ts", anyServerSource, true, nil, map[string]string{"pkg/handlers/register.ts": tsHandlersBypassFile}),
		Entry("ts_reachability_unread_route_path_gap", "pkg/handlers/register.ts", typedRouterSource("", `router.get(routePath, getUsers);`), true, nil, map[string]string{"pkg/handlers/register.ts": tsHandlersBypassFile}),
		Entry("ts_reachability_framework_types_unavailable", "pkg/handlers/register.ts", injectedRouterSource, false, nil, map[string]string{"pkg/handlers/register.ts": tsHandlersBypassFile}),
		Entry("ts_reachability_unmatched_sink_call_gap", "pkg/handlers/bypass.ts", prismaHandlersFile("@prisma/client"), false, map[string]string{
			"vendor/prisma-client/package.json": `{"name":"@prisma/client","types":"index.d.ts"}`,
			"vendor/prisma-client/index.d.ts":   tsGeneratedPrismaClientDTS,
		}, map[string]string{"vendor/prisma-client/package.json": tsPrismaClientPackageJSON}),
	)
})
