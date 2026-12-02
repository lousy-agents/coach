package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/internal/tstestutil"
)

// A standard Next.js repository is supported, and the proof is the project create-next-app itself generates (#1132, gate
// 6). cmd/coach/testdata/scaffolds holds the scaffold as generated, minus node_modules, with a manifest of how it was made.
//
// The expectations are written by hand from the scaffold's own files, before any run:
//   - tsconfig.json declares paths {"@/*": ["./*"]} and includes next-env.d.ts, **/*.ts, **/*.tsx and **/*.mts. Its
//     TypeScript sources are app/layout.tsx, app/page.tsx and next.config.ts, so 3. next-env.d.ts is a declaration file.
//   - The scaffold declares typescript ^5 and Coach reads with its own 7.0.2, so a scan that works says so as a limit.
//   - A user with no compiler is told to pin one with mise, and a user with the pin gets a complete scan that changes nothing.
var _ = Describe("The create-next-app scaffold is the committed proof that a standard Next.js repository is supported (#1132)", Label("ts-project-backend"), func() {
	const checkProject = "--check-project"

	BeforeEach(func() {
		skipWithoutRealTypeScriptCompiler()
	})

	scanArgs := func(extra ...string) []string {
		return append([]string{"--baseline", "--project-language", "typescript", "--no-interactive", "--format=json", "--fail-on-incomplete-coverage"}, extra...)
	}

	It("records the generator, version and command that made it, and the TypeScript range it declares", func() {
		manifest := readNextScaffoldManifest()

		Expect(manifest.Generator).To(Equal("create-next-app"))
		Expect(manifest.Version).To(Equal(nextScaffoldVersion))
		Expect(manifest.Command).To(And(ContainSubstring("create-next-app@"+nextScaffoldVersion), ContainSubstring(`--import-alias "@/*"`)))
		Expect(manifest.GeneratedOn).To(MatchRegexp(`^\d{4}-\d{2}-\d{2}$`))
		Expect(manifest.TypeScriptRange).To(Equal("^5"))
	})

	It("declares exactly the TypeScript sources and the path alias the hand-written expectation names", func() {
		files := scaffoldFiles(nextScaffoldDirectory)
		var sources []string
		for name := range files {
			if isTypeScriptSourceName(name) {
				sources = append(sources, name)
			}
		}
		slices.Sort(sources)

		Expect(sources).To(Equal(nextScaffoldSources))
		Expect(files["tsconfig.json"]).To(ContainSubstring(`"@/*": ["./*"]`))
		Expect(files).NotTo(HaveKey("node_modules/typescript/package.json"), "the scaffold is committed without node_modules")
	})

	When("no TypeScript compiler is available", func() {
		It("says the compiler step cannot be run, and names the mise command on its own line, in --check-project and in the scan", func() {
			toolchain := newTSToolchain(false)
			repo := nextScaffoldRepo(nextRootsPolicy, nil)
			command := regexp.MustCompile(`(?m)^\s*mise use -g npm:typescript@` + regexp.QuoteMeta(tstestutil.TypeScriptVersion()) + `$`)

			checkOut, checkErr, _ := toolchain.run(repo, "--baseline", "--project-language", "typescript", checkProject, "--format", "json")
			scanOut, scanErr, scanExit := toolchain.run(repo, scanArgs()...)

			var readiness struct {
				Checks      struct{ Compiler struct{ Code, Detail string } }
				NextActions []struct {
					Kind       string
					Executable bool
					Detail     string
				} `json:"next_actions"`
			}
			Expect(json.Unmarshal(checkOut, &readiness)).To(Succeed(), "stdout: %.400s stderr: %s", checkOut, checkErr)
			Expect(readiness.Checks.Compiler.Code).To(Equal("typescript_compiler_missing"))
			Expect(readiness.Checks.Compiler.Detail).To(MatchRegexp(command.String()))
			prepare := slices.IndexFunc(readiness.NextActions, func(a struct {
				Kind       string
				Executable bool
				Detail     string
			}) bool {
				return a.Kind == "prepare_compiler"
			})
			Expect(prepare).To(BeNumerically(">=", 0), "next_actions: %+v", readiness.NextActions)
			Expect(readiness.NextActions[prepare].Executable).To(BeFalse())
			Expect(scanExit).To(Equal(2), "stdout: %.300s", scanOut)
			Expect(string(scanErr) + string(scanOut)).To(MatchRegexp(command.String()))
			Expect(string(checkOut)+string(scanErr)+string(scanOut)).NotTo(MatchRegexp(`npm (i|install|add)\b`), "no message suggests installing into the project")
		})
	})

	When("TypeScript is pinned globally with mise, as in the owner's ruling", func() {
		It("reads the scaffold complete, exits 0, analyses every source with no syntax error, and leaves the repository as it found it", func() {
			toolchain := newTSToolchain(true)
			repo := nextScaffoldRepo(nextRootsPolicy, nil)
			packageJSON, err := os.ReadFile(filepath.Join(repo, "package.json"))
			Expect(err).NotTo(HaveOccurred())

			stdout, stderr, exitCode := toolchain.run(repo, scanArgs()...)

			report := decodeCoachReport(stdout)
			Expect(report.ProjectCoverage).NotTo(BeNil(), "stdout: %.400s stderr: %s", stdout, stderr)
			Expect(report.ProjectCoverage.Complete).To(BeTrue(), "%+v", report.ProjectCoverage)
			Expect(report.ProjectCoverage.Counts["files_analyzed"]).To(Equal(len(nextScaffoldSources)), "%+v", report.ProjectCoverage)
			Expect(report.Summary.FilesAnalyzed).To(Equal(len(nextScaffoldSources)))
			for _, diagnostic := range report.Diagnostics {
				Expect(diagnostic.Kind).NotTo(Equal("syntax_errors"), "%s has a syntax error", diagnostic.Path)
			}
			Expect(report.ProjectProvenance).NotTo(BeNil())
			Expect(report.ProjectProvenance.Runtime.CompilerVersion).To(Equal(tstestutil.TypeScriptVersion()))
			Expect(report.ProjectProvenance.Runtime.CompilerOrigin).To(Equal("mise_global"))
			Expect(exitCode).To(Equal(0), "stderr: %s", stderr)

			status := exec.Command("git", "status", "--porcelain", "--ignored")
			status.Dir = repo
			porcelain, statusErr := status.Output()
			Expect(statusErr).NotTo(HaveOccurred())
			Expect(string(porcelain)).To(BeEmpty(), "the scan wrote or ignored nothing in the repository")
			after, err := os.ReadFile(filepath.Join(repo, "package.json"))
			Expect(err).NotTo(HaveOccurred())
			Expect(after).To(Equal(packageJSON))
			Expect(filepath.Join(repo, "node_modules")).NotTo(BeADirectory())
		})

		It("is ready with limits, because the scaffold declares ^5 and Coach reads with its own compiler", func() {
			toolchain := newTSToolchain(true)
			repo := nextScaffoldRepo(nextRootsPolicy, nil)

			stdout, stderr, _ := toolchain.run(repo, "--baseline", "--project-language", "typescript", checkProject, "--format", "json")

			var readiness struct {
				Status string
				Gaps   []map[string]any
			}
			Expect(json.Unmarshal(stdout, &readiness)).To(Succeed(), "stdout: %.400s stderr: %s", stdout, stderr)
			Expect(readiness.Status).To(Equal("ready_with_limits"))
		})

		It("matches the layer app with the app directory's files, and names no unmatched layer", func() {
			toolchain := newTSToolchain(true)
			repo := nextScaffoldRepo(nextAppLayerPolicy, nil)

			stdout, stderr, exitCode := toolchain.run(repo, scanArgs()...)

			report := decodeCoachReport(stdout)
			Expect(report.ProjectScope).NotTo(BeNil(), "stdout: %.400s", stdout)
			Expect(report.ProjectScope.Head.MatchedLayers).To(ConsistOf("app"), "%+v", report.ProjectScope.Head)
			Expect(report.ProjectScope.Head.UnmatchedLayers).To(BeEmpty(), "%+v", report.ProjectScope.Head)
			membership, present := decodeLayerMembership(stdout, "head")
			Expect(present).To(BeTrue(), "layer_membership is computed: %.400s", stdout)
			Expect(membership.analyzedFiles).To(Equal(float64(len(nextScaffoldSources))))
			Expect(membership.filesOutsideLayer).To(Equal(float64(1)), "next.config.ts is the one source outside app/")
			for _, diagnostic := range report.ProjectCoverage.Diagnostics {
				Expect(diagnostic.Code).NotTo(ContainSubstring("unmatched"), "no unmatched-layer cause: %+v", diagnostic)
			}
			Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
		})

		It("reports exactly one layer violation for a forbidden import written through the @/ alias, under --base", func() {
			toolchain := newTSToolchain(true)
			repo := nextScaffoldRepo(nextLayersPolicy, map[string]string{
				"app/domain/model.ts": "export const model = 1;\n",
				"app/ui/view.ts":      "import { model } from \"@/app/domain/model\";\n\nexport const view = model + 1;\n",
			})
			base := runGitInRepo(repo, "rev-parse", "HEAD")
			commitFile(repo, "app/domain/model.ts", "import { view } from \"@/app/ui/view\";\n\nexport const model = view;\n")

			stdout, stderr, exitCode := toolchain.run(repo, "--base", base, "--project-language", "typescript", "--no-interactive", "--format=json", "--fail-on-incomplete-coverage")

			report := decodeCoachReport(stdout)
			Expect(report.ProjectCoverage).NotTo(BeNil(), "stdout: %.400s", stdout)
			Expect(report.ProjectCoverage.Complete).To(BeTrue(), "%+v", report.ProjectCoverage)
			Expect(layerViolationCount(report)).To(Equal(1), "project changes: %+v", report.ProjectChanges)
			Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
		})

		DescribeTable("a layer-violating import written in a test file is no finding at the default scope, and one stamped test_only under --scope all (#1111)",
			func(scope []string, want []string, wantScope string) {
				toolchain := newTSToolchain(true)
				repo := nextScaffoldRepo(nextLayersPolicy, map[string]string{
					"app/domain/model.ts":      "export const model = 1;\n",
					"app/ui/view.ts":           "export const view = 2;\n",
					"app/domain/model.test.ts": "import { view } from \"@/app/ui/view\";\n\nexport const used = view;\n",
				})
				stdout, stderr, exitCode := toolchain.run(repo, scanArgs(scope...)...)

				changes := projectChangesOf(stdout, layerViolationRule)
				Expect(projectChangePaths(changes)).To(ConsistOf(want), "%.600s stderr: %s", stdout, stderr)
				if wantScope != "" {
					Expect(sourceScopeForPath(stdout, "app/domain/model.test.ts")).To(Equal(wantScope))
				}
				Expect(decodeCoachReport(stdout).ProjectCoverage.Complete).To(BeTrue(), "the test file is in the tsconfig, so it is no gap at either scope")
				Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
			},
			Entry("at the default scope", []string(nil), []string(nil), ""),
			Entry("under --scope all", []string{"--scope", "all"}, []string{"app/domain/model.test.ts"}, "test_only"),
		)

		DescribeTable("reports no layer violation for an import through an alias the scaffold does not resolve, and says which kind of miss it is",
			func(specifier string, diagnosticKind string) {
				toolchain := newTSToolchain(true)
				repo := nextScaffoldRepo(nextLayersPolicy, map[string]string{
					"app/domain/model.ts": "export const model = 1;\n",
					"app/ui/view.ts":      "import { model } from \"@/app/domain/model\";\n\nexport const view = model + 1;\n",
				})
				base := runGitInRepo(repo, "rev-parse", "HEAD")
				commitFile(repo, "app/domain/model.ts", "import { view } from \""+specifier+"\";\n\nexport const model = view;\n")

				stdout, stderr, _ := toolchain.run(repo, "--base", base, "--project-language", "typescript", "--no-interactive", "--format=json")

				report := decodeCoachReport(stdout)
				Expect(report.ProjectCoverage).NotTo(BeNil(), "stdout: %.400s stderr: %s", stdout, stderr)
				Expect(layerViolationCount(report)).To(BeZero(), "project changes: %+v", report.ProjectChanges)
				var kinds []string
				for _, diagnostic := range report.Diagnostics {
					kinds = append(kinds, diagnostic.Kind)
				}
				Expect(kinds).To(ContainElement(diagnosticKind), "diagnostics: %+v", report.Diagnostics)
			},
			Entry("a relative path to a file the repository does not have is unresolved", "../ui/missing", "project_import_unresolved"),
			Entry("a file the @/ alias claims and the repository does not have is unresolved", "@/app/ui/missing", "project_import_unresolved"),
			// Pins today's behavior: no alias claims ~/, so it is taken for an npm package. A change here is intended once #1134 lands.
			Entry("a prefix no alias claims (~/ where the alias is @/) is taken for a package, so it is external and not evaluated", "~/app/ui/view", "project_external_imports_not_evaluated"),
		)
	})
})
