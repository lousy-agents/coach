package main

import (
	"regexp"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// #1081: the suggest-project-config coverage preview matched a layer's prefixes against discovered directories only, so a
// prefix that holds tracked sources printed "matches: (none)". With a usable compiler the preview lists the files under the
// prefix. Without one it says the files could not be determined, and why, and it never claims that the layer is empty.
var _ = Describe("The suggest-project-config coverage preview does not claim a layer prefix matches nothing when it holds tracked sources (#1081)", Label("ts-project-backend"), func() {
	// The answers: select root 1, define one layer "app" with prefix "app", end layers, leave forbidden and required empty,
	// then cancel at the approval gate. The preview is printed before that gate. It goes to stderr.
	const previewAnswers = "1\napp\napp\n\n\n\ncancel\n"
	// The text after the layer's prefixes: " matches: <files>" when the files are listed, or ": files could not be
	// determined (<reason>); this preview does not mean the layer is empty" when they are not.
	appLayerRest := regexp.MustCompile(`layer "app" \(prefixes: app\)([^\n]*)`)

	layerRest := func(stderr []byte) string {
		match := appLayerRest.FindSubmatch(stderr)
		Expect(match).NotTo(BeNil(), "the preview prints a line for layer app: %s", stderr)
		return string(match[1])
	}

	DescribeTable("a layer prefix that holds tracked sources is listed, or the files are reported undetermined with the reason",
		func(setup func() string, want string, note string) {
			repo := setup()

			_, stderr, _, _ := runCoachBinaryWithControllingTerminal(commandPath, repo, stubToolchainEnv(pathWithStubNode("v24.9.9")), previewAnswers,
				"codesignal", "--baseline", "--suggest-project-config", "--project-language", "typescript")

			Expect(layerRest(stderr)).To(MatchRegexp(want), "app/ holds tracked sources, so the preview lists them or says why it cannot: stderr: %s", stderr)
			if note != "" {
				Expect(string(stderr)).To(ContainSubstring(note), "a compiler a declared range cannot supply is said once, in words that let the user approve: stderr: %s", stderr)
				Expect(string(stderr)).NotTo(ContainSubstring("install the project's dependencies"), "installing dependencies is not what a ^4 or ^5 declaration needs: stderr: %s", stderr)
			}
		},
		Entry("with a usable compiler, the preview lists the files under app/", func() string {
			skipWithoutRealTypeScriptCompiler()
			repo := newTempGitRepo()
			commitFile(repo, "package.json", tsRealCompilerPackageJSON(realTypescriptVersion()))
			installRealTypescriptCompiler(repo, true)
			commitFile(repo, "tsconfig.json", `{"compilerOptions":{"module":"commonjs","moduleResolution":"node10","jsx":"preserve"}}`+"\n")
			commitFile(repo, "app/page.tsx", "export default function Page() {\n  return null;\n}\n")
			return repo
		}, `^ matches: app/page\.tsx$`, ""),
		Entry("with an unsupported compiler, the preview says the files could not be determined, and why", func() string {
			repo := newTempGitRepo()
			commitFile(repo, "package.json", `{"name":"example","version":"1.0.0","devDependencies":{"typescript":"^4"}}`+"\n")
			commitFile(repo, "tsconfig.json", `{"compilerOptions":{}}`+"\n")
			commitFile(repo, "app/page.tsx", "export default function Page() {\n  return null;\n}\n")
			writeInstalledTypescript(repo, "4.9.5")
			return repo
		}, `^: files cannot be listed yet$`, "Coach cannot list this policy's files yet because the TypeScript compiler is not set up (this project declares ^4, which cannot supply 7.0.2 or 7.1.2). You can approve this policy now. Its file coverage is checked on the next scan, which will tell you what to run first."),
		Entry("with TypeScript ^5 declared and nothing installed, the preview says the compiler is what is missing, and that approving now is fine", func() string {
			repo := newTempGitRepo()
			commitFile(repo, "package.json", `{"name":"example","version":"1.0.0","devDependencies":{"typescript":"^5"}}`+"\n")
			commitFile(repo, "tsconfig.json", `{"compilerOptions":{}}`+"\n")
			commitFile(repo, "app/page.tsx", "export default function Page() {\n  return null;\n}\n")
			return repo
		}, `^: files cannot be listed yet$`, "Coach cannot list this policy's files yet because the TypeScript compiler is not set up (this project declares ^5, which cannot supply 7.0.2 or 7.1.2). You can approve this policy now. Its file coverage is checked on the next scan, which will tell you what to run first."),
		// A declaration file is not first-party: isDeclarationFile in pkg/projectmodel is the scan's rule.
		Entry("a prefix that holds only a declaration file lists nothing, because the scan does not analyse .d.ts", func() string {
			skipWithoutRealTypeScriptCompiler()
			repo := newTempGitRepo()
			commitFile(repo, "package.json", tsRealCompilerPackageJSON(realTypescriptVersion()))
			installRealTypescriptCompiler(repo, true)
			commitFile(repo, "tsconfig.json", `{"compilerOptions":{"module":"commonjs","moduleResolution":"node10","jsx":"preserve"}}`+"\n")
			commitFile(repo, "app/types.d.ts", "export type T = 1;\n")
			return repo
		}, `^ matches: \(none tracked at HEAD\)$`, ""),
		Entry("a prefix that holds only a file under node_modules lists nothing, because the scan does not count node_modules", func() string {
			skipWithoutRealTypeScriptCompiler()
			repo := newTempGitRepo()
			commitFile(repo, "package.json", tsRealCompilerPackageJSON(realTypescriptVersion()))
			installRealTypescriptCompiler(repo, true)
			commitFile(repo, "tsconfig.json", `{"compilerOptions":{"module":"commonjs","moduleResolution":"node10","jsx":"preserve"}}`+"\n")
			commitFile(repo, "app/node_modules/n/index.ts", "export const N = 1;\n")
			return repo
		}, `^ matches: \(none tracked at HEAD\)$`, ""),
		Entry("a prefix that holds only a file under a dot-prefixed directory lists nothing, because the scan does not count it", func() string {
			skipWithoutRealTypeScriptCompiler()
			repo := newTempGitRepo()
			commitFile(repo, "package.json", tsRealCompilerPackageJSON(realTypescriptVersion()))
			installRealTypescriptCompiler(repo, true)
			commitFile(repo, "tsconfig.json", `{"compilerOptions":{"module":"commonjs","moduleResolution":"node10","jsx":"preserve"}}`+"\n")
			commitFile(repo, "app/.gen/g.ts", "export const G = 1;\n")
			return repo
		}, `^ matches: \(none tracked at HEAD\)$`, ""),
		Entry("a prefix that holds only a test file lists nothing, because the scan's layer rules leave test files out at the default scope (#1111)", func() string {
			skipWithoutRealTypeScriptCompiler()
			repo := newTempGitRepo()
			commitFile(repo, "package.json", tsRealCompilerPackageJSON(realTypescriptVersion()))
			installRealTypescriptCompiler(repo, true)
			commitFile(repo, "tsconfig.json", `{"compilerOptions":{"module":"commonjs","moduleResolution":"node10","jsx":"preserve"}}`+"\n")
			commitFile(repo, "app/page.test.tsx", "export const P = 1;\n")
			return repo
		}, `^ matches: \(none tracked at HEAD\)$`, ""),
		Entry("a prefix outside the selected root lists nothing, because the scan analyses only the sources under a selected root", func() string {
			skipWithoutRealTypeScriptCompiler()
			repo := newTempGitRepo()
			commitFile(repo, "package.json", tsRealCompilerPackageJSON(realTypescriptVersion()))
			installRealTypescriptCompiler(repo, true)
			commitFile(repo, "web/tsconfig.json", `{"compilerOptions":{"module":"commonjs","moduleResolution":"node10","jsx":"preserve"}}`+"\n")
			commitFile(repo, "web/page.ts", "export const W = 1;\n")
			commitFile(repo, "app/page.ts", "export const A = 1;\n")
			return repo
		}, `^ matches: \(none tracked at HEAD\)$`, ""),
	)

	// The scan is the reference here, and the layer rules follow --scope (#1111): at the default scope a test file under a
	// layer's prefix is no member and its forbidden import is no finding; under --scope all it is both. The expectations
	// come from the scan's own output, not from the preview.
	DescribeTable("the scan's own layer membership and findings treat a test file by the scope",
		func(scope []string, wantFiles float64, wantFindings int) {
			skipWithoutRealTypeScriptCompiler()
			repo := newTempGitRepo()
			commitFile(repo, "package.json", tsRealCompilerPackageJSON(realTypescriptVersion()))
			installRealTypescriptCompiler(repo, true)
			commitFile(repo, "tsconfig.json", `{"compilerOptions":{"module":"commonjs","moduleResolution":"node10","jsx":"preserve"}}`+"\n")
			commitFile(repo, "project.json", `{"schema_version":"1","roots":["."],"layers":[{"name":"app","prefixes":["app"]},{"name":"lib","prefixes":["lib"]}],"forbidden_imports":[{"from":"app","to":"lib"}]}`+"\n")
			commitFile(repo, "lib/l.ts", "export const L = 1;\n")
			commitFile(repo, "app/page.test.ts", "import { L } from \"../lib/l\";\n\nexport const P = L;\n")

			args := append([]string{"--project-config", "project.json", "--project-language", "typescript", "--format=json"}, scope...)
			stdout, stderr, exitCode := runCoachCodesignalBaselineRaw(repo, args...)
			Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
			counts, present := decodeLayerMembership(stdout, "head")
			Expect(present).To(BeTrue(), "stdout: %s", stdout)
			Expect(counts).To(Equal(layerMembershipCounts{analyzedFiles: wantFiles, filesOutsideLayer: 0}), "%s", stdout)

			changes := projectChangesOf(stdout, layerViolationRule)
			Expect(changes).To(HaveLen(wantFindings), "got %s", stdout)
			for _, change := range decodeCoachReport(stdout).ProjectChanges {
				Expect(change.MachineEvidence).To(HaveKeyWithValue("importer", "app/page.test.ts"))
				Expect(change.MachineEvidence).To(HaveKeyWithValue("importee", "lib/l.ts"))
			}
		},
		Entry("at the default scope the test file is no member and no finding", []string(nil), float64(1), 0),
		Entry("under --scope all the test file is a member, and its forbidden import is reported", []string{"--scope", "all"}, float64(2), 1),
	)

	// A layer is the union of its prefixes. The second prefix holds the only file, so a preview that honoured only the
	// first would print "(none tracked at HEAD)" for a layer the scan reads a file into.
	It("a layer with two disjoint prefixes lists a file under the second, which the first does not contain", func() {
		skipWithoutRealTypeScriptCompiler()
		repo := newTempGitRepo()
		commitFile(repo, "package.json", tsRealCompilerPackageJSON(realTypescriptVersion()))
		installRealTypescriptCompiler(repo, true)
		commitFile(repo, "tsconfig.json", `{"compilerOptions":{"module":"commonjs","moduleResolution":"node10","jsx":"preserve"}}`+"\n")
		commitFile(repo, "lib/l.ts", "export const L = 1;\n")

		_, stderr, _, _ := runCoachBinaryWithControllingTerminal(commandPath, repo, stubToolchainEnv(pathWithStubNode("v24.9.9")), "1\napp\napp,lib\n\n\n\ncancel\n",
			"codesignal", "--baseline", "--suggest-project-config", "--project-language", "typescript")

		twoPrefixes := regexp.MustCompile(`layer "app" \(prefixes: app, lib\)([^\n]*)`)
		match := twoPrefixes.FindSubmatch(stderr)
		Expect(match).NotTo(BeNil(), "the preview prints the layer with both prefixes, joined by \", \": stderr: %s", stderr)
		Expect(string(match[1])).To(MatchRegexp(`^ matches: lib/l\.ts$`), "lib/ holds the file, so the preview lists it: stderr: %s", stderr)
	})
})
