package main

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/lousy-agents/coach/internal/codesignalcli/configauthoring"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const wroteUntrackedPolicyLine = "coach codesignal: wrote .lousy-agents/coach.json (untracked). The next scan reads it from disk. Next: commit .lousy-agents/coach.json, then coach codesignal --baseline"

const wroteReplacesCommittedPolicyLine = "coach codesignal: wrote .lousy-agents/coach.json (it replaces the committed copy). The next scan reads it from disk. Next: commit .lousy-agents/coach.json, then coach codesignal --baseline"

const wroteCustomPolicyLine = "coach codesignal: wrote custom.json (untracked). A scan reads it only with --project-config custom.json. Next: commit custom.json, then coach codesignal --baseline --project-config custom.json"

// The line for a path the terminal cannot show: the whole withheld line, its index-state note included.
const wroteUnprintablePolicyLine = "coach codesignal: wrote a policy whose name is not printed here, because it holds a character a terminal cannot show. (untracked) A scan reads it only with --project-config and the same path. Next: commit it, then coach codesignal --baseline --project-config with that path."

// The line for a path with a space: the path is one shell word in the written slot and in both next-step slots.
const wroteSpacePolicyLine = "coach codesignal: wrote 'cfg dir/my policy.json' (untracked). A scan reads it only with --project-config 'cfg dir/my policy.json'. Next: commit 'cfg dir/my policy.json', then coach codesignal --baseline --project-config 'cfg dir/my policy.json'"

