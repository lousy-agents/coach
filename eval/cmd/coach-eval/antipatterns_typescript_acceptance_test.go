package main_test

import (
	"os"
	"path/filepath"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const (
	tsConfig  = `{"compilerOptions":{"strict":true,"noEmit":true,"target":"ES2022","types":[]},"include":["src"]}`
	tsSource  = "export function collect(out: string[]): void {\n  out.push(\"a\");\n}\n"
	tsxSource = "export const answer: number = 42;\n"
	tsBroken  = "export const wrong: number = \"a\";\n"
)

// recordingCoach is a coach that appends the arguments it was given and a listing of the variant it was run in to log,
// and prints the report.json of that variant.
func recordingCoach(log string) string {
	path := filepath.Join(GinkgoT().TempDir(), "coach")
	script := "#!/bin/sh\n{ echo \"ARGS $*\"; find . -type f ! -path './.git/*' | sort; } >> " + log + "\ncat report.json\nexit $(cat exit_code 2>/dev/null || echo 0)\n"
	Expect(os.WriteFile(path, []byte(script), 0o755)).To(Succeed())
	return path
}

func typeScriptVariant(report string, extra map[string]string) map[string]string {
	files := map[string]string{"tsconfig.json.txt": tsConfig, "src/a.ts.txt": tsSource, "report.json": report}
	for name, content := range extra {
		files[name] = content
	}
	return files
}

func typeScriptExpect(language string) string {
	return `{"id":"collect","name":"Collect","source":"Fowler","seed":"none","status":"covered","language":["` + language + `"],
 "expect":{"bad":[{"rule_id":"state.hidden_input_mutation","path":"src/a.ts","subject":"collect:out"}],"good":"none"}}`
}

var typeScriptReport = reportOf("state.hidden_input_mutation|src/a.ts|collect:out")

var _ = Describe("coach-eval antipatterns: a TypeScript fixture (GitHub issue #986)", func() {
	var fixtures, log string

	BeforeEach(func() {
		fixtures = GinkgoT().TempDir()
		log = filepath.Join(GinkgoT().TempDir(), "coach.log")
	})

	scanned := func() string {
		content, err := os.ReadFile(log)
		Expect(err).NotTo(HaveOccurred())
		return string(content)
	}

	It("is scanned with the project language it declares, from files stored with a .txt suffix, without go.mod or go vet", func() {
		bad := typeScriptVariant(typeScriptReport, map[string]string{"package.json.txt": `{"name":"fixture","private":true}`, "src/b.tsx.txt": tsxSource})
		writeFixture(fixtures, "collect", typeScriptExpect("typescript"), bad, typeScriptVariant(reportOf(), nil))

		outcome := runAntipatterns(fixtures, recordingCoach(log))

		Expect(outcome.exitCode).To(Equal(0), outcome.stderr)
		Expect(scanned()).To(ContainSubstring("--project-language typescript"))
		for _, file := range []string{"./package.json\n", "./tsconfig.json\n", "./src/a.ts\n", "./src/b.tsx\n"} {
			Expect(scanned()).To(ContainSubstring(file), "the .txt suffix of %s is removed", strings.TrimSpace(file))
		}
		Expect(scanned()).NotTo(ContainSubstring("go.mod"))
	})

	It("is scanned with typescript as its project language when it declares tsx", func() {
		writeFixture(fixtures, "collect", typeScriptExpect("tsx"), typeScriptVariant(typeScriptReport, nil), typeScriptVariant(reportOf(), nil))

		outcome := runAntipatterns(fixtures, recordingCoach(log))

		Expect(outcome.exitCode).To(Equal(0), outcome.stderr)
		Expect(scanned()).To(ContainSubstring("--project-language typescript"))
		Expect(scanned()).NotTo(ContainSubstring("--project-language tsx"))
	})

	It("is refused with exit 2, naming the fixture and what the compiler said, when a variant does not type-check", func() {
		bad := typeScriptVariant(typeScriptReport, map[string]string{"src/broken.ts.txt": tsBroken})
		writeFixture(fixtures, "collect", typeScriptExpect("typescript"), bad, typeScriptVariant(reportOf(), nil))

		outcome := runAntipatterns(fixtures, recordingCoach(log))

		Expect(outcome.exitCode).To(Equal(2), outcome.stderr)
		Expect(outcome.stderr).To(ContainSubstring("collect/bad"))
		Expect(outcome.stderr).To(ContainSubstring("broken.ts"))
		Expect(log).NotTo(BeAnExistingFile(), "a variant that does not type-check is not scanned")
	})

	DescribeTable("is refused with exit 2, without being scanned, when the pinned compiler is not there",
		func(compiler func() string) {
			writeFixture(fixtures, "collect", typeScriptExpect("typescript"), typeScriptVariant(typeScriptReport, nil), typeScriptVariant(reportOf(), nil))

			outcome := runAntipatternsWith([]string{"EVAL_TSC=" + compiler()}, fixtures, recordingCoach(log))

			Expect(outcome.exitCode).To(Equal(2), outcome.stderr)
			Expect(outcome.stderr).To(ContainSubstring("EVAL_TSC"))
			Expect(outcome.stderr).To(ContainSubstring("collect"))
			Expect(log).NotTo(BeAnExistingFile())
		},
		Entry("one that does not exist", func() string { return "/nonexistent/node_modules/.bin/tsc" }),
		Entry("one that is not the pinned version", func() string { return writeFakeCompiler("Version 5.0.0") }),
	)

	It("finds the checkout's pinned compiler when EVAL_TSC is not set, as a fresh checkout with js/semantics installed does", func() {
		suiteTypeScriptCompiler()
		writeFixture(fixtures, "collect", typeScriptExpect("typescript"), typeScriptVariant(typeScriptReport, nil), typeScriptVariant(reportOf(), nil))

		outcome := runAntipatternsWith([]string{"EVAL_TSC="}, fixtures, recordingCoach(log))

		Expect(outcome.exitCode).To(Equal(0), outcome.stderr)
		Expect(scanned()).To(ContainSubstring("--project-language typescript"))
	})

	It("does not need the compiler when no fixture is TypeScript", func() {
		writeFixture(fixtures, "layer", layerExpect, variantFiles(reportOf(layerSignal), nil), variantFiles(reportOf(), nil))

		outcome := runAntipatternsWith([]string{"EVAL_TSC=/nonexistent/node_modules/.bin/tsc"}, fixtures, cannedCoach())

		Expect(outcome.exitCode).To(Equal(0), outcome.stderr)
	})

	It("is scanned with no project language when it declares none, as every fixture was before", func() {
		writeFixture(fixtures, "layer", layerExpect, variantFiles(reportOf(layerSignal), nil), variantFiles(reportOf(), nil))

		outcome := runAntipatterns(fixtures, recordingCoach(log))

		Expect(outcome.exitCode).To(Equal(0), outcome.stderr)
		Expect(scanned()).NotTo(ContainSubstring("--project-language"))
	})

	DescribeTable("is refused with exit 2 when the language it declares is not one the schema allows",
		func(languages, problem string) {
			expect := strings.Replace(typeScriptExpect("typescript"), `["typescript"]`, languages, 1)
			writeFixture(fixtures, "collect", expect, typeScriptVariant(typeScriptReport, nil), typeScriptVariant(reportOf(), nil))

			outcome := runAntipatterns(fixtures, recordingCoach(log))

			Expect(outcome.exitCode).To(Equal(2), outcome.stderr)
			Expect(outcome.stderr).To(ContainSubstring("collect"))
			Expect(outcome.stderr).To(ContainSubstring(problem))
		},
		Entry("a language Coach has no analyzer for", `["rust"]`, "is not one of go, typescript, tsx"),
		Entry("no language", `[]`, "lists no language"),
		Entry("two languages, which one scan cannot cover", `["go","typescript"]`, "one language"),
	)
})

// The pack scans a TypeScript fixture with the real coach, as `mise run eval-antipatterns` does.
var _ = Describe("coach-eval antipatterns: a TypeScript fixture, scanned by the coach built from this checkout (GitHub issue #986)", func() {
	It("passes when coach reports the confidence and the advice the fixture's basis gives, which is today's for a function that returns", func() {
		fixtures := GinkgoT().TempDir()
		const returning = "export function collectAndReturn(out: string[]): string[] {\n  out.push(\"a\");\n  return out;\n}\n"
		expect := `{"id":"collect-and-return","name":"Collect and return","source":"Fowler","seed":"none","status":"covered","language":["typescript"],
 "expect":{"fire":[{"rule_id":"state.hidden_input_mutation","path":"src/a.ts","subject":"collectAndReturn:out","count":1,"confidence":"medium","recommendation":{"contains":["This returns a result and also changes out","temporal coupling"]},"basis":"#268"}]}}`
		dir := filepath.Join(fixtures, "collect-and-return")
		Expect(os.MkdirAll(filepath.Join(dir, "fire", "src"), 0o755)).To(Succeed())
		Expect(os.WriteFile(filepath.Join(dir, "expect.json"), []byte(expect), 0o644)).To(Succeed())
		for name, content := range map[string]string{"tsconfig.json.txt": tsConfig, "src/a.ts.txt": returning} {
			Expect(os.WriteFile(filepath.Join(dir, "fire", name), []byte(content), 0o644)).To(Succeed())
		}

		outcome := runAntipatterns(fixtures, antipatternCoach())

		Expect(outcome.exitCode).To(Equal(0), outcome.stderr)
		Expect(outcome.stdout).To(ContainSubstring(`"pass": 1`))
	})
})

// writeFakeCompiler is a tsc that prints the version it is given, in a directory of its own.
func writeFakeCompiler(version string) string {
	path := filepath.Join(GinkgoT().TempDir(), "tsc")
	Expect(os.WriteFile(path, []byte("#!/bin/sh\necho '"+version+"'\n"), 0o755)).To(Succeed())
	return path
}
