package render

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/pkg/codesignal"
	"github.com/lousy-agents/coach/pkg/domain"
)

var _ = Describe("the causes an incomplete scan names (GitHub issue #999)", func() {
	It("names none for a TypeScript report whose provenance says the required coverage is complete, whatever diagnostics it carries", func() {
		report := &codesignal.Report{
			Scope:           codesignal.Scope{Revision: "abc1234"},
			ProjectCoverage: &domain.Coverage{Phase: "typescript_model_build", Complete: true},
			ProjectProvenance: &codesignal.ProjectProvenance{
				Language: "typescript",
				Head:     codesignal.ProvenanceRevision{Coverage: codesignal.ProvenanceCoverage{Model: "complete", Bypass: "not_requested"}},
			},
			Diagnostics: []codesignal.Diagnostic{{Kind: "project_backend_unavailable", Message: "an earlier backend was unavailable"}},
		}

		Expect(IncompleteCauses(report)).To(BeEmpty())
	})

	It("names the unavailable backend when the provenance has none and the scan is incomplete for it", func() {
		report := &codesignal.Report{
			Scope:       codesignal.Scope{Revision: "abc1234"},
			Diagnostics: []codesignal.Diagnostic{{Kind: "project_backend_unavailable", Message: "no backend can run the policy"}},
		}

		Expect(IncompleteCauses(report)).To(Equal([]string{"project_backend_unavailable: no backend can run the policy"}))
	})

	It("names only the causes of the project coverage when it names some, and none of the other diagnostics that also make the scan incomplete", func() {
		report := &codesignal.Report{
			Scope: codesignal.Scope{Revision: "abc1234", Worktree: &codesignal.WorktreeScope{}},
			ProjectCoverage: &domain.Coverage{
				Phase: "go_model_build", Complete: false,
				Diagnostics: []domain.Diagnostic{{Code: "project_callgraph_build_failed", Message: "pkg/service/s.go:4:2: undefined: x"}},
			},
			Diagnostics: []codesignal.Diagnostic{
				{Kind: codesignal.DiagKindWorktreeSymlinkSkipped, Message: "a link was skipped"},
				{Kind: "project_backend_unavailable", Message: "a backend was unavailable"},
				{Kind: codesignal.DiagKindProjectPolicyAbsentOnDisk, Message: "the policy is absent"},
			},
		}

		Expect(IncompleteCauses(report)).To(Equal([]string{"project_callgraph_build_failed: pkg/service/s.go:4:2: undefined: x"}))
	})

	It("does not name a policy that is absent on disk when another policy was read in its place, and names the other reason that makes the scan incomplete", func() {
		report := &codesignal.Report{
			Scope: codesignal.Scope{Revision: "abc1234", Policy: &codesignal.PolicyScope{}},
			Diagnostics: []codesignal.Diagnostic{
				{Kind: codesignal.DiagKindProjectPolicyAbsentOnDisk, Message: "the policy HEAD selects is not on disk"},
				{Kind: "project_backend_unavailable", Message: "no backend can run the policy"},
			},
		}

		Expect(IncompleteCauses(report)).To(Equal([]string{"project_backend_unavailable: no backend can run the policy"}))
	})

	It("names a worktree_scan_incomplete that hides in-scope source and not one that says it hides none", func() {
		report := &codesignal.Report{
			Scope: codesignal.Scope{Revision: "abc1234", Worktree: &codesignal.WorktreeScope{}},
			Diagnostics: []codesignal.Diagnostic{
				{Kind: codesignal.DiagKindWorktreeScanIncomplete, Message: "a sparse checkout hides src", HidesInScope: codesignal.HidesInScopeYes},
				{Kind: codesignal.DiagKindWorktreeScanIncomplete, Message: "a skipped path outside the scope", HidesInScope: codesignal.HidesInScopeNo},
			},
		}

		Expect(IncompleteCauses(report)).To(Equal([]string{"worktree_scan_incomplete: a sparse checkout hides src"}))
	})
})
