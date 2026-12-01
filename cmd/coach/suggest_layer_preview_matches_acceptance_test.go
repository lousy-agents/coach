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
		func(setup func() string, want string) {
			repo := setup()

			_, stderr, _, _ := runCoachBinaryWithControllingTerminal(commandPath, repo, stubToolchainEnv(pathWithStubNode("v24.9.9")), previewAnswers,
				"codesignal", "--baseline", "--suggest-project-config", "--project-language", "typescript")

			Expect(layerRest(stderr)).To(MatchRegexp(want), "app/ holds tracked sources, so the preview lists them or says why it cannot: stderr: %s", stderr)
		},
		Entry("with a usable compiler, the preview lists the files under app/", func() string {
			skipWithoutRealTypeScriptCompiler()
			repo := newTempGitRepo()
			commitFile(repo, "package.json", tsRealCompilerPackageJSON(realTypescriptVersion()))
			installRealTypescriptCompiler(repo, true)
			commitFile(repo, "tsconfig.json", `{"compilerOptions":{"module":"commonjs","moduleResolution":"node10","jsx":"preserve"}}`+"\n")
			commitFile(repo, "app/page.tsx", "export default function Page() {\n  return null;\n}\n")
			return repo
		}, `^ matches: app/page\.tsx$`),
		Entry("with an unsupported compiler, the preview says the files could not be determined, and why", func() string {
			repo := newTempGitRepo()
			commitFile(repo, "package.json", `{"name":"example","version":"1.0.0","devDependencies":{"typescript":"^4"}}`+"\n")
			commitFile(repo, "tsconfig.json", `{"compilerOptions":{}}`+"\n")
			commitFile(repo, "app/page.tsx", "export default function Page() {\n  return null;\n}\n")
			writeInstalledTypescript(repo, "4.9.5")
			return repo
		}, `^: files could not be determined \(the TypeScript compiler check reports typescript_version_mismatch, found 4\.9\.5, supported 7\.0\.2\); this preview does not mean the layer is empty$`),
		// A declaration file is not first-party: isDeclarationFile in pkg/projectmodel is the scan's rule.
		Entry("a prefix that holds only a declaration file lists nothing, because the scan does not analyse .d.ts", func() string {
			skipWithoutRealTypeScriptCompiler()
			repo := newTempGitRepo()
			commitFile(repo, "package.json", tsRealCompilerPackageJSON(realTypescriptVersion()))
			installRealTypescriptCompiler(repo, true)
			commitFile(repo, "tsconfig.json", `{"compilerOptions":{"module":"commonjs","moduleResolution":"node10","jsx":"preserve"}}`+"\n")
			commitFile(repo, "app/types.d.ts", "export type T = 1;\n")
			return repo
		}, `^ matches: \(none tracked at HEAD\)$`),
		Entry("a prefix that holds only a file under node_modules lists nothing, because the scan does not count node_modules", func() string {
			skipWithoutRealTypeScriptCompiler()
			repo := newTempGitRepo()
			commitFile(repo, "package.json", tsRealCompilerPackageJSON(realTypescriptVersion()))
			installRealTypescriptCompiler(repo, true)
			commitFile(repo, "tsconfig.json", `{"compilerOptions":{"module":"commonjs","moduleResolution":"node10","jsx":"preserve"}}`+"\n")
			commitFile(repo, "app/node_modules/n/index.ts", "export const N = 1;\n")
			return repo
		}, `^ matches: \(none tracked at HEAD\)$`),
		Entry("a prefix that holds only a file under a dot-prefixed directory lists nothing, because the scan does not count it", func() string {
			skipWithoutRealTypeScriptCompiler()
			repo := newTempGitRepo()
			commitFile(repo, "package.json", tsRealCompilerPackageJSON(realTypescriptVersion()))
			installRealTypescriptCompiler(repo, true)
			commitFile(repo, "tsconfig.json", `{"compilerOptions":{"module":"commonjs","moduleResolution":"node10","jsx":"preserve"}}`+"\n")
			commitFile(repo, "app/.gen/g.ts", "export const G = 1;\n")
			return repo
		}, `^ matches: \(none tracked at HEAD\)$`),
		Entry("a prefix that holds only a test file lists it, because the scan's layer rules read test files too", func() string {
			skipWithoutRealTypeScriptCompiler()
			repo := newTempGitRepo()
			commitFile(repo, "package.json", tsRealCompilerPackageJSON(realTypescriptVersion()))
			installRealTypescriptCompiler(repo, true)
			commitFile(repo, "tsconfig.json", `{"compilerOptions":{"module":"commonjs","moduleResolution":"node10","jsx":"preserve"}}`+"\n")
			commitFile(repo, "app/page.test.tsx", "export const P = 1;\n")
			return repo
		}, `^ matches: app/page\.test\.tsx$`),
		Entry("a prefix outside the selected root lists nothing, because the scan analyses only the sources under a selected root", func() string {
			skipWithoutRealTypeScriptCompiler()
			repo := newTempGitRepo()
			commitFile(repo, "package.json", tsRealCompilerPackageJSON(realTypescriptVersion()))
			installRealTypescriptCompiler(repo, true)
			commitFile(repo, "web/tsconfig.json", `{"compilerOptions":{"module":"commonjs","moduleResolution":"node10","jsx":"preserve"}}`+"\n")
			commitFile(repo, "web/page.ts", "export const W = 1;\n")
			commitFile(repo, "app/page.ts", "export const A = 1;\n")
			return repo
		}, `^ matches: \(none tracked at HEAD\)$`),
	)

	// The scan is the reference here: a test file under a layer's prefix is a layer member in the default scope, and the
	// forbidden import from it is reported. The expectations come from the scan's own output, not from the preview.
	It("the scan's own layer membership counts a test file in its layer, and reports the forbidden import from it", func() {
		skipWithoutRealTypeScriptCompiler()
		repo := newTempGitRepo()
		commitFile(repo, "package.json", tsRealCompilerPackageJSON(realTypescriptVersion()))
		installRealTypescriptCompiler(repo, true)
		commitFile(repo, "tsconfig.json", `{"compilerOptions":{"module":"commonjs","moduleResolution":"node10","jsx":"preserve"}}`+"\n")
		commitFile(repo, "project.json", `{"schema_version":"1","roots":["."],"layers":[{"name":"app","prefixes":["app"]},{"name":"lib","prefixes":["lib"]}],"forbidden_imports":[{"from":"app","to":"lib"}]}`+"\n")
		commitFile(repo, "lib/l.ts", "export const L = 1;\n")
		commitFile(repo, "app/page.test.ts", "import { L } from \"../lib/l\";\n\nexport const P = L;\n")

		stdout, stderr, exitCode := runCoachCodesignalBaselineRaw(repo, "--project-config", "project.json", "--project-language", "typescript", "--format=json")
		Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
		counts, present := decodeLayerMembership(stdout, "head")
		Expect(present).To(BeTrue(), "stdout: %s", stdout)
		Expect(counts).To(Equal(layerMembershipCounts{analyzedFiles: 2, filesOutsideLayer: 0}), "the test file is a member of layer app, so it is analysed: %s", stdout)

		report := decodeCoachReport(stdout)
		Expect(report.ProjectChanges).To(HaveLen(1), "got %s", stdout)
		change := report.ProjectChanges[0]
		Expect(change.RuleID).To(Equal("architecture.layer_violation"))
		Expect(change.MachineEvidence).To(HaveKeyWithValue("importer", "app/page.test.ts"))
		Expect(change.MachineEvidence).To(HaveKeyWithValue("importee", "lib/l.ts"))
	})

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
