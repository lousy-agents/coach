package main

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("The cause printed for a TypeScript project that lists a JavaScript file an import reaches", Label("ts-project-backend"), func() {
	const stockPolicy = `{"schema_version":"1","roots":["."]}` + "\n"
	const includeWithAllowJS = `{"compilerOptions":{"module":"esnext","moduleResolution":"bundler","allowJs":true,"strict":true,"target":"es2022"},"include":["src"]}` + "\n"

	BeforeEach(func() {
		skipWithoutRealTypeScriptCompiler()
	})

	causeMessage := func() string {
		repo := tsRepoWithPolicy(stockPolicy, map[string]string{
			"tsconfig.json": includeWithAllowJS,
			"src/index.ts":  "import { legacy } from \"./legacy.js\";\nexport const value: number = legacy();\n",
			"src/legacy.js": "export function legacy() { return 1; }\n",
		})
		outcome := scanRepo(repo, "--fail-on-incomplete-coverage")
		coverage := decodeCoachReport(outcome.stdout).ProjectCoverage
		Expect(coverage).NotTo(BeNil(), "stdout: %.400s", outcome.stdout)

		var messages []string
		for _, diagnostic := range coverage.Diagnostics {
			if string(diagnostic.Code) == jsListedNotAnalysedCode {
				messages = append(messages, diagnostic.Message)
			}
		}
		Expect(messages).To(HaveLen(1), "one listed-JavaScript cause is expected: %v", messages)
		return messages[0]
	}

	It("states the fact: a JavaScript file is part of the project and Coach analyses only TypeScript", func() {
		Expect(causeMessage()).To(ContainSubstring("1 JavaScript file is part of this project and Coach analyses TypeScript only"))
	})

	DescribeTable("does not offer a route that the cause used to print",
		func(route string) {
			Expect(causeMessage()).NotTo(ContainSubstring(route))
		},
		Entry("narrowing the policy's roots", "narrow the policy's roots"),
		Entry("an include of the TypeScript files", "an include of the TypeScript files"),
		Entry("an exclude of the JavaScript ones", "an exclude of the JavaScript ones"),
		Entry("turning allowJs off", "allowJs off"),
	)

	It("names converting the file to TypeScript as the way out", func() {
		Expect(causeMessage()).To(MatchRegexp(`(?i)convert[^.]*TypeScript`))
	})

	It("prints no command for the reader to run", func() {
		Expect(causeMessage()).NotTo(MatchRegexp(`\b(tsc|mise|npm|npx)\b`))
	})
})
