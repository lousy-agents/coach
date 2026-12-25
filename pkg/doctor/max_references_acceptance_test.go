package doctor_test

import (
	"strings"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("max_references, the references one run checks (panel round 18, Q5)", func() {
	cutAt := func(path string, limit int64) doctor.Notice { return limitReached(path, "max_references", limit) }

	It("is 100,000 by default and stated in the report's limits", func() {
		Expect(runOnce(doctor.Input{FS: fstest.MapFS{}}).Inputs.Limits.MaxReferences).To(Equal(100_000))
	})

	It("refuses a negative limit", func() {
		expectInvalidInput(doctor.Input{FS: fstest.MapFS{}, Limits: doctor.Limits{MaxReferences: -1}})
	})

	DescribeTable("counts every reference of the run, file by file in path order, and stops with one notice at the file that passes it",
		func(limit int, want []string, notices ...doctor.Notice) {
			// Claude's import checks read CLAUDE.md and z/CLAUDE.md first, so a count in the order files are read would differ.
			tree := fstest.MapFS{
				"z/CLAUDE.md": file("[a](z1.md) [b](z2.md)\n"),
				"CLAUDE.md":   file("[a](https://x.y) [b](c1.md)\n"),
				"AGENTS.md":   file("---\nsee: a1.md\n---\n[a](a2.md)\n"),
			}

			report := runOnce(doctor.Input{FS: tree, Limits: doctor.Limits{MaxReferences: limit}})

			Expect(subjectsOf(report, brokenReference)).To(Equal(want))
			Expect(report.Notices).To(Equal(append([]doctor.Notice{checkFailed("AGENTS.md")}, notices...)))
		},
		Entry("at the count of them all", 6, []string{"a1.md", "a2.md", "c1.md", "z1.md", "z2.md"}),
		Entry("one fewer", 5, []string{"a1.md", "a2.md", "c1.md", "z1.md"}, cutAt("z/CLAUDE.md", 5)),
		Entry("at the end of a file, so the next one passes it", 4, []string{"a1.md", "a2.md", "c1.md"}, cutAt("z/CLAUDE.md", 4)),
		Entry("inside a file, with more files after it", 3, []string{"a1.md", "a2.md"}, cutAt("CLAUDE.md", 3)),
		Entry("in the first file", 1, []string{"a1.md"}, cutAt("AGENTS.md", 1)),
	)

	It("gives one notice, and reads no later file for the rule, when more instruction files follow", func() {
		tree := fstest.MapFS{"a/AGENTS.md": file("[a](a.md) [b](b.md)\n"), "b/AGENTS.md": file("[c](c.md)\n"), "c/AGENTS.md": file("[d](d.md)\n")}

		report := runOnce(doctor.Input{FS: tree, Limits: doctor.Limits{MaxReferences: 1}})

		Expect(subjectsOf(report, brokenReference)).To(Equal([]string{"a.md"}))
		Expect(report.Notices).To(Equal([]doctor.Notice{checkFailed("a/AGENTS.md"), checkFailed("b/AGENTS.md"), checkFailed("c/AGENTS.md"), cutAt("a/AGENTS.md", 1)}))
	})

	It("holds one reference of a file past the limit and no more", func() {
		tree := fstest.MapFS{"CLAUDE.md": file(strings.Repeat("[a](gone.md) ", 5_000))}

		_, held := doctor.RunHoldingReferences(doctor.Input{FS: tree, Limits: doctor.Limits{MaxReferences: 10}})

		Expect(held).To(Equal(11))
	})

	It("leaves the other checks as they are", func() {
		tree := fstest.MapFS{"CLAUDE.md": file("[a](a.md) [b](b.md)\n@gone.md\n")}

		report := runOnce(doctor.Input{FS: tree, Limits: doctor.Limits{MaxReferences: 1}})

		Expect(findingsOf(report, "doctor/malformed-claude-import")).To(HaveLen(1))
		Expect(report.Complete).To(BeFalse())
	})

	It("comes before the notice of findings cut in the same run", func() {
		tree := fstest.MapFS{"CLAUDE.md": file(strings.Repeat("[a](a.md)\n", 4))}

		report := runOnce(doctor.Input{FS: tree, Limits: doctor.Limits{MaxReferences: 3, MaxFindingsPerRule: 1}})

		Expect(report.Notices).To(Equal([]doctor.Notice{
			cutAt("CLAUDE.md", 3),
			notice(doctor.NoticeLimitReached, ".", true, doctor.NoticeDetail{Limit: "max_findings_per_rule", Value: 1, RuleID: brokenReference, Count: 2}),
		}))
	})

	DescribeTable("still says that the limit was passed when what the files read early hold is cut to it",
		func(tree fstest.MapFS, at string, want ...string) {
			report := runOnce(doctor.Input{FS: tree, Limits: doctor.Limits{MaxReferences: 2}})

			Expect(subjectsOf(report, brokenReference)).To(Equal(want))
			Expect(report.Notices).To(Equal([]doctor.Notice{cutAt(at, 2)}))
			Expect(report.Complete).To(BeFalse())
		},
		Entry("and a file ends exactly at it (review round 2, R2-M4)", fstest.MapFS{
			"a/CLAUDE.md": file("[a](1.md) [a](2.md)\n"), "b/CLAUDE.md": file("[a](3.md) [a](4.md) [a](5.md)\n"), "c/CLAUDE.md": file("[a](6.md) [a](7.md) [a](8.md)\n"),
		}, "b/CLAUDE.md", "1.md", "2.md"),
		Entry("and the first file by path is a link to the last by real path", fstest.MapFS{
			"a/CLAUDE.md": link("../z/m.md"), "z/m.md": file("[a](1.md) [a](2.md) [a](3.md)\n"), "b/CLAUDE.md": file("[a](4.md) [a](5.md) [a](6.md)\n"),
		}, "a/CLAUDE.md", "1.md"),
	)

	It("cuts what it holds in the order of the first path of each file, not of its last (review round 3, R3-L8)", func() {
		tree := fstest.MapFS{
			"x.md": file("[a](x1.md) [a](x2.md) [a](x3.md) [a](x4.md)\n"), "a/CLAUDE.md": link("../x.md"), "z/CLAUDE.md": link("../x.md"),
			"y.md": file("[a](y1.md) [a](y2.md) [a](y3.md) [a](y4.md)\n"), "b/CLAUDE.md": link("../y.md"), "c/CLAUDE.md": link("../y.md"),
		}

		report := runOnce(doctor.Input{FS: tree, Limits: doctor.Limits{MaxReferences: 3}})

		Expect(subjectsOf(report, brokenReference)).To(Equal([]string{"x1.md"}))
		Expect(report.Notices).To(Equal([]doctor.Notice{cutAt("a/CLAUDE.md", 3)}))
	})

	It("holds no more than about twice as many references as it allows, whatever the files a Claude import check reads first hold", func() {
		tree := fstest.MapFS{}
		for _, name := range strings.Split("abcdefghijklmnopqrstuvwxyz", "") {
			tree[name+"/CLAUDE.md"] = file(strings.Repeat("[a](gone.md)\n", 40))
		}

		report, held := doctor.RunHoldingReferences(doctor.Input{FS: tree, Limits: doctor.Limits{MaxReferences: 50}})

		Expect(held).To(BeNumerically("<=", 2*50+51))
		Expect(findingsOf(report, brokenReference)).To(HaveLen(50))
		Expect(report.Notices).To(Equal([]doctor.Notice{cutAt("b/CLAUDE.md", 50)}))
	})
})
