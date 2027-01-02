package main

import (
	"os"
	"regexp"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("coach codesignal --init on a TypeScript repository", Label("ts-project-backend"), func() {
	var emptyCache []string

	BeforeEach(func() {
		emptyCache = append(os.Environ(), "XDG_CACHE_HOME="+GinkgoT().TempDir())
	})

	It("AC-1.1: proposes the directions its imports follow, fetching coach's TypeScript first and writing nothing", func() {
		repo := newTypeScriptShopRepo()
		before := gitStatusOf(repo)

		report, stderr := runCoachInitLanguages(repo, emptyCache)

		Expect(stderr).To(ContainSubstring("downloading TypeScript " + realTypescriptVersion()))
		Expect(report.Status).To(Equal("proposed"))
		Expect(report.Language).To(Equal("typescript"))
		Expect(report.PolicyPath).To(Equal(initPolicyPath))
		Expect(report.Policy.Language).To(Equal("typescript"))
		Expect(report.Policy.Roots).To(Equal([]string{"."}))
		Expect(report.Policy.ForbiddenImports).To(Equal([]struct{ From, To string }{{"src-db", "src-routes"}, {"src-db", "src-services"}}))
		Expect(report.Rules[0].CompilerEnforced).To(HaveValue(BeFalse()))
		Expect(report.FileRules).To(ContainElement("coupling.deep_relative_import"))
		Expect(report.OtherLanguages).To(BeEmpty())
		Expect(report.NextAction.Kind).To(Equal("review_and_adopt"))
		Expect(gitStatusOf(repo)).To(Equal(before))
	})

	It("AC-2.2: writes a policy that a plain scan then reads as a TypeScript policy", func() {
		repo := newTypeScriptShopRepo()

		report, _ := runCoachInitLanguages(repo, emptyCache, "--output", initPolicyPath)
		stdout, stderr, exitCode := runCoachBinary(commandPath, repo, emptyCache, "codesignal", "--baseline", "--format", "json", "--fail-on-incomplete-coverage")

		Expect(report.Written).To(HaveValue(Equal(initPolicyPath)))
		Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
		Expect(string(stdout)).To(ContainSubstring(`"project_language":{"language":"typescript","source":"policy"}`))
	})

	It("proposes nothing while a source file cannot be parsed, and says which", func() {
		repo := newTypeScriptShopRepo()
		commitFile(repo, "src/db/broken.ts", "export const = \n")

		report, _ := runCoachInitLanguages(repo, emptyCache)

		Expect(report.Status).To(Equal("no_rules"))
		Expect(report.Policy).To(BeNil())
		Expect(report.Rules[0].Reason).To(ContainSubstring("src/db/broken.ts"))
		Expect(report.NextAction.Kind).To(Equal("fix_and_rerun"))
	})
})

var _ = Describe("what coach codesignal --init says about a TypeScript project it cannot fully read", Label("ts-project-backend"), func() {
	It("names the unlisted file and how to list it", func() {
		repo := newTypeScriptShopRepo()
		commitFile(repo, "vitest.config.ts", "export default {}\n")

		report, _ := runCoachInitLanguages(repo, nil)

		Expect(report.Status).To(Equal("no_rules"))
		Expect(report.Rules[0].Reason).To(And(ContainSubstring("Fix and commit"), ContainSubstring("vitest.config.ts"), ContainSubstring("tsconfig.json")))
		Expect(report.NextAction.Kind).To(Equal("fix_and_rerun"))
	})

	It("does not ask for a fix or a rerun where the tsconfig extends an npm package", func() {
		repo := newTypeScriptShopRepo()
		commitFile(repo, "tsconfig.json", `{"extends":"@tsconfig/node24/tsconfig.json",`+initTSConfig[1:])

		report, _ := runCoachInitLanguages(repo, nil)

		Expect(report.Status).To(Equal("no_rules"))
		Expect(report.Rules[0].Reason).To(And(ContainSubstring("Coach cannot read it yet"), ContainSubstring("@tsconfig/node24"), ContainSubstring("not yet supported")))
		Expect(report.Rules[0].Reason).NotTo(ContainSubstring("Fix and commit"))
		Expect(report.NextAction.Kind).To(Equal("scan"))
		Expect(report.NextAction.Command).To(HaveValue(Equal("coach codesignal --baseline")))
	})
})

var _ = Describe("coach codesignal --init where a TypeScript proposal lacks a prerequisite", Label("ts-project-backend"), func() {
	cacheAndPath := func(path string) []string {
		return append(os.Environ(), "XDG_CACHE_HOME="+GinkgoT().TempDir(), "PATH="+path)
	}
	expectOneNextStep := func(repo string, env []string, kind string, why, next string) {
		GinkgoHelper()
		before := gitStatusOf(repo)
		report, _ := runCoachInitLanguages(repo, env, "--output", initPolicyPath)

		Expect(report.Status).To(Equal("needs_prerequisite"))
		Expect(report.Policy).To(BeNil())
		Expect(report.Written).To(BeNil())
		Expect(report.NextAction.Kind).To(Equal(kind))
		Expect(report.NextAction.RequiresPerson).To(BeTrue())
		Expect(report.NextAction.Command).To(BeNil())
		Expect(report.Rules).To(HaveLen(2))
		Expect(report.Rules[0].State).To(Equal("off"))
		Expect(report.Rules[0].Reason).To(ContainSubstring(why))
		Expect(report.Rules[0].TurnOn).To(ContainSubstring(next))
		Expect(gitStatusOf(repo)).To(Equal(before))

		text, stderr, exitCode := runCoachBinary(commandPath, repo, env, "codesignal", "--init")
		Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
		Expect(string(text)).To(ContainSubstring("status needs_prerequisite"))
		Expect(string(text)).To(MatchRegexp(`(?m)^Next: .*` + regexp.QuoteMeta(next) + `.*coach codesignal --init again\.$`))
		Expect(strings.Count(string(text), "Next:")).To(Equal(1))
	}

	It("AC-3.1: asks for a tsconfig.json when none is committed", func() {
		repo := newTempGitRepo()
		commitFile(repo, "src/index.ts", "export const one = 1\n")

		expectOneNextStep(repo, cacheAndPath(os.Getenv("PATH")), "add_tsconfig", "no tsconfig.json", "add a tsconfig.json")
	})

	It("AC-3.1: says a tsconfig.json under a test directory is not counted", func() {
		repo := newTempGitRepo()
		commitFile(repo, "test/tsconfig.json", "{}\n")
		commitFile(repo, "src/index.ts", "export const one = 1\n")

		expectOneNextStep(repo, cacheAndPath(os.Getenv("PATH")), "add_tsconfig", "outside test and generated directories", "add a tsconfig.json")
	})

	It("AC-3.1: asks for Node when PATH has none", func() {
		repo := newTempGitRepo()
		commitTypeScriptShop(repo)

		expectOneNextStep(repo, cacheAndPath(pathOfOnly(nil)), "install_node", "Node 24 or 26", "install Node 24 or 26")
	})

	It("AC-3.1: names the Node it found when that one is not supported", func() {
		repo := newTempGitRepo()
		commitTypeScriptShop(repo)
		path := pathOfOnly(map[string]string{"node": "echo v22.1.0"})

		expectOneNextStep(repo, cacheAndPath(path), "install_node", "found v22.1.0", "install Node 24 or 26")
	})

	DescribeTable("AC-3.1: asks for TypeScript when the project installed none",
		func(declares bool, next string) {
			skipWithoutRealTypeScriptCompiler()
			repo := newTempGitRepo()
			commitTypeScriptShop(repo)
			if declares {
				commitFile(repo, "package.json", tsRealCompilerPackageJSON(realTypescriptVersion()))
			}

			expectOneNextStep(repo, append(cacheAndPath(os.Getenv("PATH")), "HOME="+GinkgoT().TempDir()), "add_compiler",
				"typescript_compiler_missing", next)
		},
		Entry("and declares none", false, "npm install -D typescript@"),
		Entry("and declares one it has not installed", true, "install this project's dependencies"),
	)

	It("AC-3.1: says which npm it needs when it cannot fetch TypeScript for want of one", func() {
		repo := newTypeScriptShopRepo()

		expectOneNextStep(repo, cacheAndPath(nodeOnlyPath()), "fetch_compiler", "could not get its copy of TypeScript",
			"coach needs npm 8.14.0 or later on PATH")
	})

	It("AC-3.1: says to check the network or registry when the fetch fails", func() {
		repo := newTypeScriptShopRepo()
		path := nodeOnlyPath()
		stubNPM(path, `[ "$1" = --version ] && { echo 10.9.0; exit 0; }; exit 1`)

		expectOneNextStep(repo, cacheAndPath(path), "fetch_compiler", "could not get its copy of TypeScript",
			"check the network or your npm registry setting")
	})
})
