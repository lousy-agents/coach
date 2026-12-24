package doctor_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Custom rules' findings (AC-7.1)", func() {
	When("custom rules return findings in a tree the built-in rules also find something in", func() {
		It("puts them in the same report, in the documented order with the built-in findings (AC-2.6)", func() {
			critical := customFinding("z.md")
			critical.Severity, critical.Blocking = doctor.SeverityCritical, true
			low := customFinding("a.md")
			low.Severity = doctor.SeverityLow
			rules := []doctor.Rule{
				fakeRule{id: "acme/low", findings: []doctor.Finding{low}},
				fakeRule{id: "acme/critical", findings: []doctor.Finding{critical}},
			}

			report := runOnce(doctor.Input{FS: claudeTree("@./missing.md\n", nil), Rules: rules})

			Expect(ruleIDsOf(report)).To(Equal([]string{"acme/critical", malformedImport, "acme/low"}))
			Expect(report.Complete).To(BeTrue())
		})
	})

	When("a custom rule leaves rule_id, id and fingerprint empty", func() {
		It("fills rule_id with the rule's id, and id and fingerprint as for a built-in finding (AC-2.4, OQ-34)", func() {
			report := runOnce(doctor.Input{FS: fstest.MapFS{"a.md": file("")}, Rules: []doctor.Rule{
				fakeRule{id: "acme/check", findings: []doctor.Finding{customFinding("a.md")}},
			}})

			Expect(report.Findings).To(HaveLen(1))
			Expect(report.Findings[0].RuleID).To(Equal("acme/check"))
			Expect(report.Findings[0].ID).To(Equal("acme/check:a.md:1:1"))
			Expect(report.Findings[0].Fingerprint).To(MatchRegexp(fingerprintPattern.String()))
		})
	})

	When("a custom rule sets its own id and fingerprint, or its own rule_id", func() {
		It("replaces id and fingerprint with the library's and keeps a rule_id that is the rule's own", func() {
			set := customFinding("a.md")
			set.RuleID, set.ID, set.Fingerprint = "acme/check", "mine", "mine"
			plain := customFinding("a.md")

			first := runOnce(doctor.Input{FS: fstest.MapFS{"a.md": file("")}, Rules: []doctor.Rule{fakeRule{id: "acme/check", findings: []doctor.Finding{set}}}})
			second := runOnce(doctor.Input{FS: fstest.MapFS{"a.md": file("")}, Rules: []doctor.Rule{fakeRule{id: "acme/check", findings: []doctor.Finding{plain}}}})

			Expect(first.Findings).To(Equal(second.Findings))
		})
	})

	When("one custom finding's path holds \":\" and another's position matches what follows it (consensus panel round 16, Q11)", func() {
		It("gives them different ids, since an id with no range ends in :0:0", func() {
			wholeFile := customFinding("a:1:2")
			wholeFile.Range = nil
			placed := customFinding("a")
			placed.Range = &doctor.Range{StartLine: 1, EndLine: 1, StartColumn: 2, EndColumn: 3}

			report := runOnce(doctor.Input{FS: fstest.MapFS{}, Rules: []doctor.Rule{fakeRule{id: "acme/check", findings: []doctor.Finding{wholeFile, placed}}}})

			Expect(report.Findings).To(HaveLen(2))
			Expect([]string{report.Findings[0].ID, report.Findings[1].ID}).To(ConsistOf("acme/check:a:1:2:0:0", "acme/check:a:1:2"))
		})
	})

	When("a custom rule returns two equal findings in one file", func() {
		It("gives them different fingerprints, as two imports of one missing file get (AC-2.4)", func() {
			report := runOnce(doctor.Input{FS: fstest.MapFS{"a.md": file("")}, Rules: []doctor.Rule{
				fakeRule{id: "acme/check", findings: []doctor.Finding{customFinding("a.md"), customFinding("a.md")}},
			}})

			Expect(report.Findings).To(HaveLen(2))
			Expect(report.Findings[0].Fingerprint).NotTo(Equal(report.Findings[1].Fingerprint))
		})
	})

	When("one of two findings that share rule, path, subject and evidence changes only its priority (review round 2, R2-M1)", func() {
		DescribeTable("keeps the other's fingerprint, so a baseline by fingerprint still follows the same finding",
			func(change func(*doctor.Finding)) {
				lineFive, lineTen := findingOnLine(5), findingOnLine(10)
				before := fingerprintsByLine(runOnce(doctor.Input{FS: fstest.MapFS{}, Rules: []doctor.Rule{fakeRule{id: "acme/zz", findings: []doctor.Finding{lineFive, lineTen}}}}))
				change(&lineTen)

				after := fingerprintsByLine(runOnce(doctor.Input{FS: fstest.MapFS{}, Rules: []doctor.Rule{fakeRule{id: "acme/zz", findings: []doctor.Finding{lineFive, lineTen}}}}))

				Expect(after[5]).To(Equal(before[5]))
				Expect(after[10]).To(Equal(before[10]))
			},
			Entry("a higher severity", func(f *doctor.Finding) { f.Severity = doctor.SeverityHigh }),
			Entry("blocking", func(f *doctor.Finding) { f.Blocking = true }),
			Entry("a higher confidence", func(f *doctor.Finding) { f.Confidence = doctor.ConfidenceHigh }),
		)

		It("numbers equal findings by location, so the order the rule returned them in does not change the report (consensus panel round 17, Q2)", func() {
			forward := runOnce(doctor.Input{FS: fstest.MapFS{}, Rules: []doctor.Rule{fakeRule{id: "acme/zz", findings: []doctor.Finding{findingOnLine(5), findingOnLine(10)}}}})
			reversed := runOnce(doctor.Input{FS: fstest.MapFS{}, Rules: []doctor.Rule{fakeRule{id: "acme/zz", findings: []doctor.Finding{findingOnLine(10), findingOnLine(5)}}}})

			Expect(reportJSON(reversed)).To(Equal(reportJSON(forward)))
		})

		It("numbers a finding with no range before one with a range in the same file", func() {
			wholeFile := findingOnLine(1)
			wholeFile.Range = nil
			placed := findingOnLine(5)
			placed.Evidence = doctor.RepositoryText{}

			alone := runOnce(doctor.Input{FS: fstest.MapFS{}, Rules: []doctor.Rule{fakeRule{id: "acme/zz", findings: []doctor.Finding{wholeFile}}}})
			forward := runOnce(doctor.Input{FS: fstest.MapFS{}, Rules: []doctor.Rule{fakeRule{id: "acme/zz", findings: []doctor.Finding{wholeFile, placed}}}})
			reversed := runOnce(doctor.Input{FS: fstest.MapFS{}, Rules: []doctor.Rule{fakeRule{id: "acme/zz", findings: []doctor.Finding{placed, wholeFile}}}})

			Expect(reportJSON(reversed)).To(Equal(reportJSON(forward)))
			Expect(fingerprintOfWholeFile(forward)).To(Equal(fingerprintOfWholeFile(alone)))
		})

		DescribeTable("numbers equal findings on one line by start column, then end line and end column, so the order the rule returned them in does not change the report",
			func(first, second doctor.Range) {
				left, right := findingOnLine(5), findingOnLine(5)
				left.Range, right.Range = &first, &second

				forward := runOnce(doctor.Input{FS: fstest.MapFS{}, Rules: []doctor.Rule{fakeRule{id: "acme/zz", findings: []doctor.Finding{left, right}}}})
				reversed := runOnce(doctor.Input{FS: fstest.MapFS{}, Rules: []doctor.Rule{fakeRule{id: "acme/zz", findings: []doctor.Finding{right, left}}}})

				Expect(reportJSON(reversed)).To(Equal(reportJSON(forward)))
			},
			Entry("different start columns", doctor.Range{StartLine: 5, EndLine: 5, StartColumn: 1, EndColumn: 3}, doctor.Range{StartLine: 5, EndLine: 5, StartColumn: 10, EndColumn: 12}),
			Entry("one start, different end lines", doctor.Range{StartLine: 5, EndLine: 6, StartColumn: 1, EndColumn: 3}, doctor.Range{StartLine: 5, EndLine: 7, StartColumn: 1, EndColumn: 3}),
			Entry("one start and end line, different end columns", doctor.Range{StartLine: 5, EndLine: 5, StartColumn: 1, EndColumn: 3}, doctor.Range{StartLine: 5, EndLine: 5, StartColumn: 1, EndColumn: 9}),
		)

		It("numbers equal findings at one location in the order the rule returned them", func() {
			first, second := findingOnLine(5), findingOnLine(5)
			first.Problem, second.Problem = "first", "second"
			forward := runOnce(doctor.Input{FS: fstest.MapFS{}, Rules: []doctor.Rule{fakeRule{id: "acme/zz", findings: []doctor.Finding{first, second}}}})
			reversed := runOnce(doctor.Input{FS: fstest.MapFS{}, Rules: []doctor.Rule{fakeRule{id: "acme/zz", findings: []doctor.Finding{second, first}}}})

			Expect(fingerprintsByProblem(reversed)["second"]).To(Equal(fingerprintsByProblem(forward)["first"]))
			Expect(fingerprintsByProblem(reversed)["first"]).To(Equal(fingerprintsByProblem(forward)["second"]))
		})

		It("gives a kept finding the fingerprint it would have had with no max_findings_per_rule cut", func() {
			findings := []doctor.Finding{findingOnLine(5), findingOnLine(10), findingOnLine(15)}
			findings[0].Severity = doctor.SeverityInfo
			uncut := fingerprintsByLine(runOnce(doctor.Input{FS: fstest.MapFS{}, Rules: []doctor.Rule{fakeRule{id: "acme/zz", findings: findings}}}))

			cut := fingerprintsByLine(runOnce(doctor.Input{FS: fstest.MapFS{}, Limits: doctor.Limits{MaxFindingsPerRule: 2}, Rules: []doctor.Rule{fakeRule{id: "acme/zz", findings: findings}}}))

			Expect(cut).To(Equal(map[int]string{10: uncut[10], 15: uncut[15]}))
		})
	})

	When("a custom finding's subject or evidence copies repository text", func() {
		It("cuts it to 1,024 bytes and replaces invalid UTF-8, as for a built-in finding (DR-15, AC-2.7)", func() {
			finding := customFinding("a.md")
			finding.Subject = doctor.RepositoryText{Text: strings.Repeat("s", 2000)}
			finding.Evidence = doctor.RepositoryText{Text: "bad \xff byte"}

			report := runOnce(doctor.Input{FS: fstest.MapFS{"a.md": file("")}, Rules: []doctor.Rule{fakeRule{id: "acme/check", findings: []doctor.Finding{finding}}}})

			Expect(report.Findings[0].Subject).To(Equal(doctor.RepositoryText{Text: strings.Repeat("s", 1024), Truncated: true}))
			Expect(report.Findings[0].Evidence).To(Equal(doctor.RepositoryText{Text: "bad \uFFFD byte"}))
		})

		It("keeps truncated set when the rule already cut the text itself", func() {
			finding := customFinding("a.md")
			finding.Subject = doctor.RepositoryText{Text: "cut", Truncated: true}

			report := runOnce(doctor.Input{FS: fstest.MapFS{"a.md": file("")}, Rules: []doctor.Rule{fakeRule{id: "acme/check", findings: []doctor.Finding{finding}}}})

			Expect(report.Findings[0].Subject).To(Equal(doctor.RepositoryText{Text: "cut", Truncated: true}))
		})
	})

	When("a custom rule changes a finding it returned after the rule has returned it", func() {
		It("keeps the report as the rule returned it, since the report owns its own copy", func() {
			finding := customFinding("a.md")
			finding.RelatedLocations = []doctor.Location{{Path: "b.md", Range: &doctor.Range{StartLine: 2, EndLine: 2}}}
			rule := fakeRule{id: "acme/check", findings: []doctor.Finding{finding}}

			report := runOnce(doctor.Input{FS: fstest.MapFS{"a.md": file("")}, Rules: []doctor.Rule{rule}})
			finding.Range.StartLine = 9
			finding.RelatedLocations[0].Range.StartLine = 9
			finding.RelatedLocations[0].Path = "changed.md"

			Expect(report.Findings[0].Range.StartLine).To(Equal(1))
			Expect(report.Findings[0].RelatedLocations).To(Equal([]doctor.Location{{Path: "b.md", Range: &doctor.Range{StartLine: 2, EndLine: 2}}}))
		})
	})

	When("the same input with custom rules is run twice", func() {
		It("returns byte-identical reports (DR-3)", func() {
			in := doctor.Input{FS: claudeTree("@./missing.md\n", nil), Rules: []doctor.Rule{
				fakeRule{id: "acme/check", findings: []doctor.Finding{customFinding("CLAUDE.md"), customFinding("a.md")}},
			}}

			Expect(reportJSON(runOnce(in))).To(Equal(reportJSON(runOnce(in))))
		})
	})
})

