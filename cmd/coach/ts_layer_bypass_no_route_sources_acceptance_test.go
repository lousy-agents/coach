package main

import (
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/pkg/codesignal"
)

const noRouteSourcesCode = "ts_reachability_no_route_sources"

// noRouteSourcesMessage lists the registrations the search enters, from the sidecar's one definition of them, so a project
// whose routes are files reads why nothing was searched.
const noRouteSourcesMessage = "the scan entered no route handler, so the layer-bypass search had nothing to search. " +
	"It enters a handler registered by name with get, post, put, patch, delete or all, at a route path, on an app or router typed by express's declarations " +
	`(for example app.get("/users", listUsers)); routes declared by files are not registrations it reads. ` +
	"To clear this, run without --fail-on-incomplete-coverage, or remove required_layer, which turns the bypass search off."

// scaffoldRequiredLayerPolicy puts the scaffold's app directory in three layers and asks for the bypass search: ui must
// reach db through service.
const scaffoldRequiredLayerPolicy = `{"schema_version":"1","language":"typescript","roots":["."],"layers":[{"name":"ui","prefixes":["app/ui"]},{"name":"service","prefixes":["app/service"]},{"name":"db","prefixes":["app/db"]}],"forbidden_imports":[{"from":"ui","to":"db"}],"required_layer":"service"}` + "\n"

var scaffoldLayerFiles = map[string]string{
	"app/db/client.ts":     "export function query(): number[] {\n  return [];\n}\n",
	"app/service/users.ts": "import { query } from \"../db/client\";\n\nexport function users(): number[] {\n  return query();\n}\n",
	"app/ui/view.ts":       "import { users } from \"../service/users\";\n\nexport const view = users().length;\n",
}

// tsEnteredHealthRouteFile registers a named handler the bypass search enters and that calls no data layer, for a row about
// something else that still needs the search to have entered a route handler, so the no-route cause does not apply.
const tsEnteredHealthRouteFile = "interface App {\n  get(path: string, handler: (req: unknown, res: unknown) => void): void;\n}\ndeclare const app: App;\n\nexport function health(req: unknown, res: unknown): void {\n  console.log(req, res);\n}\napp.get(\"/health\", health);\n"

func noRouteSourcesMessages(report *codesignal.Report) []string {
	var messages []string
	if report.ProjectCoverage == nil {
		return nil
	}
	for _, diagnostic := range report.ProjectCoverage.Diagnostics {
		if diagnostic.Code == noRouteSourcesCode {
			messages = append(messages, diagnostic.Message)
		}
	}
	return messages
}

var _ = Describe("coach codesignal --project-language typescript does not call a bypass search over no route handler complete", Label("real-mise"), Label("ts-project-backend"), func() {
	BeforeEach(func() {
		skipWithoutRealTypeScriptCompiler()
	})

	scaffolds := map[string]func(policy string, extra map[string]string) string{
		"next": nextScaffoldRepo,
		"react-router": func(policy string, extra map[string]string) string {
			return reactRouterScaffoldRepo(policy, extra, false)
		},
	}

	scan := func(repo string, args ...string) (*codesignal.Report, string, int) {
		GinkgoHelper()
		toolchain := newTSToolchain(true)
		common := append([]string{"--project-language", "typescript", "--no-interactive", "--fail-on-incomplete-coverage"}, args...)
		stdout, stderr, exitCode := toolchain.run(repo, append(common, "--format=json")...)
		Expect(stdout).NotTo(BeEmpty(), "stderr: %s", stderr)
		text, _, _ := toolchain.run(repo, common...)
		return decodeCoachReport(stdout), strings.SplitN(string(text), "\n\n", 2)[0], exitCode
	}

	DescribeTable("names the cause, leaves the bypass search incomplete, makes no clean claim and exits 3 on a scaffold whose routes are files",
		func(scaffold string) {
			repo := scaffolds[scaffold](scaffoldRequiredLayerPolicy, scaffoldLayerFiles)

			report, firstScreen, exitCode := scan(repo, "--baseline")

			Expect(noRouteSourcesMessages(report)).To(Equal([]string{noRouteSourcesMessage}))
			Expect(report.ProjectProvenance.Head.Coverage.Bypass).To(Equal("incomplete"))
			Expect(firstScreen).To(ContainSubstring("no route handler was entered"))
			Expect(firstScreen).NotTo(ContainSubstring("no direct bypass found"))
			Expect(exitCode).To(Equal(3))
		},
		Entry("create-next-app 16.4.6, app router", "next"),
		Entry("create-react-router 8.5.3", "react-router"),
	)

	It("keeps an introduced layer violation introduced while the cause is present", func() {
		repo := nextScaffoldRepo(scaffoldRequiredLayerPolicy, scaffoldLayerFiles)
		base := runGitInRepo(repo, "rev-parse", "HEAD")
		commitFile(repo, "app/ui/view.ts", "import { query } from \"../db/client\";\n\nexport const view = query().length;\n")

		report, _, _ := scan(repo, "--base", base)

		Expect(noRouteSourcesMessages(report)).To(Equal([]string{noRouteSourcesMessage}))
		Expect(changeLifecycles(report, "architecture.layer_violation")).To(Equal([]codesignal.Lifecycle{"introduced"}))
	})

	It("raises nothing on the same scaffold when no required_layer asks for the bypass search", func() {
		repo := nextScaffoldRepo(nextLayersPolicy, map[string]string{"app/domain/model.ts": "export const model = 1;\n", "app/ui/view.ts": "export const view = 1;\n"})

		report, _, exitCode := scan(repo, "--baseline")

		Expect(noRouteSourcesMessages(report)).To(BeEmpty())
		Expect(exitCode).To(Equal(0))
	})
})

var _ = Describe("coach codesignal --project-language typescript does not raise the no-route cause where a handler was entered", Label("real-mise"), Label("ts-project-backend"), func() {
	BeforeEach(func() {
		skipWithoutRealTypeScriptCompiler()
	})

	It("says no direct bypass found and exits 0 when an express route's handler was searched and calls no data layer", func() {
		repo := newTempGitRepo()
		commitUntracedRouteLab(repo, "pkg/handlers/register.ts", untracedSource(
			`import type { Router } from "express";`,
			``,
			`function listUsers(req: unknown, res: unknown): void {`,
			`  console.log(req, res);`,
			`}`,
			`export function registerUsers(router: Router): void {`,
			`  router.get("/users", listUsers);`,
			`}`,
		), true)
		args := []string{"--project-config", "project.json", "--project-language", "typescript", "--no-interactive", "--fail-on-incomplete-coverage"}
		stdout, stderr, exitCode := runCoachCodesignalBaselineRaw(repo, append(args, "--format=json")...)
		Expect(stdout).NotTo(BeEmpty(), "stderr: %s", stderr)
		text, _, _ := runCoachCodesignalBaselineRaw(repo, args...)

		Expect(noRouteSourcesMessages(decodeCoachReport(stdout))).To(BeEmpty())
		Expect(string(text)).To(ContainSubstring("no direct bypass found"))
		Expect(exitCode).To(Equal(0))
	})
})