// Approving a TypeScript --suggest-project-config candidate says what was written, where, and the next step. The
// "(untracked)" word is only printed when the file really is untracked. The claim that the next scan reads the file from
// disk is checked, not assumed, by running that next scan.
var _ = Describe("Approving a TypeScript --suggest-project-config candidate names the file it wrote and the next step", Label("ts-project-backend"), func() {
	BeforeEach(func() {
		skipWithoutRealTypeScriptCompiler()
	})

	It("writes the policy untracked, prints the line on stderr, and the next scan reads that file from disk", func() {
		repo := newTempGitRepo()
		commitFile(repo, "package.json", tsRealCompilerPackageJSON(realTypescriptVersion()))
		installRealTypescriptCompiler(repo, true)
		commitFile(repo, "tsconfig.json", `{"compilerOptions":{"module":"commonjs","moduleResolution":"node10"}}`+"\n")
		commitFile(repo, "src/a.ts", "export const A = 1;\n")

		_, stderr, _, exitCode := runCoachBinaryWithControllingTerminal(commandPath, repo, stubToolchainEnv(pathWithStubNode("v24.9.9")), discoveredAuthoringSessionAnswers,
			"codesignal", "--baseline", "--suggest-project-config", "--project-language", "typescript")

		Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
		_, err := os.ReadFile(filepath.Join(repo, coachConfigPath))
		Expect(err).NotTo(HaveOccurred(), "approval writes the canonical policy; stderr: %s", stderr)
		Expect(string(stderr)).To(ContainSubstring(wroteUntrackedPolicyLine), "the terminal capture prefixes the line with the prompt marker, so match the line's text: stderr: %s", stderr)
		Expect(gitStatusPorcelain(repo)).To(ContainSubstring("?? .lousy-agents/"), "the line says (untracked), so the file must be untracked")

		stdout, nextStderr, nextExit := runCoachCodesignalBaselineRaw(repo, "--format=json")
		Expect(nextExit).To(Equal(0), "stderr: %s", nextStderr)
		var report struct {
			Scope struct {
				Policy *struct {
					Path        string `json:"path"`
					MatchesHead bool   `json:"matches_head"`
					Cause       string `json:"cause"`
				} `json:"policy"`
			} `json:"scope"`
		}
		Expect(json.Unmarshal(stdout, &report)).To(Succeed(), "stdout: %.400s", stdout)
		Expect(report.Scope.Policy).NotTo(BeNil(), "the next scan must read the untracked policy from disk")
		Expect(report.Scope.Policy.Path).To(Equal(coachConfigPath))
		Expect(report.Scope.Policy.MatchesHead).To(BeFalse(), "the policy is not committed")
		Expect(report.Scope.Policy.Cause).To(Equal("not_committed"))
	})

	It("says it replaces the committed copy, and never says untracked, when the policy is committed at HEAD and missing on disk", func() {
		repo := newTempGitRepo()
		commitFile(repo, "package.json", tsRealCompilerPackageJSON(realTypescriptVersion()))
		installRealTypescriptCompiler(repo, true)
		commitFile(repo, "tsconfig.json", `{"compilerOptions":{"module":"commonjs","moduleResolution":"node10"}}`+"\n")
		commitFile(repo, "src/a.ts", "export const A = 1;\n")
		commitFile(repo, coachConfigPath, `{"schema_version":"1","roots":["."]}`+"\n")
		Expect(os.Remove(filepath.Join(repo, coachConfigPath))).To(Succeed())

		_, stderr, _, exitCode := runCoachBinaryWithControllingTerminal(commandPath, repo, stubToolchainEnv(pathWithStubNode("v24.9.9")), discoveredAuthoringSessionAnswers,
			"codesignal", "--baseline", "--suggest-project-config", "--project-language", "typescript")

		Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
		Expect(string(stderr)).To(ContainSubstring(wroteReplacesCommittedPolicyLine), "the index holds the committed entry, so the line says what the file replaces: stderr: %s", stderr)
		Expect(string(stderr)).NotTo(ContainSubstring("(untracked)"), "the file is tracked at HEAD, so it is not untracked: stderr: %s", stderr)
	})

	It("names --project-config for a policy written to a path other than the default, and does not claim the next scan reads it", func() {
		repo := newTempGitRepo()
		commitFile(repo, "package.json", tsRealCompilerPackageJSON(realTypescriptVersion()))
		installRealTypescriptCompiler(repo, true)
		commitFile(repo, "tsconfig.json", `{"compilerOptions":{"module":"commonjs","moduleResolution":"node10"}}`+"\n")
		commitFile(repo, "src/a.ts", "export const A = 1;\n")

		_, stderr, _, exitCode := runCoachBinaryWithControllingTerminal(commandPath, repo, stubToolchainEnv(pathWithStubNode("v24.9.9")), discoveredAuthoringSessionAnswers,
			"codesignal", "--baseline", "--suggest-project-config", "--project-language", "typescript", "--output", "custom.json")

		Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
		_, err := os.ReadFile(filepath.Join(repo, "custom.json"))
		Expect(err).NotTo(HaveOccurred(), "approval writes the named output: stderr: %s", stderr)
		Expect(string(stderr)).To(ContainSubstring(wroteCustomPolicyLine), "the whole line, so the next step must name the flag: stderr: %s", stderr)
		Expect(string(stderr)).To(ContainSubstring("--project-config custom.json"), "the next step names the flag that reads this file: stderr: %s", stderr)
		Expect(string(stderr)).NotTo(ContainSubstring("The next scan reads it from disk"), "a scan without --project-config does not read custom.json: stderr: %s", stderr)

		stdout, nextStderr, nextExit := runCoachCodesignalBaselineRaw(repo, "--format=json", "--project-config", "custom.json")
		Expect(nextExit).To(Equal(0), "stderr: %s", nextStderr)
		var report struct {
			Scope struct {
				Policy *struct {
					Path string `json:"path"`
				} `json:"policy"`
			} `json:"scope"`
		}
		Expect(json.Unmarshal(stdout, &report)).To(Succeed(), "stdout: %.400s", stdout)
		Expect(report.Scope.Policy).NotTo(BeNil(), "the named next step reads the policy it wrote")
		Expect(report.Scope.Policy.Path).To(Equal("custom.json"))
	})

	It("refuses an --output path whose directory does not exist, with exit 2 and no wrote line", func() {
		repo := newTempGitRepo()
		commitFile(repo, "package.json", tsRealCompilerPackageJSON(realTypescriptVersion()))
		installRealTypescriptCompiler(repo, true)
		commitFile(repo, "tsconfig.json", `{"compilerOptions":{"module":"commonjs","moduleResolution":"node10"}}`+"\n")
		commitFile(repo, "src/a.ts", "export const A = 1;\n")

		_, stderr, _, exitCode := runCoachBinaryWithControllingTerminal(commandPath, repo, stubToolchainEnv(pathWithStubNode("v24.9.9")), discoveredAuthoringSessionAnswers,
			"codesignal", "--baseline", "--suggest-project-config", "--project-language", "typescript", "--output", "custom/policy.json")

		Expect(exitCode).To(Equal(2), "stderr: %s", stderr)
		Expect(string(stderr)).NotTo(ContainSubstring("coach codesignal: wrote "), "nothing was written, so nothing is reported as written: stderr: %s", stderr)
	})
})

