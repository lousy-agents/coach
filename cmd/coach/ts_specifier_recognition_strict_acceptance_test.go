package main

import (
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/pkg/codesignal"
)

const specifierHopCapCode = "ts_reachability_specifier_hop_cap_gap"

// The branch's own specifier rows run under the real mise global pin; these install the compiler in the repository instead, so
// the strict flag, the first screen and the finding's confidence are pinned wherever mise is not available.
var _ = Describe("An Express application recognised by the origin of its binding, and the strict flag (#1185)", Label("ts-project-backend"), func() {
	BeforeEach(func() {
		skipWithoutRealTypeScriptCompiler()
	})

	specifierRepoWithCompiler := func(files map[string]string) string {
		GinkgoHelper()
		repo := newTempGitRepo()
		all := map[string]string{
			"package.json":             `{"name":"lab","private":true,"dependencies":{"express":"^5.1.0","@prisma/client":"^6.19.0"},"devDependencies":{"typescript":"` + realTypescriptVersion() + `"}}`,
			"tsconfig.json":            `{"compilerOptions":{"module":"commonjs","moduleResolution":"node10","esModuleInterop":true,"strict":true},"include":["pkg"]}`,
			".lousy-agents/coach.json": specifierLabPolicy,
			"pkg/db/prisma.ts":         specifierLabPrisma,
			"pkg/service/noop.ts":      tsServiceNoopFile,
		}
		for name, contents := range files {
			all[name] = contents
		}
		commitFiles(repo, all)
		installRealTypescriptCompiler(repo, true)
		return repo
	}

	scan := func(files map[string]string, extra ...string) (report *codesignal.Report, text string, exitCode int) {
		GinkgoHelper()
		repo := specifierRepoWithCompiler(files)
		args := append([]string{"--project-language", "typescript", "--no-interactive", "--fail-on-incomplete-coverage"}, extra...)
		jsonOut, stderr, exitCode := runCoachCodesignalBaselineRaw(repo, append(args, "--format=json")...)
		Expect(exitCode).To(BeElementOf(0, 3), "stderr: %s stdout: %.1500s", stderr, jsonOut)
		textOut, _, _ := runCoachCodesignalBaselineRaw(repo, append(args, "--format=text")...)
		return decodeCoachReport(jsonOut), string(textOut), exitCode
	}

	It("exits 0 and reads the bypass as a high-confidence finding for an application nothing is vendored for", func() {
		files := specifierReexportChain(2)
		files["pkg/handlers/users.ts"] = specifierRoutesOn("../app/app2")

		report, _, exitCode := scan(files)

		Expect(exitCode).To(Equal(0))
		Expect(layerBypassConfidences(report)).To(Equal([]string{"high"}), "the Go search rebuilds the witness, so a specifier-matched fact reaches the finding as high")
		Expect(frameworkTypesMessages(report)).To(BeEmpty(), "recognition by origin leaves nothing unsearched, so the framework-types cause is not raised")
		Expect(report.ProjectProvenance.Head.Coverage.Bypass).To(Equal("complete"))
	})

	It("exits 3 and says on the first screen that a route-shaped call was not searched, when the re-export chain is past the hop cap", func() {
		files := specifierReexportChain(9)
		files["pkg/handlers/users.ts"] = specifierRoutesOn("../app/app9")
		files["pkg/handlers/health.ts"] = "import express from \"express\";\n\nconst health = express();\nhealth.get(\"/health\", async (req: unknown, res: unknown) => {\n  console.log(req, res);\n});\n"

		report, text, exitCode := scan(files)

		Expect(exitCode).To(Equal(3), "a receiver the search could not trace is not an exempt cause, and the health route is entered, so the hop cap alone decides")
		Expect(containsProjectModelDiagnosticCode(report.ProjectCoverage.Diagnostics, "ts_reachability_no_route_sources")).To(BeFalse())
		Expect(layerBypassConfidences(report)).To(BeEmpty())
		Expect(containsProjectModelDiagnosticCode(report.ProjectCoverage.Diagnostics, specifierHopCapCode)).To(BeTrue(), "%+v", report.ProjectCoverage.Diagnostics)
		Expect(strings.SplitN(text, "\n\n", 2)[0]).To(ContainSubstring("route-shaped call on a receiver not traced to express was not searched"))
	})

	It("keeps the framework-types cause for an application handed to a first-party function, which the search cannot follow", func() {
		report, _, exitCode := scan(map[string]string{
			"pkg/handlers/users.ts":    "import express from \"express\";\nimport { register } from \"./register\";\n\nconst app = express();\nregister(app);\n",
			"pkg/handlers/register.ts": "export function register(server: unknown): void {\n  console.log(server);\n}\n",
		})

		Expect(exitCode).To(Equal(0), "express's missing types do not fail the strict flag")
		Expect(frameworkTypesMessages(report)).To(HaveLen(1))
		Expect(report.ProjectProvenance.Head.Coverage.Bypass).To(Equal("incomplete"))
	})
})
