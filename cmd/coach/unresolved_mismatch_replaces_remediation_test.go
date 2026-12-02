package main

import (
	"github.com/lousy-agents/coach/internal/codesignalcli/projectreadiness"
	"github.com/lousy-agents/coach/internal/codesignalcli/tssetup"
	"github.com/lousy-agents/coach/internal/codesignalcli/tstoolchain"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("unresolvedAppendedLine: a version mismatch shows its wording in place of its remediation", func() {
	const mismatchWording = "Coach analyses with TypeScript 7.0.2. This project declares 7.0.2 (installed 5.9.3). To scan it without changing the project, make 7.0.2 available through mise, with this command:\n" +
		"  mise use -g npm:typescript@7.0.2\n" +
		"That is a global mise pin: a bare tsc in any directory without its own mise pin, including this project, becomes 7.0.2; undo with mise unuse -g npm:typescript."

	mismatchWithAProjectPackageChoice := func() *tssetup.CompilerUnresolvedErrorWithReadiness {
		return &tssetup.CompilerUnresolvedErrorWithReadiness{
			CompilerUnresolvedError: &tstoolchain.CompilerUnresolvedError{Code: projectreadiness.GapTypescriptVersionMismatch},
			Readiness: &projectreadiness.Result{
				Checks: projectreadiness.Checks{
					PackageManager: projectreadiness.Check{State: projectreadiness.Pass, Kind: "npm", Version: "11.2.0"},
					Compiler: projectreadiness.Check{
						State:           projectreadiness.Fail,
						Code:            projectreadiness.GapTypescriptVersionMismatch,
						DeclaredVersion: tstoolchain.SupportedTypescriptVersions[0],
						Detail:          mismatchWording,
					},
				},
				MiseChoices: []projectreadiness.MiseChoice{
					{Kind: "mise_project", Reason: "mise_unconfigured"},
					{Kind: "mise_global", Reason: "mise_unconfigured"},
				},
			},
		}
	}

	oneManifestContext := func() string {
		repo := newTempGitRepo()
		commitFile(repo, "package.json", `{"name":"example","version":"1.0.0"}`+"\n")
		commitFile(repo, ".lousy-agents/coach.json", `{"schema_version":"1","roots":["."]}`+"\n")
		return repo
	}

	When("the mismatch has an executable remediation, a project-package choice, on a non-terminal scan", func() {
		It("has a remediation to replace, so the replacement is exercised", func() {
			unresolved := mismatchWithAProjectPackageChoice()

			Expect(scanSetupRemediation(unresolved, oneManifestContext())).NotTo(BeEmpty())
		})

		It("prints the wording alone, with the remediation it replaces gone", func() {
			unresolved := mismatchWithAProjectPackageChoice()

			Expect(unresolvedAppendedLine(unresolved, false, "typescript", oneManifestContext())).To(Equal(forUserWithMise(mismatchWording, "coach codesignal --baseline --project-language typescript")),
				"a mismatch shows the unsupported-TypeScript wording in place of its remediation, never after it, in the form a user with mise gets")
		})
	})
})
