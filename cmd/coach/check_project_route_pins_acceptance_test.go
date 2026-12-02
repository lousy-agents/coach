package main

import (
	"fmt"
	"os"

	"github.com/lousy-agents/coach/internal/codesignalcli/tstoolchain"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// Pins for the clauses of --check-project's prepare_compiler routing that a behaviour row alone leaves open (#1091): the
// exact sentence it prints when nothing can run, which policy and which revision decide the menu.
var _ = Describe("coach codesignal --check-project's prepare_compiler routing is decided by the policy and revision it reports on (#1091)", func() {
	supported := tstoolchain.SupportedTypescriptVersions[0]

	repoWithPackages := func(policies map[string]string) string {
		repo := newTempGitRepo()
		manifest := fmt.Sprintf(`{"name":"example","version":"1.0.0","devDependencies":{"typescript":%q}}`+"\n", supported)
		for _, pkg := range []string{"packages/a", "packages/b"} {
			commitFile(repo, pkg+"/package.json", manifest)
			commitFile(repo, pkg+"/package-lock.json", `{"name":"example","lockfileVersion":3}`+"\n")
			commitFile(repo, pkg+"/tsconfig.json", `{"compilerOptions":{}}`+"\n")
		}
		for name, content := range policies {
			commitFile(repo, name, content)
		}
		return repo
	}
	pathWithNpm := func() string {
		return writeStubNodeScript("v24.9.9") + string(os.PathListSeparator) + writeRecordingStubPackageManagerScript("npm", "11.0.0") + string(os.PathListSeparator) + pathExcludingToolchain()
	}
	const bothRoots = `{"schema_version":"1","roots":["packages/a","packages/b"]}` + "\n"
	const oneRoot = `{"schema_version":"1","roots":["packages/a"]}` + "\n"
	prepareCompiler := func(doc readinessResultDoc) readinessNextActionDoc {
		for _, action := range doc.NextActions {
			if action.Kind == "prepare_compiler" {
				return action
			}
		}
		Fail(fmt.Sprintf("no prepare_compiler next action in %v", doc.NextActions))
		return readinessNextActionDoc{}
	}
	const everythingRuledOut = "no compiler-setup choice is executable here: project_mise (mise_unverifiable), global_mise (mise_unverifiable), project_package (manifest_context_ambiguous)."

	When("the policy selects two roots that each own a manifest and nothing else can run the step", func() {
		It("prints the whole sentence of what was ruled out, offers no choices, and says the same in text", func() {
			repo := repoWithPackages(map[string]string{"project.json": bothRoots})

			doc, text := checkProjectBothFormats(repo, pathWithNpm(), "--project-config", "project.json")

			action := prepareCompiler(doc)
			Expect(action.Executable).To(BeFalse())
			Expect(action.Detail).To(Equal(everythingRuledOut))
			Expect(action.Choices).To(BeNil(), "main offered [npm] here; a step nothing can run offers no choice")
			Expect(text).To(ContainSubstring(everythingRuledOut))
		})
	})

	When("the discovered project.json is committed and gone from disk, and the commit selects the one manifest context", func() {
		It("judges project_package on the commit's policy, as the readiness does", func() {
			repo := newTempGitRepo()
			commitFile(repo, "package.json", fmt.Sprintf(`{"name":"example","version":"1.0.0","devDependencies":{"typescript":%q}}`+"\n", supported))
			commitFile(repo, "package-lock.json", `{"name":"example","lockfileVersion":3}`+"\n")
			commitFile(repo, "tsconfig.json", `{"compilerOptions":{}}`+"\n")
			commitFile(repo, "project.json", `{"schema_version":"1","roots":["."]}`+"\n")
			Expect(os.Remove(repo + "/project.json")).To(Succeed())

			doc, _ := checkProjectBothFormats(repo, pathWithNpm())

			action := prepareCompiler(doc)
			Expect(action.Executable).To(BeTrue(), "detail: %s", action.Detail)
			Expect(action.Detail).To(ContainSubstring("offers project-package setup"))
		})
	})

	When("the declared pin is exact and supported, a lockfile names npm, and a different compiler is installed", func() {
		It("reports the unsupported-TypeScript wording, as the scan does, and not the terminal route", func() {
			repo := newTempGitRepo()
			commitFile(repo, "package.json", fmt.Sprintf(`{"name":"example","version":"1.0.0","devDependencies":{"typescript":%q}}`+"\n", supported))
			commitFile(repo, "package-lock.json", `{"name":"example","lockfileVersion":3}`+"\n")
			commitFile(repo, "tsconfig.json", `{"compilerOptions":{}}`+"\n")
			commitFile(repo, "project.json", `{"schema_version":"1","roots":["."]}`+"\n")
			writeWorktreeFile(repo, "node_modules/typescript/package.json", `{"name":"typescript","version":"5.4.0"}`+"\n")

			doc, _ := checkProjectBothFormats(repo, pathWithNpm(), "--project-config", "project.json")

			action := prepareCompiler(doc)
			Expect(action.Executable).To(BeTrue(), "project_package can reinstall the pinned compiler")
			Expect(tstoolchain.IsUnsupportedTypescriptGuidance(action.Detail)).To(BeTrue(), "a mismatch's detail is the wording, as the non-terminal scan prints it; got: %s", action.Detail)
			Expect(action.Detail).NotTo(ContainSubstring("on a terminal:"))
		})
	})

	When("a mismatch is found under two roots that each own a manifest, so project_package is withheld", func() {
		It("reports the unsupported-TypeScript wording, as the scan does, and not the ruled-out reasons", func() {
			repo := repoWithPackages(map[string]string{"project.json": bothRoots})
			writeInstalledTypescriptCompilerUnder(repo, "packages/a", "5.4.0")
			writeInstalledTypescriptCompilerUnder(repo, "packages/b", "5.4.0")

			doc, _ := checkProjectBothFormats(repo, pathWithNpm(), "--project-config", "project.json")

			action := prepareCompiler(doc)
			Expect(action.Executable).To(BeFalse())
			Expect(tstoolchain.IsUnsupportedTypescriptGuidance(action.Detail)).To(BeTrue(), "the wording is the way out; got: %s", action.Detail)
		})
	})

	When("two policies in one repository select different roots", func() {
		It("decides the step from the policy that was named", func() {
			repo := repoWithPackages(map[string]string{"one.json": oneRoot, "two.json": bothRoots})

			one, _ := checkProjectBothFormats(repo, pathWithNpm(), "--project-config", "one.json")
			two, _ := checkProjectBothFormats(repo, pathWithNpm(), "--project-config", "two.json")

			Expect(prepareCompiler(one).Executable).To(BeTrue(), "one.json selects one manifest context")
			Expect(prepareCompiler(two).Executable).To(BeFalse(), "two.json selects two")
			Expect(prepareCompiler(two).Detail).To(Equal(everythingRuledOut))
		})
	})
})