var _ = Describe("The note on the written line says what the file does to the committed copy only when git knows", func() {
	DescribeTable("writtenIndexNote",
		func(state configauthoring.IndexState, want string) {
			Expect(writtenIndexNote(state)).To(Equal(want))
		},
		Entry("an index that could not be read says neither", configauthoring.IndexUnknown, ""),
		Entry("a path the index holds no entry for is untracked", configauthoring.IndexUntracked, " (untracked)"),
		Entry("a path the index holds an entry for replaces the committed copy", configauthoring.IndexTracked, " (it replaces the committed copy)"),
	)

	It("prints the whole line with neither clause for a state the index could not read", func() {
		line := writtenPolicyLine(configauthoring.DefaultSuggestConfigRel, configauthoring.IndexUnknown)

		Expect(line).NotTo(ContainSubstring("(untracked)"), "line: %s", line)
		Expect(line).NotTo(ContainSubstring("replaces the committed copy"), "line: %s", line)
	})
})

// The written line names a command the user will paste, so the path in it is one shell word, and a path a terminal cannot
// show is withheld. Key A's review found a raw path printed inside the Next: command, where a semicolon or a control
// character changes what a paste runs or what a terminal shows.
var _ = Describe("The line for an approved TypeScript --output path names it as one shell word, and withholds a path that cannot be shown", Label("ts-project-backend"), func() {
	BeforeEach(func() {
		skipWithoutRealTypeScriptCompiler()
	})

	approve := func(repo, output string) (stderr []byte, exitCode int) {
		_, stderr, _, exitCode = runCoachBinaryWithControllingTerminal(commandPath, repo, stubToolchainEnv(pathWithStubNode("v24.9.9")), discoveredAuthoringSessionAnswers,
			"codesignal", "--baseline", "--suggest-project-config", "--project-language", "typescript", "--output", output)
		return stderr, exitCode
	}
	typescriptRepo := func() string {
		repo := newTempGitRepo()
		commitFile(repo, "package.json", tsRealCompilerPackageJSON(realTypescriptVersion()))
		installRealTypescriptCompiler(repo, true)
		commitFile(repo, "tsconfig.json", `{"compilerOptions":{"module":"commonjs","moduleResolution":"node10"}}`+"\n")
		commitFile(repo, "src/a.ts", "export const A = 1;\n")
		return repo
	}

	It("names a path with a space as one quoted shell word in its next step", func() {
		repo := typescriptRepo()
		commitFile(repo, "cfg dir/keep.txt", "x\n")

		stderr, exitCode := approve(repo, "cfg dir/my policy.json")

		Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
		Expect(string(stderr)).To(ContainSubstring(wroteSpacePolicyLine), "a pasted path must stay one word in each slot, the written one included: stderr: %s", stderr)
	})

	It("quotes a path with a semicolon, so pasting the next step runs no second command", func() {
		repo := typescriptRepo()

		stderr, exitCode := approve(repo, "p;touch x.json")

		Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
		Expect(string(stderr)).To(ContainSubstring("--project-config 'p;touch x.json'"), "stderr: %s", stderr)
		Expect(string(stderr)).NotTo(ContainSubstring("--project-config p;touch"), "an unquoted semicolon would run a second command: stderr: %s", stderr)
	})

	It("withholds a path with a control character, so no escape sequence reaches the terminal", func() {
		repo := typescriptRepo()

		stderr, exitCode := approve(repo, "a\x1b[2Jb.json")

		Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
		Expect(string(stderr)).To(ContainSubstring(wroteUnprintablePolicyLine), "the withheld line names no path and keeps its index-state note: stderr: %q", stderr)
		Expect(string(stderr)).NotTo(ContainSubstring("\x1b"), "no raw escape reaches the terminal: stderr: %q", stderr)
	})

	It("does not forge a second Next: line when the path holds an embedded newline", func() {
		repo := typescriptRepo()

		stderr, exitCode := approve(repo, "a\nNext: rm -rf x\nb.json")

		Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
		Expect(string(stderr)).NotTo(ContainSubstring("Next: rm -rf"), "a newline in the path must not start a line of its own: stderr: %q", stderr)
	})
})
