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

// A standard React Router repository is supported, and the proof is the project create-react-router itself generates (#1132,
// gate 6), as the Next.js scaffold is (next_scaffold_acceptance_test.go).
//
// The expectations are written by hand from the scaffold's own files, before any run:
//   - tsconfig.json declares paths {"~/*": ["./app/*"]}, rootDirs [".", "./.react-router/types"] and includes **/* and
//     .react-router/types/**/*. Its TypeScript sources are app/root.tsx, app/routes.ts, app/routes/home.tsx,
//     app/welcome/welcome.tsx, react-router.config.ts and vite.config.ts, so 6.
//   - Its routes write `import type { Route } from "./+types/home"`. The +types files are written by `react-router typegen`
//     under .react-router/types, which the scaffold's own .gitignore hides, so a user's git holds none of them (6 sources).
//     A user who tracks the typegen output adds its three .ts files and one .d.ts file, all listed by the include (10).
//   - The scaffold declares typescript ^5.9.3 and Coach reads with its own compiler, as for the Next.js scaffold.
var _ = Describe("The create-react-router scaffold is the committed proof that a standard React Router repository is supported (#1132)", Label("ts-project-backend"), func() {
	BeforeEach(func() {
		skipWithoutRealTypeScriptCompiler()
	})

	scanArgs := func(extra ...string) []string {
		return append([]string{"--baseline", "--project-language", "typescript", "--no-interactive", "--format=json", "--fail-on-incomplete-coverage"}, extra...)
	}

	It("records the generator, version and command that made it, and the TypeScript range it declares", func() {
		manifest := readReactRouterScaffoldManifest()

		Expect(manifest.Generator).To(Equal("create-react-router"))
		Expect(manifest.Version).To(Equal(reactRouterScaffoldVersion))
		Expect(manifest.Command).To(ContainSubstring("create-react-router@" + reactRouterScaffoldVersion))
		Expect(manifest.GeneratedOn).To(MatchRegexp(`^\d{4}-\d{2}-\d{2}$`))
		Expect(manifest.TypeScriptRange).To(Equal("^5.9.3"))
		raw, err := os.ReadFile(filepath.Join(reactRouterScaffoldDirectory, "manifest.json"))
		Expect(err).NotTo(HaveOccurred())
		Expect(string(raw)).To(ContainSubstring("dev-only"), "the manifest records typegen as a developer step")
	})

	It("declares exactly the TypeScript sources and the path alias the hand-written expectation names, and pins the typegen output", func() {
		files := scaffoldFiles(reactRouterScaffoldDirectory)
		var sources, typegen []string
		for name := range files {
			switch {
			case slices.Contains(reactRouterTypegenFiles, name):
				typegen = append(typegen, name)
			case isTypeScriptSourceName(name):
				sources = append(sources, name)
			}
		}
		slices.Sort(sources)
		slices.Sort(typegen)

		Expect(sources).To(Equal(reactRouterScaffoldSources))
		Expect(typegen).To(Equal(reactRouterTypegenFiles), "the +types files the routes import are pinned, so no scan needs typegen to run")
		Expect(files["tsconfig.json"]).To(ContainSubstring(`"~/*": ["./app/*"]`))
		Expect(files).NotTo(HaveKey("node_modules/typescript/package.json"), "the scaffold is committed without node_modules")
		Expect(files).NotTo(HaveKey("package-lock.json"), "typegen needs an install, whose lockfile is no part of the scaffold")
	})

	When("no TypeScript compiler is available", func() {
		It("says the compiler step cannot be run, and names the mise command on its own line, in --check-project and in the scan", func() {
			toolchain := newTSToolchain(false)
			repo := reactRouterScaffoldRepo(reactRouterRootsPolicy, nil, false)
			command := regexp.MustCompile(`(?m)^\s*mise use -g npm:typescript@` + regexp.QuoteMeta(tstestutil.TypeScriptVersion()) + `$`)

			checkOut, checkErr, _ := toolchain.run(repo, "--baseline", "--project-language", "typescript", "--check-project", "--format", "json")
			scanOut, scanErr, scanExit := toolchain.run(repo, scanArgs()...)

			var readiness struct {
				Checks      struct{ Compiler struct{ Code, Detail string } }
				NextActions []struct {
					Kind       string
					Executable bool
				} `json:"next_actions"`
			}
			Expect(json.Unmarshal(checkOut, &readiness)).To(Succeed(), "stdout: %.400s stderr: %s", checkOut, checkErr)
			Expect(readiness.Checks.Compiler.Code).To(Equal("typescript_compiler_missing"))
			Expect(readiness.Checks.Compiler.Detail).To(MatchRegexp(command.String()))
			prepare := slices.IndexFunc(readiness.NextActions, func(a struct {
				Kind       string
				Executable bool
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
		DescribeTable("reads the scaffold complete, exits 0, analyses every source with no syntax error, and leaves the repository as it found it",
			func(withTypegen bool, analyzed int) {
				toolchain := newTSToolchain(true)
				repo := reactRouterScaffoldRepo(reactRouterRootsPolicy, nil, withTypegen)
				packageJSON, err := os.ReadFile(filepath.Join(repo, "package.json"))
				Expect(err).NotTo(HaveOccurred())

				stdout, stderr, exitCode := toolchain.run(repo, scanArgs()...)

				report := decodeCoachReport(stdout)
				Expect(report.ProjectCoverage).NotTo(BeNil(), "stdout: %.400s stderr: %s", stdout, stderr)
				Expect(report.ProjectCoverage.Complete).To(BeTrue(), "%+v", report.ProjectCoverage)
				Expect(report.ProjectCoverage.Counts["files_analyzed"]).To(Equal(analyzed), "%+v", report.ProjectCoverage)
				Expect(report.Summary.FilesAnalyzed).To(Equal(analyzed))
				Expect(report.ProjectCoverage.Diagnostics).To(BeEmpty(), "the +types imports leave no diagnostic: %+v", report.ProjectCoverage.Diagnostics)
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
			},
			Entry("as a user's git tracks it, with the typegen output absent", false, len(reactRouterScaffoldSources)),
			Entry("with the typegen output tracked", true, len(reactRouterScaffoldSources)+len(reactRouterTypegenFiles)),
		)

		It("is ready with limits, because the scaffold declares ^5.9.3 and Coach reads with its own compiler", func() {
			toolchain := newTSToolchain(true)
			repo := reactRouterScaffoldRepo(reactRouterRootsPolicy, nil, false)

			stdout, stderr, _ := toolchain.run(repo, "--baseline", "--project-language", "typescript", "--check-project", "--format", "json")

			var readiness struct{ Status string }
			Expect(json.Unmarshal(stdout, &readiness)).To(Succeed(), "stdout: %.400s stderr: %s", stdout, stderr)
			Expect(readiness.Status).To(Equal("ready_with_limits"))
		})

		It("matches the layer app with the app directory's files, and names no unmatched layer", func() {
			toolchain := newTSToolchain(true)
			repo := reactRouterScaffoldRepo(reactRouterAppLayerPolicy, nil, false)

			stdout, stderr, exitCode := toolchain.run(repo, scanArgs()...)

			report := decodeCoachReport(stdout)
			Expect(report.ProjectScope).NotTo(BeNil(), "stdout: %.400s", stdout)
			Expect(report.ProjectScope.Head.MatchedLayers).To(ConsistOf("app"), "%+v", report.ProjectScope.Head)
			Expect(report.ProjectScope.Head.UnmatchedLayers).To(BeEmpty(), "%+v", report.ProjectScope.Head)
			membership, present := decodeLayerMembership(stdout, "head")
			Expect(present).To(BeTrue(), "layer_membership is computed: %.400s", stdout)
			Expect(membership.analyzedFiles).To(Equal(float64(len(reactRouterScaffoldSources))))
			Expect(membership.filesOutsideLayer).To(Equal(float64(2)), "react-router.config.ts and vite.config.ts are the sources outside app/")
			for _, diagnostic := range report.ProjectCoverage.Diagnostics {
				Expect(diagnostic.Code).NotTo(ContainSubstring("unmatched"), "no unmatched-layer cause: %+v", diagnostic)
			}
			Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
		})

		It("reports exactly one layer violation for a forbidden import written through the ~/ alias, under --base", func() {
			toolchain := newTSToolchain(true)
			repo := reactRouterScaffoldRepo(reactRouterLayersPolicy, map[string]string{
				"app/domain/model.ts": "export const model = 1;\n",
				"app/ui/view.ts":      "import { model } from \"~/domain/model\";\n\nexport const view = model + 1;\n",
			}, false)
			base := runGitInRepo(repo, "rev-parse", "HEAD")
			commitFile(repo, "app/domain/model.ts", "import { view } from \"~/ui/view\";\n\nexport const model = view;\n")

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
				repo := reactRouterScaffoldRepo(reactRouterLayersPolicy, map[string]string{
					"app/domain/model.ts":      "export const model = 1;\n",
					"app/ui/view.ts":           "export const view = 2;\n",
					"app/domain/model.test.ts": "import { view } from \"~/ui/view\";\n\nexport const used = view;\n",
				}, false)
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
				repo := reactRouterScaffoldRepo(reactRouterLayersPolicy, map[string]string{
					"app/domain/model.ts": "export const model = 1;\n",
					"app/ui/view.ts":      "import { model } from \"~/domain/model\";\n\nexport const view = model + 1;\n",
				}, false)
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
			Entry("a file the ~/ alias claims and the repository does not have is unresolved", "~/ui/missing", "project_import_unresolved"),
			// Pins today's behavior: no alias claims @/, so it is taken for an npm package. A change here is intended once #1134 lands.
			Entry("a prefix no alias claims (@/ where the alias is ~/) is taken for a package, so it is external and not evaluated", "@/ui/view", "project_external_imports_not_evaluated"),
		)
	})
})
