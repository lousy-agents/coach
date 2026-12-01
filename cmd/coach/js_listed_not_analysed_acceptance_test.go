package main

import (
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/pkg/projectmodel"
)

const jsListedNotAnalysedCode = "project_sources_listed_not_analysed"

// The JavaScript side of the G9 rule (#1065): a JavaScript-family file in the TypeScript program's own rootFiles is a
// first-party source Coach does not analyse, so project coverage is incomplete. A file that only an import reaches is
// not listed. The expectations are written from the brief before the rows were run.
var _ = Describe("A TypeScript project with allowJs names the JavaScript files its tsconfig lists, and only those", Label("ts-project-backend"), func() {
	const rootPolicy = `{"schema_version":"1","roots":["."]}` + "\n"
	const plainJSX = "export const Clock = () => null;\n"

	BeforeEach(func() {
		skipWithoutRealTypeScriptCompiler()
	})

	scan := func(repo string, scope []string) scanOutcome {
		args := append([]string{"--project-language", "typescript", "--no-interactive", "--format=json", "--fail-on-incomplete-coverage"}, scope...)
		stdout, stderr, exitCode := runCoachCodesignalBaselineRaw(repo, args...)
		return scanOutcome{stdout: stdout, stderr: stderr, exitCode: exitCode}
	}

	scopes := []TableEntry{
		Entry("under the default scope", []string(nil)),
		Entry("under --scope all", []string{"--scope", "all"}),
	}

	DescribeTable("row (a): a .js file under the root that the tsconfig does not list is not counted",
		func(scope []string) {
			repo := tsRepoWithPolicy(rootPolicy, map[string]string{
				"tsconfig.json": `{"compilerOptions":{"module":"commonjs","moduleResolution":"node10","allowJs":true},"include":["**/*.ts"]}` + "\n",
				"src/x.ts":      "export const X = 1;\n",
				"legacy/old.js": "module.exports = 1;\n",
			})

			outcome := scan(repo, scope)

			coverage := decodeCoachReport(outcome.stdout).ProjectCoverage
			Expect(coverage).NotTo(BeNil(), "stdout: %.400s", outcome.stdout)
			Expect(jsListedMessages(coverage.Diagnostics)).To(BeEmpty(), "legacy/old.js is not in rootFiles: %+v", coverage.Diagnostics)
			Expect(coverage.Complete).To(BeTrue(), "%+v", coverage)
			Expect(outcome.exitCode).To(Equal(0), "stderr: %s", outcome.stderr)
		},
		scopes,
	)

	DescribeTable("row (b): a .js and a .jsx file the tsconfig lists are named, and make coverage incomplete",
		func(scope []string) {
			repo := tsRepoWithPolicy(rootPolicy, map[string]string{
				"tsconfig.json": `{"compilerOptions":{"module":"commonjs","moduleResolution":"node10","allowJs":true,"jsx":"preserve"},"include":["src"]}` + "\n",
				"src/x.ts":      "export const X = 1;\n",
				"src/a.js":      "module.exports = 1;\n",
				"src/b.jsx":     plainJSX,
			})

			outcome := scan(repo, scope)

			coverage := decodeCoachReport(outcome.stdout).ProjectCoverage
			Expect(coverage).NotTo(BeNil(), "stdout: %.400s", outcome.stdout)
			Expect(jsListedMessages(coverage.Diagnostics)).To(ConsistOf("2 JavaScript files are part of this project and Coach analyses TypeScript only, so rules did not read them"), "%+v", coverage.Diagnostics)
			Expect(coverage.Complete).To(BeFalse(), "two listed JavaScript-family files were not analysed: %+v", coverage)
			Expect(outcome.exitCode).To(Equal(3), "stderr: %s", outcome.stderr)
		},
		scopes,
	)

	DescribeTable("row (c): a .js file reached only by an import from a .ts file is not counted",
		func(scope []string) {
			repo := tsRepoWithPolicy(rootPolicy, map[string]string{
				"tsconfig.json": `{"compilerOptions":{"module":"commonjs","moduleResolution":"node10","allowJs":true},"include":["src/index.ts"]}` + "\n",
				"src/index.ts":  "import { h } from \"./helper\";\nexport const I = h;\n",
				"src/helper.js": "exports.h = 1;\n",
			})

			outcome := scan(repo, scope)

			coverage := decodeCoachReport(outcome.stdout).ProjectCoverage
			Expect(coverage).NotTo(BeNil(), "stdout: %.400s", outcome.stdout)
			Expect(jsListedMessages(coverage.Diagnostics)).To(BeEmpty(), "helper.js is reached by an import, not listed: %+v", coverage.Diagnostics)
			Expect(coverage.Complete).To(BeTrue(), "%+v", coverage)
			Expect(outcome.exitCode).To(Equal(0), "stderr: %s", outcome.stderr)
		},
		scopes,
	)
})

func jsListedMessages(diagnostics []projectmodel.Diagnostic) []string {
	var messages []string
	for _, diagnostic := range diagnostics {
		if string(diagnostic.Code) == jsListedNotAnalysedCode {
			messages = append(messages, jsListedHeadline(diagnostic.Message))
		}
	}
	return messages
}

// jsListedHeadline is the sentence of the cause that counts the files; the sentence after it is the remedy, which
// js_listed_output_acceptance_test.go asserts on its own.
func jsListedHeadline(message string) string {
	headline, _, _ := strings.Cut(message, ". ")
	return headline
}
