package doctor_test

import (
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// orderedPair is two findings that differ in one sort key, where first comes first, and every key after it would put
// them the other way round.
type orderedPair struct{ first, second doctor.Finding }

func lateFinding() doctor.Finding {
	return doctor.Finding{
		RuleID: "doctor/z", ID: "doctor/z:z.md:9:9", Severity: doctor.SeverityInfo, Confidence: doctor.ConfidenceLow,
		Path: "z.md", Range: &doctor.Range{StartLine: 9, EndLine: 9, StartColumn: 9, EndColumn: 9},
	}
}

// pairDecidedBy returns two copies of lateFinding: first with decide applied, second with every later key moved
// earlier by later, so only the key decide changes can put first before second.
func pairDecidedBy(decide, later func(*doctor.Finding)) orderedPair {
	first, second := lateFinding(), lateFinding()
	decide(&first)
	later(&second)
	return orderedPair{first: first, second: second}
}

func earlierRange(f *doctor.Finding) {
	f.Range = &doctor.Range{StartLine: 1, EndLine: 1, StartColumn: 1, EndColumn: 1}
}

var _ = Describe("The order of findings (AC-2.6, OQ-19)", func() {
	DescribeTable("each sort key alone decides when the keys before it are equal",
		func(pair orderedPair) {
			Expect(doctor.CompareFindings(pair.first, pair.second)).To(BeNumerically("<", 0))
			Expect(doctor.CompareFindings(pair.second, pair.first)).To(BeNumerically(">", 0))
		},
		Entry("blocking first", pairDecidedBy(func(f *doctor.Finding) { f.Blocking = true }, func(f *doctor.Finding) {
			f.Severity, f.Confidence, f.Path, f.RuleID, f.ID = doctor.SeverityCritical, doctor.ConfidenceHigh, "a.md", "doctor/a", "a"
			earlierRange(f)
		})),
		Entry("then higher severity", pairDecidedBy(func(f *doctor.Finding) { f.Severity = doctor.SeverityLow }, func(f *doctor.Finding) {
			f.Confidence, f.Path, f.RuleID, f.ID = doctor.ConfidenceHigh, "a.md", "doctor/a", "a"
			earlierRange(f)
		})),
		Entry("then higher confidence", pairDecidedBy(func(f *doctor.Finding) { f.Confidence = doctor.ConfidenceMedium }, func(f *doctor.Finding) {
			f.Path, f.RuleID, f.ID = "a.md", "doctor/a", "a"
			earlierRange(f)
		})),
		Entry("then path, in UTF-8 byte order", pairDecidedBy(func(f *doctor.Finding) { f.Path = "B.md" }, func(f *doctor.Finding) {
			f.Path, f.RuleID, f.ID = "a.md", "doctor/a", "a"
			earlierRange(f)
		})),
		Entry("then a finding about the whole file before one inside it", pairDecidedBy(func(f *doctor.Finding) { f.Range = nil }, func(f *doctor.Finding) {
			f.RuleID, f.ID = "doctor/a", "a"
			earlierRange(f)
		})),
		Entry("then start line", pairDecidedBy(func(f *doctor.Finding) { f.Range.StartLine = 2 }, func(f *doctor.Finding) {
			f.Range.StartColumn, f.Range.EndLine, f.Range.EndColumn, f.RuleID, f.ID = 1, 1, 1, "doctor/a", "a"
		})),
		Entry("then start column", pairDecidedBy(func(f *doctor.Finding) { f.Range.StartColumn = 2 }, func(f *doctor.Finding) {
			f.Range.EndLine, f.Range.EndColumn, f.RuleID, f.ID = 1, 1, "doctor/a", "a"
		})),
		Entry("then end line", pairDecidedBy(func(f *doctor.Finding) { f.Range.EndLine = 2 }, func(f *doctor.Finding) {
			f.Range.EndColumn, f.RuleID, f.ID = 1, "doctor/a", "a"
		})),
		Entry("then end column", pairDecidedBy(func(f *doctor.Finding) { f.Range.EndColumn = 2 }, func(f *doctor.Finding) {
			f.RuleID, f.ID = "doctor/a", "a"
		})),
		Entry("then rule id", pairDecidedBy(func(f *doctor.Finding) { f.RuleID = "doctor/m" }, func(f *doctor.Finding) { f.ID = "a" })),
		Entry("then id", pairDecidedBy(func(f *doctor.Finding) { f.ID = "doctor/m" }, func(*doctor.Finding) {})),
	)

	DescribeTable("a run orders its findings by the first key in which they differ",
		func(tree fstest.MapFS, ids []string) {
			report := runOnce(doctor.Input{FS: tree})

			got := []string{}
			for _, finding := range report.Findings {
				got = append(got, finding.ID)
			}
			Expect(got).To(Equal(ids))
		},
		Entry("a blocking finding before a non-blocking one of the same severity at an earlier path",
			fstest.MapFS{"pkg/CLAUDE.md": file("@gone.md\n"), ".codex/config.toml": file("")},
			[]string{malformedImport + ":pkg/CLAUDE.md:1:1", "doctor/missing-agents-md:AGENTS.md:0:0"}),
		Entry("a high-severity finding before a medium one at an earlier path",
			fstest.MapFS{".claude/CLAUDE.md": file("@../docs\n"), "docs/a.txt": file(""), ".codex/config.toml": file("")},
			[]string{"doctor/missing-agents-md:AGENTS.md:0:0", unreadImport + ":.claude/CLAUDE.md:1:1"}),
		Entry("a high-confidence finding before a lower-confidence one at an earlier path",
			fstest.MapFS{".claude/CLAUDE.md": file("@logo.png\n"), ".claude/logo.png": file(""), "CLAUDE.md": file("@./docs\n"), "docs/a.txt": file("")},
			[]string{unreadImport + ":CLAUDE.md:1:1", unreadImport + ":.claude/CLAUDE.md:1:1"}),
		Entry("an earlier path before a later one with an earlier line",
			fstest.MapFS{"a/CLAUDE.md": file("\n@gone.md\n"), "b/CLAUDE.md": file("@gone.md\n")},
			[]string{malformedImport + ":a/CLAUDE.md:2:1", malformedImport + ":b/CLAUDE.md:1:1"}),
		Entry("line 2 before line 10, though its id sorts after",
			fstest.MapFS{"CLAUDE.md": file("\n@a.md\n\n\n\n\n\n\n\n@b.md\n")},
			[]string{malformedImport + ":CLAUDE.md:2:1", malformedImport + ":CLAUDE.md:10:1"}),
		Entry("column 4 before column 12 on one line, though its id sorts after",
			fstest.MapFS{"CLAUDE.md": file("   @./a.md @./b.md\n")},
			[]string{malformedImport + ":CLAUDE.md:1:4", malformedImport + ":CLAUDE.md:1:12"}),
	)
})
