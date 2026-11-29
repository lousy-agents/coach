package codesignal_test

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/pkg/codesignal"
	"github.com/lousy-agents/coach/pkg/semantics"
)

func tightCoupling(name string, row uint) semantics.Finding {
	return semantics.Finding{Kind: "tight_coupling", Name: name, Location: semantics.Location{StartRow: row, EndRow: row}}
}

func constructorFunc(name string, row uint) semantics.Finding {
	return semantics.Finding{Kind: "constructor_func", Name: name, Location: semantics.Location{StartRow: row, EndRow: row}}
}

func pointerReturn(name string, row uint) semantics.Finding {
	return semantics.Finding{Kind: "pointer_return", Name: name, Location: semantics.Location{StartRow: row, EndRow: row}}
}

var _ = Describe("Rule registry dispatch", func() {
	When("a tight_coupling finding is present", func() {
		It("always emits a coupling.tight_constructor_init signal", func() {
			finding := tightCoupling("NewThing", 3)
			report := build(codesignal.Options{}, codesignal.Input{Files: []codesignal.FileChange{{
				Path: "ctor.go", Status: "modified", Head: cleanResult("ctor.go", finding),
			}}})

			Expect(report.Signals).To(HaveLen(1))
			signal := report.Signals[0]
			Expect(signal.RuleID).To(Equal("coupling.tight_constructor_init"))
			Expect(signal.RuleVersion).To(Equal("2"))
			Expect(signal.Kind).To(Equal("tight_constructor_init"))
			Expect(signal.Category).To(Equal(codesignal.Category("coupling")))
			Expect(signal.Severity).To(Equal(codesignal.Severity("medium")))
			Expect(signal.Confidence).To(Equal(codesignal.Confidence("medium")))
			Expect(signal.WhyItMatters).NotTo(BeEmpty())
			Expect(signal.Recommendation).NotTo(BeEmpty())
			Expect(signal.Provenance).To(Equal(codesignal.Provenance{Producer: "semantics", FindingKind: "tight_coupling"}))
			Expect(signal.Subject).To(Equal(finding.Name))
			Expect(signal.Location).To(Equal(finding.Location))
		})
	})

	When("a file has two or more constructor_func findings", func() {
		It("emits one structure.constructor_density signal for the file, naming every function", func() {
			findings := []semantics.Finding{constructorFunc("NewA", 1), constructorFunc("NewB", 2), constructorFunc("NewC", 3)}
			report := build(codesignal.Options{}, codesignal.Input{Files: []codesignal.FileChange{{
				Path: "ctor.go", Status: "modified", Head: cleanResult("ctor.go", findings...),
			}}})

			Expect(report.Signals).To(HaveLen(1))
			signal := report.Signals[0]
			Expect(signal.RuleID).To(Equal("structure.constructor_density"))
			Expect(signal.Kind).To(Equal("constructor_density"))
			Expect(signal.Category).To(Equal(codesignal.Category("structure")))
			Expect(signal.Severity).To(Equal(codesignal.Severity("low")))
			Expect(signal.Confidence).To(Equal(codesignal.Confidence("medium")))
			Expect(signal.RuleVersion).To(Equal("2"))
			Expect(signal.Subject).To(BeEmpty(), "the finding is about the file")
			Expect(signal.Location).To(Equal(findings[0].Location))
			Expect(signal.RelatedLocations).To(HaveLen(3))
			Expect(signal.MachineEvidence).To(Equal(map[string]string{"count": "3", "threshold": "2"}))
			Expect(signal.WhyItMatters).NotTo(BeEmpty())
			Expect(signal.Recommendation).NotTo(BeEmpty())
			Expect(signal.Provenance.FindingKind).To(Equal("constructor_func"))
		})
	})

	When("a file has constructor_func and pointer_return findings that are different functions", func() {
		It("lists each rule's own functions, anchored at the first in the file whatever order they arrive in", func() {
			findings := []semantics.Finding{
				pointerReturn("GetC", 9), constructorFunc("NewB", 6), pointerReturn("GetA", 2), constructorFunc("NewA", 4), pointerReturn("GetB", 5),
			}
			report := build(codesignal.Options{}, codesignal.Input{Files: []codesignal.FileChange{{
				Path: "mixed.go", Status: "modified", Head: cleanResult("mixed.go", findings...),
			}}})

			byRule := map[string]codesignal.Signal{}
			for _, signal := range report.Signals {
				byRule[signal.RuleID] = signal
			}
			Expect(byRule).To(HaveLen(2))
			expectSites := func(ruleID string, rows ...uint) {
				signal := byRule[ruleID]
				var got []uint
				for _, site := range signal.RelatedLocations {
					got = append(got, site.Location.StartRow)
				}
				Expect(got).To(Equal(rows), ruleID)
				Expect(signal.Location.StartRow).To(Equal(rows[0]), ruleID)
			}
			expectSites("structure.constructor_density", 4, 6)
			expectSites("structure.pointer_return_density", 2, 5, 9)
		})
	})

	When("a file has exactly one constructor_func finding", func() {
		It("emits zero structure.constructor_density signals", func() {
			report := build(codesignal.Options{}, codesignal.Input{Files: []codesignal.FileChange{{
				Path: "ctor.go", Status: "modified", Head: cleanResult("ctor.go", constructorFunc("NewA", 1)),
			}}})
			Expect(report.Signals).To(BeEmpty())
		})
	})

	When("a file has two or more pointer_return findings", func() {
		It("emits one structure.pointer_return_density signal for the file", func() {
			findings := []semantics.Finding{pointerReturn("NewA", 1), pointerReturn("NewB", 2)}
			report := build(codesignal.Options{}, codesignal.Input{Files: []codesignal.FileChange{{
				Path: "ptr.go", Status: "modified", Head: cleanResult("ptr.go", findings...),
			}}})

			Expect(report.Signals).To(HaveLen(1))
			signal := report.Signals[0]
			Expect(signal.RuleID).To(Equal("structure.pointer_return_density"))
			Expect(signal.Kind).To(Equal("pointer_return_density"))
			Expect(signal.RuleVersion).To(Equal("2"))
			Expect(signal.Category).To(Equal(codesignal.Category("structure")))
			Expect(signal.Severity).To(Equal(codesignal.Severity("low")))
			Expect(signal.Confidence).To(Equal(codesignal.Confidence("medium")))
			Expect(signal.RelatedLocations).To(HaveLen(2))
			Expect(signal.Provenance.FindingKind).To(Equal("pointer_return"))
		})
	})

	When("a file has exactly one pointer_return finding", func() {
		It("emits zero structure.pointer_return_density signals", func() {
			report := build(codesignal.Options{}, codesignal.Input{Files: []codesignal.FileChange{{
				Path: "ptr.go", Status: "modified", Head: cleanResult("ptr.go", pointerReturn("NewA", 1)),
			}}})
			Expect(report.Signals).To(BeEmpty())
		})
	})

	When("an unrecognized finding kind is the only finding", func() {
		It("emits zero signals and zero diagnostics for that kind", func() {
			report := build(codesignal.Options{}, codesignal.Input{Files: []codesignal.FileChange{{
				Path: "x.go", Status: "modified", Head: cleanResult("x.go", semantics.Finding{Kind: "totally_unknown_kind", Name: "Mystery"}),
			}}})
			Expect(report.Signals).To(BeEmpty())
			Expect(report.Diagnostics).To(BeEmpty())
		})
	})

	When("the underlying finding reports a non-medium Confidence", func() {
		It("still hardcodes Confidence to medium for tight_coupling, constructor_density, and pointer_return_density", func() {
			const highConfidence = "high"
			tightCouplingHigh := semantics.Finding{Kind: "tight_coupling", Name: "NewThing", Confidence: highConfidence, Location: semantics.Location{StartRow: 1, EndRow: 1}}
			constructorFuncHighA := semantics.Finding{Kind: "constructor_func", Name: "NewA", Confidence: highConfidence, Location: semantics.Location{StartRow: 2, EndRow: 2}}
			constructorFuncHighB := semantics.Finding{Kind: "constructor_func", Name: "NewB", Confidence: highConfidence, Location: semantics.Location{StartRow: 3, EndRow: 3}}
			pointerReturnHighA := semantics.Finding{Kind: "pointer_return", Name: "NewC", Confidence: highConfidence, Location: semantics.Location{StartRow: 4, EndRow: 4}}
			pointerReturnHighB := semantics.Finding{Kind: "pointer_return", Name: "NewD", Confidence: highConfidence, Location: semantics.Location{StartRow: 5, EndRow: 5}}

			report := build(codesignal.Options{}, codesignal.Input{Files: []codesignal.FileChange{{
				Path: "multi.go", Status: "modified", Head: cleanResult("multi.go",
					tightCouplingHigh, constructorFuncHighA, constructorFuncHighB, pointerReturnHighA, pointerReturnHighB,
				),
			}}})

			Expect(report.Signals).To(HaveLen(3), "the coupling finding, and one density signal for each of the two density rules")
			for _, signal := range report.Signals {
				Expect(signal.Confidence).To(Equal(codesignal.Confidence("medium")), "RuleID=%s should always be medium confidence, got %s", signal.RuleID, signal.Confidence)
			}
		})
	})

	When("multiple rule kinds appear together in one file", func() {
		It("emits a signal per recognized finding, and one for the file per density rule that reaches its gate", func() {
			findings := []semantics.Finding{
				mutation("Update", 1),
				tightCoupling("NewThing", 2),
				constructorFunc("NewA", 3),
				constructorFunc("NewB", 4),
				pointerReturn("NewC", 5),
			}
			report := build(codesignal.Options{}, codesignal.Input{Files: []codesignal.FileChange{{
				Path: "multi.go", Status: "modified", Head: cleanResult("multi.go", findings...),
			}}})

			var kinds []string
			for _, signal := range report.Signals {
				kinds = append(kinds, signal.Kind)
			}
			Expect(kinds).To(ConsistOf(
				"hidden_input_mutation",
				"tight_constructor_init",
				"constructor_density",
			))
		})
	})
})
