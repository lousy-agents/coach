package main_test

import (
	"os"
	"path/filepath"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const detectionTSRule = "state.hidden_input_mutation"

func typeScriptDetectionTree(report string) map[string]string {
	return detectionTree(report, map[string]string{"tsconfig.json": tsConfig, "package.json": `{"name":"fixture","version":"1.0.0"}`, "src/a.ts": tsSource})
}

var _ = Describe("coach-eval detection: a TypeScript fixture needs the pinned compiler (#784)", func() {
	var (
		fixtures string
		log      string
	)

	BeforeEach(func() {
		fixtures = GinkgoT().TempDir()
		log = filepath.Join(GinkgoT().TempDir(), "coach.log")
		detectionFixture{key: "collect", language: "typescript", rows: []string{row("r1", detectionTSRule, "fire", "src/a.ts", "collect:out", "")},
			base: typeScriptDetectionTree(reportOf()), mutated: typeScriptDetectionTree(reportOf(detectionTSRule + "|src/a.ts|collect:out"))}.write(fixtures)
	})

	DescribeTable("is refused with exit 2, without a scan, when the compiler is absent or is not the pinned version",
		func(compiler func() string) {
			outcome := runDetectionWith([]string{"EVAL_TSC=" + compiler()}, fixtures, detectionCoach(log))

			Expect(outcome.exitCode).To(Equal(2), outcome.stderr)
			Expect(outcome.stderr).To(ContainSubstring("EVAL_TSC"))
			Expect(outcome.stderr).To(ContainSubstring("collect"))
			Expect(log).NotTo(BeAnExistingFile(), "a TypeScript fixture that went unscanned would read as one that passed")
		},
		Entry("one that does not exist", func() string { return "/nonexistent/node_modules/.bin/tsc" }),
		Entry("one that is not the pinned version", func() string { return writeFakeCompiler("Version 5.0.0") }),
	)

	It("does not need the compiler when no fixture is TypeScript", func() {
		goFixtures := GinkgoT().TempDir()
		detectionFixture{key: "layer", rows: []string{violationRow("fire")}, base: detectionTree(reportOf(), nil), mutated: detectionTree(reportOf(violationSignal()), nil)}.write(goFixtures)

		outcome := runDetectionWith([]string{"EVAL_TSC=/nonexistent/node_modules/.bin/tsc"}, goFixtures, detectionCoach(""))

		Expect(outcome.exitCode).To(Equal(0), outcome.stderr)
	})

	It("is scanned with --project-language typescript, with the pinned compiler installed in the tree, and the compiler is not committed", Label(typeScriptLabel), func() {
		outcome := runDetectionWith([]string{"EVAL_TSC=" + installedTSC()}, fixtures, detectionCoach(log))

		Expect(outcome.exitCode).To(Equal(0), outcome.stderr)
		scans, err := os.ReadFile(log)
		Expect(err).NotTo(HaveOccurred())
		for _, line := range strings.Split(strings.TrimSpace(string(scans)), "\n") {
			switch {
			case strings.HasPrefix(line, "ARGS "):
				Expect(line).To(Equal("ARGS codesignal --baseline --format json --no-interactive --fail-on-incomplete-coverage --project-config .lousy-agents/coach.json --project-language typescript"))
			case strings.HasPrefix(line, "NODE_MODULES "):
				Expect(line).To(ContainSubstring("typescript"), "the compiler is installed under node_modules when coach scans")
			case strings.HasPrefix(line, "COMMITTED "):
				Expect(line).NotTo(ContainSubstring("node_modules"), "the compiler is kept out of the commit, so a SHA does not depend on the machine")
				Expect(line).To(ContainSubstring("src/a.ts"))
			}
		}
	})

	It("commits the same SHAs on every run, which the installed compiler does not change", Label(typeScriptLabel), func() {
		first := decodeDetection(runDetectionWith([]string{"EVAL_TSC=" + installedTSC()}, fixtures, detectionCoach("")).stdout)
		again := decodeDetection(runDetectionWith([]string{"EVAL_TSC=" + installedTSC()}, fixtures, detectionCoach("")).stdout)

		Expect(first.Fixtures[0].BaseSHA).To(MatchRegexp(`^[0-9a-f]{40}$`))
		Expect(again.Fixtures[0].BaseSHA).To(Equal(first.Fixtures[0].BaseSHA))
		Expect(again.Fixtures[0].MutatedSHA).To(Equal(first.Fixtures[0].MutatedSHA))
	})
})

// The real coach scans a fixture the way `mise run eval-detection` does.
var _ = Describe("coach-eval detection: a fixture scanned by the coach built from this checkout (#784)", func() {
	const (
		base    = "package m\n\ntype T struct{ F int }\n\nfunc Get(x *T) int {\n\treturn x.F\n}\n"
		mutated = "package m\n\ntype T struct{ F int }\n\nfunc Get(x *T) int {\n\tx.F = 1\n\treturn x.F\n}\n"
		policy  = `{"schema_version":"1","roots":["."],"layers":[{"name":"m","prefixes":["m"]}]}`
	)

	It("passes a mutation that adds a write through a parameter, whose declared rule fires on the mutated tree only", func() {
		fixtures := GinkgoT().TempDir()
		tree := func(source string) map[string]string {
			return map[string]string{"go.mod": "module example.com/fixture\n\ngo 1.26.0\n", "m/m.go": source, ".lousy-agents/coach.json": policy}
		}
		detectionFixture{key: "write-through-parameter", rows: []string{row("r1", "state.hidden_input_mutation", "fire", "m/m.go", "Get:x", `"count":1`+`,"basis":"docs/cli-codesignal.md"`)},
			base: tree(base), mutated: tree(mutated)}.write(fixtures)

		outcome := runDetection(fixtures, antipatternCoach())

		Expect(outcome.exitCode).To(Equal(0), outcome.stderr)
		table := decodeDetection(outcome.stdout)
		Expect(table.Fixtures[0].Result).To(Equal("pass"))
		Expect(*table.Fixtures[0].BaseFP).To(BeEmpty())
		Expect(table.Coach.Version).NotTo(BeEmpty())
	})
})
