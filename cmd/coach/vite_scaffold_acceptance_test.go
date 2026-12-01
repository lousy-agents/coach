package main

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// A standard Vite and React repository is supported, and the proof is the project that create-vite itself generates (#628,
// the owner's ruling: "Standard vite and react repos need to be supported and we need to have fixtures that we use to
// prove that we support them"). cmd/coach/testdata/scaffolds holds each scaffold as generated, minus node_modules, with a
// manifest of how it was made. regenerate.mjs check proves the committed bytes are what the generator emits.
//
// The expectations below are written by hand from the scaffold's own files, before any run:
//   - react-ts and react-compiler-ts are solution-style: tsconfig.json has `files: []` and references tsconfig.app.json
//     (include ["src"]) and tsconfig.node.json (include ["vite.config.ts"]). TypeScript sources: src/main.tsx,
//     src/App.tsx and vite.config.ts, so 3. The .css, .svg and .png files are not TypeScript.
//   - vanilla-ts has one tsconfig.json with include ["src"] and no vite.config.ts. Sources: src/main.ts and
//     src/counter.ts, so 2.
var _ = Describe("The create-vite scaffolds are the committed proof that standard Vite and React repositories are supported (#628)", Label("ts-project-backend"), func() {
	It("holds exactly the scaffolds this spec has expectations for, each with its manifest", func() {
		expected := expectedScaffoldDirectoryNames()

		Expect(scaffoldDirectoryNames()).To(Equal(expected), "a scaffold without expectations proves nothing")
	})

	DescribeTable("declares exactly the TypeScript sources the hand-written expectation names",
		func(scaffold viteScaffold) {
			expectDeclaredSources(scaffold)
		}, scaffoldEntries())

	DescribeTable("reads complete under the default scope with roots [\".\"], analysing exactly its TypeScript sources, and exits 0",
		func(scaffold viteScaffold) {
			requireSupportedTypeScript(scaffold)

			expectCompleteUnderDefaultScope(scaffold)
		}, scaffoldEntries())

	DescribeTable("parses every source, agrees with itself on its files_analyzed, and matches the layer app with the src files (#1079)",
		func(scaffold viteScaffold) {
			requireSupportedTypeScript(scaffold)

			expectOneConsistentReading(scaffold)
		}, scaffoldEntries())

	DescribeTable("draws, from its own code and with no policy, exactly the file-local findings the hand-written expectation names (#1080)",
		func(scaffold viteScaffold) {
			requireSupportedTypeScript(scaffold)

			expectTheFindingsTheScaffoldDrawsByItself(scaffold)
		}, scaffoldEntries())

	DescribeTable("reports exactly one layer violation for the one forbidden import a second commit adds, under --base",
		func(scaffold viteScaffold) {
			requireSupportedTypeScript(scaffold)

			expectOneLayerViolationUnderBase(scaffold)
		}, scaffoldEntries())
})
