package main

import (
	"fmt"
	"os"

	"github.com/lousy-agents/coach/internal/codesignalcli/tstoolchain"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// --check-project and the interactive scan decide from different facts whether a prepare_compiler step can be run, and
// they disagreed (#1091). "Executable" means some consented Coach flow can run the step, and the scan's setup menu is
// that flow's own decision: project_package is withheld there when several manifest contexts would make one install
// unable to satisfy every selected root. --check-project shall report what the scan would offer.
var _ = Describe("coach codesignal --check-project reports a prepare_compiler step the way the scan's setup menu decides it (#1091)", func() {
	supported := tstoolchain.SupportedTypescriptVersions[0]

	twoContextRepo := func() string {
		repo := newTempGitRepo()
		commitFile(repo, "project.json", `{"schema_version":"1","roots":["packages/a","packages/b"]}`+"\n")
		manifest := fmt.Sprintf(`{"name":"example","version":"1.0.0","devDependencies":{"typescript":%q}}`+"\n", supported)
		for _, pkg := range []string{"packages/a", "packages/b"} {
			commitFile(repo, pkg+"/package.json", manifest)
			commitFile(repo, pkg+"/package-lock.json", `{"name":"example","lockfileVersion":3}`+"\n")
			commitFile(repo, pkg+"/tsconfig.json", `{"compilerOptions":{}}`+"\n")
		}
		return repo
	}
	oneContextRepo := func() string {
		repo := newTempGitRepo()
		commitFile(repo, "project.json", `{"schema_version":"1","roots":["."]}`+"\n")
		commitFile(repo, "package.json", fmt.Sprintf(`{"name":"example","version":"1.0.0","devDependencies":{"typescript":%q}}`+"\n", supported))
		commitFile(repo, "package-lock.json", `{"name":"example","lockfileVersion":3}`+"\n")
		commitFile(repo, "tsconfig.json", `{"compilerOptions":{}}`+"\n")
		return repo
	}
	pathWithNpm := func() string {
		return writeStubNodeScript("v24.9.9") + string(os.PathListSeparator) + writeRecordingStubPackageManagerScript("npm", "11.0.0") + string(os.PathListSeparator) + pathExcludingToolchain()
	}
	prepareCompilerAction := func(doc readinessResultDoc) readinessNextActionDoc {
		for _, action := range doc.NextActions {
			if action.Kind == "prepare_compiler" {
				return action
			}
		}
		Fail(fmt.Sprintf("no prepare_compiler next action in %v", doc.NextActions))
		return readinessNextActionDoc{}
	}

	When("the policy selects two roots that each own a manifest, so the scan withholds project_package as ambiguous", func() {
		It("reports the step as not executable, says why, and does not offer npm as a verified choice", func() {
			repo := twoContextRepo()

			doc, text := checkProjectBothFormats(repo, pathWithNpm(), "--project-config", "project.json")

			action := prepareCompilerAction(doc)
			Expect(action.Executable).To(BeFalse(), "the scan's menu offers nothing here, so no consented flow can run this step")
			Expect(action.Choices).NotTo(ContainElement("npm"), "project_package is not a verified choice when the install cannot satisfy every selected root")
			Expect(action.Detail).To(ContainSubstring("manifest_context_ambiguous"))
			Expect(text).To(ContainSubstring("prepare_compiler (executable=false)"))
			Expect(text).To(ContainSubstring("manifest_context_ambiguous"))
		})
	})

	When("one manifest context declares the supported compiler with a lockfile, and no mise scope is configured", func() {
		It("keeps the step executable and names the interactive terminal scan as the route, never --prepare-compiler", func() {
			repo := oneContextRepo()

			doc, text := checkProjectBothFormats(repo, pathWithNpm(), "--project-config", "project.json")

			action := prepareCompilerAction(doc)
			Expect(action.Executable).To(BeTrue())
			Expect(action.Detail).To(ContainSubstring("on a terminal: "))
			Expect(action.Detail).To(ContainSubstring("offers project-package setup"))
			Expect(text).To(ContainSubstring("offers project-package setup"))
			Expect(text).NotTo(ContainSubstring("--prepare-compiler"), "no mise choice is verified, so no message may name the flag that only runs mise")
		})
	})
})
