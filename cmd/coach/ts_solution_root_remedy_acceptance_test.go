package main

import (
	"fmt"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// The create-vite react-ts scaffold is solution-style: its root tsconfig.json lists no files and references
// tsconfig.app.json, which includes src. A remedy that names the root file would name a file that compiles nothing (#1150).
var _ = Describe("the root remedy for a solution-style tsconfig.json names the referenced config that covers the unlisted file, and never the empty root file (#1150)", Label("ts-project-backend"), func() {
	BeforeEach(func() {
		skipWithoutRealTypeScriptCompiler()
	})

	const reactTS = "react-ts"

	appConfigExcludingLegacy := func() string {
		directory, _ := readScaffoldManifest(reactTS)
		app := scaffoldFiles(directory)["tsconfig.app.json"]
		excluded := strings.Replace(app, `"include": ["src"]`, "\"include\": [\"src\"],\n  \"exclude\": [\"src/legacy\"]", 1)
		Expect(excluded).NotTo(Equal(app), "the scaffold's tsconfig.app.json includes src, so the exclude can be added")
		return excluded
	}

	rootRemedy := func(repo string) string {
		stdout, stderr, _ := tsBaselineWithFlag(repo)
		report := decodeCoachReport(stdout)
		for _, cause := range report.IncompleteCauses {
			if strings.Contains(cause, "project_root_sources_unlisted") {
				return cause
			}
		}
		Fail(fmt.Sprintf("no project_root_sources_unlisted cause; causes %v; stderr %s", report.IncompleteCauses, stderr))
		return ""
	}

	When("the unlisted file is one the referenced tsconfig.app.json includes but its exclude leaves out", func() {
		It("names tsconfig.app.json as the build's config, and never the root tsconfig.json, which lists no files", func() {
			repo := scaffoldRepo(reactTS, viteRootsPolicy, map[string]string{
				"tsconfig.app.json": appConfigExcludingLegacy(),
				"src/legacy/old.ts": "export const old = 1;\n",
			})

			cause := rootRemedy(repo)
			Expect(cause).To(ContainSubstring("The config that covers it is tsconfig.app.json, which the root's tsconfig.json references, and its exclude leaves it out. To analyse it there instead, take it out of its exclude."), "%s", cause)
			Expect(cause).NotTo(ContainSubstring("Your build's config for the root is tsconfig.json"), "%s", cause)
		})
	})

	When("the unlisted file is one no referenced config includes", func() {
		It("names no config as the build's config, so the remedy never names the empty root file", func() {
			repo := scaffoldRepo(reactTS, viteRootsPolicy, map[string]string{
				"scripts/x.ts": "export const x = 1;\n",
			})

			cause := rootRemedy(repo)
			Expect(cause).To(ContainSubstring("Your build's config for the root is not named here, because no single config is known to cover scripts/x.ts"), "%s", cause)
			Expect(cause).NotTo(ContainSubstring("Your build's config for the root is tsconfig.json"), "%s", cause)
		})
	})
})
