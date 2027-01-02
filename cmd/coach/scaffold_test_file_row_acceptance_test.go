package main

import (
	. "github.com/onsi/ginkgo/v2"
)

// Each standard scaffold carries one test-file row (#1132 AC9, #1111): the scope decides which files the project rules judge,
// so a layer-violating import written in a test file is no finding at the default scope and is stamped test_only under
// --scope all. The scaffold specs hold the rest of what a scaffold proves.
var _ = Describe("A test file's layer-violating import in a create-next-app scaffold follows --scope (#1132)", Label("real-mise"), Label("ts-project-backend"), func() {
	BeforeEach(func() {
		skipWithoutRealTypeScriptCompiler()
	})

	DescribeTable("is no finding at the default scope, and one stamped test_only under --scope all",
		func(scope []string) {
			toolchain := newTSToolchain(true)
			repo := nextScaffoldRepo(nextLayersPolicy, map[string]string{
				"app/domain/model.ts":      "export const model = 1;\n",
				"app/ui/view.ts":           "export const view = 2;\n",
				"app/domain/model.test.ts": "import { view } from \"@/app/ui/view\";\n\nexport const used = view;\n",
			})

			stdout, stderr, exitCode := toolchain.run(repo, testFileRowScanArgs(scope)...)

			expectTestFileRowOutcome(stdout, stderr, exitCode, scope)
		},
		Entry("at the default scope", []string(nil)),
		Entry("under --scope all", []string{"--scope", "all"}),
	)
})

var _ = Describe("A test file's layer-violating import in a create-react-router scaffold follows --scope (#1132)", Label("real-mise"), Label("ts-project-backend"), func() {
	BeforeEach(func() {
		skipWithoutRealTypeScriptCompiler()
	})

	DescribeTable("is no finding at the default scope, and one stamped test_only under --scope all",
		func(scope []string) {
			toolchain := newTSToolchain(true)
			repo := reactRouterScaffoldRepo(reactRouterLayersPolicy, map[string]string{
				"app/domain/model.ts":      "export const model = 1;\n",
				"app/ui/view.ts":           "export const view = 2;\n",
				"app/domain/model.test.ts": "import { view } from \"~/ui/view\";\n\nexport const used = view;\n",
			}, false)

			stdout, stderr, exitCode := toolchain.run(repo, testFileRowScanArgs(scope)...)

			expectTestFileRowOutcome(stdout, stderr, exitCode, scope)
		},
		Entry("at the default scope", []string(nil)),
		Entry("under --scope all", []string{"--scope", "all"}),
	)
})
