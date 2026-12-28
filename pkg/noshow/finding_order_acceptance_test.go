package noshow_test

import (
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/noshow"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// orderedPair is two findings that differ in one sort key, where first comes first, and every key after it would put
// them the other way round.
type orderedPair struct{ first, second noshow.Finding }

func lateFinding() noshow.Finding {
	return noshow.Finding{
		RuleID: "noshow/z", ID: "noshow/z:z.md:9:9", Severity: noshow.SeverityInfo, Confidence: noshow.ConfidenceLow,
		Path: "z.md", Range: &noshow.Range{StartLine: 9, EndLine: 9, StartColumn: 9, EndColumn: 9},
	}
}

// pairDecidedBy returns two copies of lateFinding: first with decide applied, second with every later key moved
// earlier by later, so only the key decide changes can put first before second.
func pairDecidedBy(decide, later func(*noshow.Finding)) orderedPair {
	first, second := lateFinding(), lateFinding()
	decide(&first)
	later(&second)
	return orderedPair{first: first, second: second}
}

func earlierRange(f *noshow.Finding) {
	f.Range = &noshow.Range{StartLine: 1, EndLine: 1, StartColumn: 1, EndColumn: 1}
}

var _ = Describe("The order of findings (AC-2.6, OQ-19)", func() {
	DescribeTable("each sort key alone decides when the keys before it are equal",
		func(pair orderedPair) {
			Expect(noshow.CompareFindings(pair.first, pair.second)).To(BeNumerically("<", 0))
			Expect(noshow.CompareFindings(pair.second, pair.first)).To(BeNumerically(">", 0))
		},
		Entry("blocking first", pairDecidedBy(func(f *noshow.Finding) { f.Blocking = true }, func(f *noshow.Finding) {
			f.Severity, f.Confidence, f.Path, f.RuleID, f.ID = noshow.SeverityCritical, noshow.ConfidenceHigh, "a.md", "noshow/a", "a"
			earlierRange(f)
		})),
		Entry("then higher severity", pairDecidedBy(func(f *noshow.Finding) { f.Severity = noshow.SeverityLow }, func(f *noshow.Finding) {
			f.Confidence, f.Path, f.RuleID, f.ID = noshow.ConfidenceHigh, "a.md", "noshow/a", "a"
			earlierRange(f)
		})),
		Entry("then higher confidence", pairDecidedBy(func(f *noshow.Finding) { f.Confidence = noshow.ConfidenceMedium }, func(f *noshow.Finding) {
			f.Path, f.RuleID, f.ID = "a.md", "noshow/a", "a"
			earlierRange(f)
		})),
		Entry("then path, in UTF-8 byte order", pairDecidedBy(func(f *noshow.Finding) { f.Path = "B.md" }, func(f *noshow.Finding) {
			f.Path, f.RuleID, f.ID = "a.md", "noshow/a", "a"
			earlierRange(f)
		})),
		Entry("then a finding about the whole file before one inside it", pairDecidedBy(func(f *noshow.Finding) { f.Range = nil }, func(f *noshow.Finding) {
			f.RuleID, f.ID = "noshow/a", "a"
			earlierRange(f)
		})),
		Entry("then start line", pairDecidedBy(func(f *noshow.Finding) { f.Range.StartLine = 2 }, func(f *noshow.Finding) {
			f.Range.StartColumn, f.Range.EndLine, f.Range.EndColumn, f.RuleID, f.ID = 1, 1, 1, "noshow/a", "a"
		})),
		Entry("then start column", pairDecidedBy(func(f *noshow.Finding) { f.Range.StartColumn = 2 }, func(f *noshow.Finding) {
			f.Range.EndLine, f.Range.EndColumn, f.RuleID, f.ID = 1, 1, "noshow/a", "a"
		})),
		Entry("then end line", pairDecidedBy(func(f *noshow.Finding) { f.Range.EndLine = 2 }, func(f *noshow.Finding) {
			f.Range.EndColumn, f.RuleID, f.ID = 1, "noshow/a", "a"
		})),
		Entry("then end column", pairDecidedBy(func(f *noshow.Finding) { f.Range.EndColumn = 2 }, func(f *noshow.Finding) {
			f.RuleID, f.ID = "noshow/a", "a"
		})),
		Entry("then rule id", pairDecidedBy(func(f *noshow.Finding) { f.RuleID = "noshow/m" }, func(f *noshow.Finding) { f.ID = "a" })),
		Entry("then id", pairDecidedBy(func(f *noshow.Finding) { f.ID = "noshow/m" }, func(*noshow.Finding) {})),
	)

	DescribeTable("a run orders its findings by the first key in which they differ",
		func(tree fstest.MapFS, ids []string) {
			report := runOnce(noshow.Input{FS: tree})

			got := []string{}
			for _, finding := range report.Findings {
				got = append(got, finding.ID)
			}
			Expect(got).To(Equal(ids))
		},
		Entry("a blocking finding before a non-blocking one of the same severity at an earlier path",
			fstest.MapFS{"pkg/CLAUDE.md": file("@gone.md\n"), ".codex/config.toml": file("")},
			[]string{malformedImport + ":pkg/CLAUDE.md:1:1", "noshow/missing-agents-md:AGENTS.md:0:0"}),
		Entry("a high-severity finding before a medium one at an earlier path",
			fstest.MapFS{".claude/CLAUDE.md": file("@../docs\n"), "docs/a.txt": file(""), ".codex/config.toml": file("")},
			[]string{"noshow/missing-agents-md:AGENTS.md:0:0", unreadImport + ":.claude/CLAUDE.md:1:1"}),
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
