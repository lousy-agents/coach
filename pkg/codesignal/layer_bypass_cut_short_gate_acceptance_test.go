package codesignal_test

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/pkg/codesignal"
	"github.com/lousy-agents/coach/pkg/domain"
)

// A bypass search cut short by its budget or deadline reports the incomplete bypass value, and that value is what
// --fail-on-incomplete-coverage keys on (#1136). A bounded search is a different value, which must not fail the gate.
var _ = Describe("a TypeScript bypass search cut short by its budget keeps the incomplete value, which fails the required-coverage gate (#1136)", func() {
	It("judges the head incomplete, so the gate exits 3", func() {
		report := &codesignal.Report{
			SchemaVersion:     "2",
			ProjectProvenance: provenanceWithCoverage("complete", "incomplete"),
			ProjectCoverage:   &domain.Coverage{Complete: false},
		}

		Expect(codesignal.RequiredCoverageIncomplete(report)).To(BeTrue())
	})
})
