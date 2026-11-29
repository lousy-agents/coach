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
})
