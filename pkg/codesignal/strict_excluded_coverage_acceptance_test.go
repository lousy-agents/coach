package codesignal_test

import (
	"encoding/json"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/pkg/codesignal"
	"github.com/lousy-agents/coach/pkg/domain"
)

var _ = Describe("RequiredCoverageIncomplete for a bypass phase incomplete only for causes the strict flag does not fail on", func() {
	head := func(model, bypass string, exempt bool) *codesignal.Report {
		return &codesignal.Report{ProjectProvenance: &codesignal.ProjectProvenance{
			Head: codesignal.ProvenanceRevision{Coverage: codesignal.ProvenanceCoverage{
				Model: model, Bypass: bypass, Reachability: "incomplete", BypassStrictExempt: exempt,
			}},
		}}
	}

	DescribeTable("each clause of the exemption alone flips the decision",
		func(report *codesignal.Report, wantIncomplete, wantNoteLine bool) {
			Expect(codesignal.RequiredCoverageIncomplete(report)).To(Equal(wantIncomplete))
			Expect(codesignal.StrictFlagSkippedUnreadHandlers(report)).To(Equal(wantNoteLine))
		},
		Entry("a complete model, an incomplete bypass phase marked exempt: not incomplete, and the note line is due",
			head("complete", "incomplete", true), false, true),
		Entry("the same with no mark: incomplete",
			head("complete", "incomplete", false), true, false),
		Entry("the mark with an incomplete model: incomplete",
			head("incomplete", "incomplete", true), true, false),
		Entry("the mark on a complete bypass phase: complete, and no note line",
			head("complete", "complete", true), false, false),
		Entry("the mark on a bounded bypass phase: complete, and no note line",
			head("complete", "bounded", true), false, false),
	)

	It("keeps a worktree scan that could not read part of the tree incomplete, with no note line", func() {
		report := head("complete", "incomplete", true)
		report.Scope.Worktree = &codesignal.WorktreeScope{}
		report.Diagnostics = []codesignal.Diagnostic{{Kind: codesignal.DiagKindWorktreeScanIncomplete}}

		Expect(codesignal.RequiredCoverageIncomplete(report)).To(BeTrue())
		Expect(codesignal.StrictFlagSkippedUnreadHandlers(report)).To(BeFalse())
	})

	It("reads a nil report as neither", func() {
		Expect(codesignal.StrictFlagSkippedUnreadHandlers(nil)).To(BeFalse())
	})

	DescribeTable("the provenance carries bypass_strict_exempt only for an incomplete bypass phase",
		func(bypass domain.Coverage, wantMark bool) {
			report := build(codesignal.Options{ProjectEnabled: true, Baseline: true}, codesignal.Input{
				Language:               "typescript",
				Scope:                  codesignal.Scope{Revision: "HEAD_SHA"},
				HeadProjectScope:       ref(headProjectScope()),
				HeadModelCoverage:      ref(completeCoverage("model")),
				HeadBypassCoverage:     &bypass,
				HeadBypassStrictExempt: true,
				ProjectCoverage:        &domain.Coverage{Phase: "full", Complete: true},
			})

			_, present := extractHeadCoverage(report)["bypass_strict_exempt"]
			Expect(present).To(Equal(wantMark))
			if present {
				var mark bool
				Expect(json.Unmarshal(extractHeadCoverage(report)["bypass_strict_exempt"], &mark)).To(Succeed())
				Expect(mark).To(BeTrue())
			}
		},
		Entry("incomplete", incompleteCoverage("bypass"), true),
		Entry("complete", completeCoverage("bypass"), false),
	)
})
