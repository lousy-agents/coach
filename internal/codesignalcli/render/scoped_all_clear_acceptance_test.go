package render

import (
	"fmt"
	"regexp"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/pkg/codesignal"
	"github.com/lousy-agents/coach/pkg/domain"
)

// The all-clear on the first screen says which route registrations the search entered and nothing wider (#1230).
var _ = Describe("the TypeScript layer-bypass all-clear names the route registrations it searched (#1230)", func() {
	reportOf := func(bypass string, total, searched int, mutate func(*codesignal.Report)) *codesignal.Report {
		counts := map[string]int{}
		if total != 0 {
			counts["route_registrations"] = total
		}
		if searched != 0 {
			counts["route_registrations_searched"] = searched
		}
		out := &codesignal.Report{
			Scope:           codesignal.Scope{Baseline: true, Revision: "abc1234"},
			ProjectCoverage: &domain.Coverage{Phase: "ts_sidecar_build", Complete: true, Counts: counts},
			ProjectProvenance: &codesignal.ProjectProvenance{
				Head: codesignal.ProvenanceRevision{Coverage: codesignal.ProvenanceCoverage{Bypass: bypass}},
			},
		}
		if mutate != nil {
			mutate(out)
		}
		return out
	}
	report := func(bypass string, searched int, mutate func(*codesignal.Report)) *codesignal.Report {
		return reportOf(bypass, searched, searched, mutate)
	}
	incomplete := func(codes ...string) func(*codesignal.Report) {
		return func(r *codesignal.Report) {
			r.ProjectCoverage.Complete = false
			for _, code := range codes {
				r.ProjectCoverage.Diagnostics = append(r.ProjectCoverage.Diagnostics, domain.Diagnostic{Code: code, Message: code})
			}
		}
	}
	line := func(r *codesignal.Report) string { return bypassBoundLine(r) }
	// everyAllClear is what a clean search says anywhere: the scoped sentence on the layer-bypass line and the verdict's own clause.
	everyAllClear := func(r *codesignal.Report) string { return bypassBoundLine(r) + "\n" + bypassVerdictClause(r) }
	anyAllClear := regexp.MustCompile(`no direct (layer )?bypass found`)

	DescribeTable("says how many registrations it is about, in the singular or the plural",
		func(searched int, want string) {
			Expect(line(report("complete", searched, nil))).To(ContainSubstring("; " + want))
		},
		Entry("one", 1, "no direct bypass found in the 1 route registration searched"),
		Entry("two", 2, "no direct bypass found in the 2 route registrations searched"),
		Entry("many", 17, "no direct bypass found in the 17 route registrations searched"),
	)

	DescribeTable("says nothing of being clear when it cannot say what it searched",
		func(r *codesignal.Report) {
			Expect(everyAllClear(r)).NotTo(MatchRegexp(anyAllClear.String()))
		},
		Entry("no registration was entered", report("complete", 0, nil)),
		Entry("a registration was met and none was searched", reportOf("complete", 1, 0, nil)),
		Entry("one registration of two was left unsearched", reportOf("complete", 2, 1, nil)),
		Entry("the sidecar sent no total, so the count cannot be checked against it", reportOf("complete", 0, 3, nil)),
		Entry("the search did not run", report("not_run", 3, nil)),
		Entry("the search was not asked for", report("not_requested", 3, nil)),
		Entry("a bypass was found", report("complete", 3, func(r *codesignal.Report) {
			r.ProjectChanges = []codesignal.ProjectChange{{RuleID: "architecture.layer_bypass"}}
		})),
		Entry("the project model was not built, so there are no counts to read", report("complete", 3, func(r *codesignal.Report) { r.ProjectCoverage = nil })),
		Entry("the rule was left without its input although the provenance says the search completed", report("complete", 3, incomplete("project_layer_bypass_required_layer_unmatched"))),
		Entry("the rule was left without its input, as when its required layer matches nothing", report("incomplete", 3, incomplete("project_layer_bypass_required_layer_unmatched"))),
		Entry("the rule was left without its input beside a cause that only cut it", report("incomplete", 3, incomplete("project_layer_bypass_required_layer_unmatched", domain.TSGapUnresolvedHandler))),
	)

	DescribeTable("says nothing of being clear while a handler or a call was left unsearched, whatever the counts say",
		func(mutate func(*codesignal.Report)) {
			Expect(everyAllClear(report("incomplete", 1, mutate))).NotTo(MatchRegexp(anyAllClear.String()))
		},
		Entry("a handler that the search did not enter", incomplete(domain.TSGapUnresolvedHandler)),
		Entry("a call through a dynamic import that was not followed", incomplete(domain.TSGapDynamicImport)),
	)

	It("says both all-clears when every registration was searched, so the pattern that finds neither elsewhere can find them", func() {
		clear := everyAllClear(report("complete", 2, nil))

		Expect(clear).To(ContainSubstring("no direct bypass found in the 2 route registrations searched"))
		Expect(clear).To(ContainSubstring("no direct layer bypass found"))
	})

	It("still says what it searched when the depth bound is the only limit, as it is by design", func() {
		Expect(line(report("bounded", 1, nil))).To(ContainSubstring("; no direct bypass found in the 1 route registration searched"))
	})

	DescribeTable("leaves the verdict without its all-clear whenever the scoped sentence is withheld for want of a searched registration",
		func(r *codesignal.Report) {
			Expect(bypassVerdictClause(r)).To(BeEmpty(), fmt.Sprintf("%+v", r.ProjectCoverage))
		},
		Entry("no registration was entered", report("complete", 0, nil)),
		Entry("a registration was met and none was searched", reportOf("complete", 1, 0, nil)),
		Entry("one registration of two was left unsearched", reportOf("complete", 2, 1, nil)),
		Entry("the sidecar sent no total, so the count cannot be checked against it", reportOf("complete", 0, 3, nil)),
		Entry("the project model was not built, so there are no counts to read", report("complete", 3, func(r *codesignal.Report) { r.ProjectCoverage = nil })),
		Entry("the rule was left without its input although the provenance says the search completed", report("complete", 3, incomplete("project_layer_bypass_required_layer_unmatched"))),
	)

	policyDiffers := func(r *codesignal.Report) {
		r.Scope.Policy = &codesignal.PolicyScope{MatchesHead: false, Cause: codesignal.PolicyCauseDiffersFromHead}
	}
	coveredNoMatch := func(r *codesignal.Report) {
		r.ProjectNextActions = []codesignal.ProjectNextAction{{Kind: "review_policy_coverage"}}
	}
	DescribeTable("every sentence that writes the verdict's all-clear asks the same gate",
		func(mutate func(*codesignal.Report)) {
			unsearched := ReportText(reportOf("complete", 2, 1, mutate))
			searched := ReportText(reportOf("complete", 2, 2, mutate))

			Expect(unsearched).NotTo(ContainSubstring("no direct layer bypass found"))
			Expect(searched).To(ContainSubstring("no direct layer bypass found"), "the path writes the all-clear once every registration is searched, so its absence above is the gate")
		},
		Entry("a plain verdict", func(*codesignal.Report) {}),
		Entry("a verdict qualified by a policy that differs from HEAD, which takes the sentence of its own", policyDiffers),
		Entry("a covered scan that matched nothing", coveredNoMatch),
		Entry("a covered scan qualified by a policy that differs from HEAD", func(r *codesignal.Report) { coveredNoMatch(r); policyDiffers(r) }),
		Entry("a covered scan with paths that were not analyzed", func(r *codesignal.Report) {
			coveredNoMatch(r)
			r.Summary.FilesUnanalyzed = 2
		}),
	)

	It("leaves the verdict its all-clear when every registration was searched", func() {
		Expect(bypassVerdictClause(report("complete", 2, nil))).To(Equal("no direct layer bypass found (calls through helper functions are not searched)"))
	})

	It("does not widen the verdict, which stays the unscoped claim and needs the search to have run to its end", func() {
		r := report("incomplete", 3, incomplete(domain.TSGapUnresolvedHandler))

		Expect(bypassVerdictClause(r)).To(BeEmpty(), fmt.Sprintf("%+v", r.ProjectCoverage))
	})
})