var _ = Describe("What a custom rule is given (AC-7.1, AC-7.3)", func() {
	When("the built-in checks have run", func() {
		It("gives each rule the run's facts, every admitted file listed whether or not the caller asked for the list", func() {
			var seen doctor.Facts
			report := runOnce(doctor.Input{
				FS:    claudeTree("@docs/a.md\n", fstest.MapFS{"docs/a.md": file(""), "src/main.go": file("")}),
				Rules: []doctor.Rule{factsRecorder("acme/check", &seen)},
			})

			Expect(seen.AgentFiles).To(Equal([]string{"CLAUDE.md"}))
			Expect(seen.Files).To(Equal([]string{"CLAUDE.md", "docs/a.md", "src/main.go"}))
			Expect(seen.FileCount).To(Equal(3))
			Expect(seen.Edges).To(Equal(report.Facts.Edges))
			Expect(seen.Edges).To(HaveLen(1))
			Expect(report.Facts.Files).To(BeNil())
		})
	})

	When("a rule changes the facts it was given", func() {
		It("changes neither the report's facts nor what the next rule is given", func() {
			tree := claudeTree("@docs/a.md\n", fstest.MapFS{
				"docs/a.md": file(""),
				".github/instructions/go.instructions.md": file("---\napplyTo: \"**/*.go\"\n---\n"),
			})
			vandal := fakeRule{id: "acme/vandal", check: func(_ context.Context, in doctor.RuleInput) ([]doctor.Finding, error) {
				in.Facts.AgentFiles[0] = "changed"
				in.Facts.Files[0] = "changed"
				in.Facts.Edges[0].From = "changed"
				in.Facts.ApplyTo[0].Values[0].Text = "changed"
				return nil, nil
			}}
			var seen doctor.Facts
			untouched := runOnce(doctor.Input{FS: tree, ListFiles: true})

			report := runOnce(doctor.Input{FS: tree, ListFiles: true, Rules: []doctor.Rule{vandal, factsRecorder("acme/check", &seen)}})

			Expect(seen).To(Equal(untouched.Facts))
			Expect(report.Facts).To(Equal(untouched.Facts))
		})
	})
})

