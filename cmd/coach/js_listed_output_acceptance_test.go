package main

import (
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// What a user reads when a TypeScript project lists JavaScript (#1065): the cause carries its remedy in the message the
// scan prints, as the sibling causes do, the note about test files shows on a diff's first screen and never as a cause.
var _ = Describe("The output of a scan of a TypeScript project that lists JavaScript", Label("ts-project-backend"), func() {
	const rootPolicy = `{"schema_version":"1","roots":["."]}` + "\n"
	const allowJSInclude = `{"compilerOptions":{"module":"commonjs","moduleResolution":"node10","allowJs":true},"include":["src"]}` + "\n"
	const note = "note (this result is unaffected): 1 JavaScript test file is listed by a tsconfig.json and not analysed, so --scope all would report coverage incomplete"

	BeforeEach(func() {
		skipWithoutRealTypeScriptCompiler()
	})

	stock := func() string {
		return tsRepoWithPolicy(rootPolicy, map[string]string{"tsconfig.json": allowJSInclude, "src/ts/a.ts": "export const A = 1;\n", "src/js/b.js": "module.exports = 1;\n", "src/js/c.mjs": "export const C = 1;\n"})
	}

	It("says the fact, the files and the limit in the message the report carries, as JSON and as text, and offers no route or command", func() {
		repo := stock()

		asJSON := scanRepo(repo, "--fail-on-incomplete-coverage")
		asText := runCoachCodesignalBaselineRaw
		textOut, _, _ := asText(repo, "--project-language", "typescript", "--no-interactive")

		var messages []string
		for _, diagnostic := range decodeCoachReport(asJSON.stdout).ProjectCoverage.Diagnostics {
			if string(diagnostic.Code) == jsListedNotAnalysedCode {
				messages = append(messages, diagnostic.Message)
			}
		}
		Expect(messages).To(HaveLen(1))
		for _, emitted := range []string{messages[0], string(textOut)} {
			Expect(emitted).To(ContainSubstring("2 JavaScript files are part of this project and Coach analyses TypeScript only, so rules did not read them"))
			Expect(emitted).To(ContainSubstring("src/js/b.js"), "the cause names the files")
			Expect(emitted).To(ContainSubstring("converting that JavaScript to TypeScript, with the new file listed by a tsconfig, is the only change that covers it"), "the limit must reach the output")
		}
		for _, offered := range []string{"include", "exclude", "allowJs", "narrow", "layers"} {
			Expect(messages[0]).NotTo(ContainSubstring(offered), "the cause offers no route that does not cover the files")
		}
	})

	It("says the note about a listed JavaScript test file on a diff's first screen when only the base is incomplete", func() {
		repo := tsRepoWithPolicy(rootPolicy, map[string]string{"tsconfig.json": allowJSInclude, "src/a.ts": "export const A = 1;\n", "src/x.test.js": "module.exports = 1;\n", "src/real.js": "module.exports = 2;\n"})
		baseSHA := runGitInRepo(repo, "rev-parse", "HEAD")
		runGitInRepo(repo, "rm", "-q", "src/real.js")
		commitFile(repo, "src/b.ts", "export const B = 1;\n")

		stdout, _, exitCode := runCoachCodesignalRaw(repo, baseSHA, "--project-language", "typescript", "--no-interactive")

		firstScreen := strings.SplitN(string(stdout), "\n\n", 2)[0]
		Expect(firstScreen).To(ContainSubstring("project coverage: head complete; base "), "%.600s", stdout)
		Expect(firstScreen).To(ContainSubstring(note), "%.800s", stdout)
		Expect(exitCode).To(Equal(0))
	})

	It("says the note about unlisted TypeScript test files on the first screen, as a note and not a cause, when the head is incomplete for another reason", func() {
		repo := tsRepoWithPolicy(rootPolicy, map[string]string{"tsconfig.json": allowJSInclude, "src/a.ts": "export const A = 1;\n", "src/real.js": "module.exports = 2;\n", "test/x.test.ts": "export const T = 1;\n"})

		textOut, _, _ := runCoachCodesignalBaselineRaw(repo, "--project-language", "typescript", "--no-interactive")

		firstScreen := strings.SplitN(string(textOut), "\n\n", 2)[0]
		Expect(firstScreen).To(ContainSubstring("project coverage: INCOMPLETE"), "%.600s", textOut)
		Expect(firstScreen).To(ContainSubstring("note (this result is unaffected): 1 test file is listed by no tsconfig.json, so --scope all would report coverage incomplete"), "%.800s", textOut)
		Expect(causeLinesOf(firstScreen)).NotTo(ContainSubstring("project_test_sources_unlisted"))
		Expect(firstScreen).To(MatchRegexp(`(?s)cause: project_sources_listed_not_analysed.*note \(this result is unaffected\)`), "the notes follow the causes: %.800s", textOut)
	})

	It("never prints the note as a cause when the head is incomplete for another reason", func() {
		repo := tsRepoWithPolicy(rootPolicy, map[string]string{"tsconfig.json": allowJSInclude, "src/a.ts": "export const A = 1;\n", "src/x.test.js": "module.exports = 1;\n", "src/real.js": "module.exports = 2;\n"})

		outcome := scanRepo(repo, "--fail-on-incomplete-coverage")
		textOut, _, _ := runCoachCodesignalBaselineRaw(repo, "--project-language", "typescript", "--no-interactive")

		report := decodeCoachReport(outcome.stdout)
		Expect(report.ProjectCoverage.Complete).To(BeFalse())
		Expect(strings.Join(report.IncompleteCauses, "\n")).NotTo(ContainSubstring("project_test_sources_listed_not_analysed"))
		Expect(causeLinesOf(string(textOut))).NotTo(ContainSubstring("project_test_sources_listed_not_analysed"))
		Expect(string(textOut)).To(ContainSubstring(note), "the note is on the first screen, as a note, when the head is incomplete too")
	})
})

// causeLinesOf is the lines of a text report that name a cause, joined.
func causeLinesOf(text string) string {
	var lines []string
	for _, line := range strings.Split(text, "\n") {
		if strings.Contains(line, "cause:") {
			lines = append(lines, line)
		}
	}
	return strings.Join(lines, "\n")
}
