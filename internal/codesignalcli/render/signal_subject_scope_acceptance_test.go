package render

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/pkg/codesignal"
)

var _ = Describe("a signal's text block names its subject and shows source_scope only when it adds information (#1308)", func() {
	reportWith := func(appliedScope string, signal codesignal.Signal) *codesignal.Report {
		return &codesignal.Report{
			Scope:   codesignal.Scope{AppliedScope: appliedScope},
			Summary: codesignal.Summary{FilesAnalyzed: 1, ActiveSignals: 1},
			Signals: []codesignal.Signal{signal},
		}
	}

	When("the signal has a subject", func() {
		It("prints a subject line", func() {
			got := ReportText(reportWith("production", codesignal.Signal{
				Path: "a.go", SourceScope: "production", Subject: "Update",
			}))
			Expect(got).To(ContainSubstring("\nsubject: Update\n"))
		})

		It("prints the subject after path and before line", func() {
			got := ReportText(reportWith("production", codesignal.Signal{
				Path: "a.go", SourceScope: "production", Subject: "Update",
			}))
			Expect(got).To(MatchRegexp(`path: a\.go\nsubject: Update\nline: `))
		})

		It("renders a subject with control characters safely", func() {
			got := ReportText(reportWith("production", codesignal.Signal{
				Path: "a.go", SourceScope: "production", Subject: "x\x1b]0;pwn\a",
			}))
			Expect(got).NotTo(ContainSubstring("\x1b"))
			Expect(got).To(ContainSubstring("subject: "))
		})
	})

	When("the signal has no subject", func() {
		It("prints no subject line", func() {
			got := ReportText(reportWith("production", codesignal.Signal{Path: "a.go", SourceScope: "production"}))
			Expect(got).NotTo(ContainSubstring("subject:"))
		})
	})

	When("the signal's source scope equals the report's applied scope", func() {
		It("omits the source_scope line", func() {
			got := ReportText(reportWith("production", codesignal.Signal{Path: "a.go", SourceScope: "production"}))
			Expect(got).NotTo(ContainSubstring("source_scope:"))
		})
	})

	When("the signal's source scope is unknown", func() {
		It("omits the source_scope line", func() {
			got := ReportText(reportWith("all", codesignal.Signal{Path: "a.go", SourceScope: "unknown"}))
			Expect(got).NotTo(ContainSubstring("source_scope:"))
		})
	})

	When("the signal's source scope differs from the applied scope", func() {
		It("prints the source_scope line", func() {
			got := ReportText(reportWith("production", codesignal.Signal{Path: "a.go", SourceScope: "test_only"}))
			Expect(got).To(ContainSubstring("\nsource_scope: test_only\n"))
		})
	})
})