func ruleIDsOf(report doctor.Report) []string {
	ids := []string{}
	for _, finding := range report.Findings {
		ids = append(ids, finding.RuleID)
	}
	return ids
}

// containsCanary reports whether the report's JSON holds the canary anywhere.
func containsCanary(report doctor.Report) bool {
	body, err := json.Marshal(report)
	Expect(err).NotTo(HaveOccurred())
	return strings.Contains(string(body), canary)
}

// findingOnLine is a low-severity, low-confidence custom finding in CLAUDE.md on line, whose rule, path, subject and
// evidence are the same whatever the line.
func findingOnLine(line int) doctor.Finding {
	finding := customFinding("CLAUDE.md")
	finding.Severity, finding.Confidence = doctor.SeverityLow, doctor.ConfidenceLow
	finding.Range = &doctor.Range{StartLine: line, EndLine: line, StartColumn: 1, EndColumn: 3}
	return finding
}

// fingerprintOfWholeFile is the fingerprint of the report's one finding with no range.
func fingerprintOfWholeFile(report doctor.Report) string {
	for _, finding := range report.Findings {
		if finding.Range == nil {
			return finding.Fingerprint
		}
	}
	Fail("the report has no finding without a range")
	return ""
}

// fingerprintsByProblem maps each finding's problem to its fingerprint.
func fingerprintsByProblem(report doctor.Report) map[string]string {
	byProblem := map[string]string{}
	for _, finding := range report.Findings {
		byProblem[finding.Problem] = finding.Fingerprint
	}
	return byProblem
}

// fingerprintsByLine maps each finding's start line to its fingerprint.
func fingerprintsByLine(report doctor.Report) map[int]string {
	byLine := map[int]string{}
	for _, finding := range report.Findings {
		byLine[finding.Range.StartLine] = finding.Fingerprint
	}
	return byLine
}
