package main

import (
	"fmt"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// The create-vite react-ts layout has no tsconfig.json under src: its config for src is tsconfig.app.json at the root. A
// layer remedy that names <dir>/tsconfig.json names a file that does not exist, so it names none (#1150).
var _ = Describe("the layer remedy for an unlisted file on the create-vite react-ts layout names no config path that does not exist (#1150)", Label("ts-project-backend"), func() {
	BeforeEach(func() {
		skipWithoutRealTypeScriptCompiler()
	})

	layerCause := func(repo string) string {
		stdout, stderr, _ := tsBaselineWithFlag(repo)
		report := decodeCoachReport(stdout)
		for _, cause := range report.IncompleteCauses {
			if strings.Contains(cause, "project_layer_sources_unlisted") {
				return cause
			}
		}
		Fail(fmt.Sprintf("no project_layer_sources_unlisted cause; causes %v; stderr %s", report.IncompleteCauses, stderr))
		return ""
	}

	It("says the config is not named here, and never prints src/domain/tsconfig.json, which the layout does not have", func() {
		directory, _ := readScaffoldManifest("react-ts")
		app := scaffoldFiles(directory)["tsconfig.app.json"]
		excluded := strings.Replace(app, `"include": ["src"]`, "\"include\": [\"src\"],\n  \"exclude\": [\"src/domain/legacy\"]", 1)
		Expect(excluded).NotTo(Equal(app), "the scaffold's tsconfig.app.json includes src, so the exclude can be added")

		repo := scaffoldRepo("react-ts", viteLayersPolicy, map[string]string{
			"tsconfig.app.json":        excluded,
			"src/domain/legacy/old.ts": "export const old = 1;\n",
		})

		cause := layerCause(repo)
		Expect(cause).To(ContainSubstring("The config for the layer's files is not named here, because no single config is known to cover src/domain/legacy/old.ts"), "%s", cause)
		Expect(cause).NotTo(ContainSubstring("src/domain/tsconfig.json"), "%s", cause)
	})
})
