package main_test

import (
	"path/filepath"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// reportWithCompilerOrigin is a coach report whose project_provenance names where the TypeScript compiler came from.
func reportWithCompilerOrigin(origin string, signals ...string) string {
	return strings.TrimSuffix(reportOf(signals...), "}") + `,"project_provenance":{"runtime":{"compiler_origin":"` + origin + `"}}}`
}

// Design section 8, isolation step 1: for a TypeScript fixture the run refuses if the compiler's origin is global_mise. Coach reports
// that origin as `mise_global` in project_provenance.runtime.compiler_origin, so a scan that used a compiler from the
// machine's mise, and not the pinned one copied into the tree, is refused whichever tree it was on. (#784 criterion 3)
var _ = Describe("coach-eval detection: a scan that used a compiler from the machine's mise is refused (#784)", func() {
	var fixtures string

	BeforeEach(func() {
		fixtures = GinkgoT().TempDir()
	})

	scanned := func(baseOrigin, mutatedOrigin string) generateOutcome {
		detectionFixture{key: "collect", language: "typescript", rows: []string{row("r1", detectionTSRule, "fire", "src/a.ts", "collect:out", "")},
			base:    typeScriptDetectionTree(reportWithCompilerOrigin(baseOrigin)),
			mutated: typeScriptDetectionTree(reportWithCompilerOrigin(mutatedOrigin, detectionTSRule+"|src/a.ts|collect:out"))}.write(fixtures)
		return runDetectionWith([]string{"EVAL_TSC=" + installedTSC()}, fixtures, detectionCoach(""))
	}

	DescribeTable("exits 2 and names the origin and the fixture, whichever tree reports it",
		func(baseOrigin, mutatedOrigin, tree string) {
			outcome := scanned(baseOrigin, mutatedOrigin)

			Expect(outcome.exitCode).To(Equal(2), outcome.stderr)
			Expect(outcome.stderr).To(ContainSubstring("mise_global"))
			Expect(outcome.stderr).To(ContainSubstring("collect"))
			Expect(outcome.stderr).To(ContainSubstring(tree))
		},
		Entry("the base tree", "mise_global", "project", "base"),
		Entry("the mutated tree", "project", "mise_global", "mutated"),
		Label(typeScriptLabel),
	)

	It("scans a fixture whose compiler came from the project, or from the project's own mise (control)", Label(typeScriptLabel), func() {
		outcome := scanned("project", "mise_project")

		Expect(outcome.exitCode).To(Equal(0), outcome.stderr)
	})

	It("is refused for a pack fixture too", Label(typeScriptLabel), func() {
		pack := GinkgoT().TempDir()
		writeFixture(pack, "collect", typeScriptExpect("typescript"),
			typeScriptVariant(reportWithCompilerOrigin("mise_global", "state.hidden_input_mutation|src/a.ts|collect:out"), nil),
			typeScriptVariant(reportWithCompilerOrigin("mise_global"), nil))

		outcome := runDetectionPacksWith([]string{"EVAL_TSC=" + installedTSC()}, detectionCoach(filepath.Join(GinkgoT().TempDir(), "coach.log")), pack)

		Expect(outcome.exitCode).To(Equal(2), outcome.stderr)
		Expect(outcome.stderr).To(ContainSubstring("mise_global"))
		Expect(outcome.stderr).To(ContainSubstring("collect"))
	})
})
