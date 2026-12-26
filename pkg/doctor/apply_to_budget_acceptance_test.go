package doctor_test

import (
	"encoding/json"
	"fmt"
	"runtime"
	"slices"
	"strings"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// entryBytes is how many bytes fact costs in facts.apply_to: its compact JSON, as encoding/json writes it.
func entryBytes(fact doctor.PathPatterns) int64 {
	body, err := json.Marshal(fact)
	Expect(err).NotTo(HaveOccurred())
	return int64(len(body))
}

// threeInstructionFiles holds three instruction files whose applyTo entries cost the same number of bytes.
func threeInstructionFiles() fstest.MapFS {
	tree := fstest.MapFS{}
	for _, name := range []string{"a", "b", "c"} {
		tree[".github/instructions/"+name+".instructions.md"] = &fstest.MapFile{Data: []byte("---\napplyTo: \"<src>/**\"\n---\n")}
	}
	return tree
}

func fullFact(name string) doctor.PathPatterns {
	return doctor.PathPatterns{Path: ".github/instructions/" + name + ".instructions.md", Values: texts("<src>/**")}
}

func leftOutFact(name string) doctor.PathPatterns {
	return doctor.PathPatterns{Path: ".github/instructions/" + name + ".instructions.md", Values: []doctor.RepositoryText{}, LeftOut: true}
}

func applyToCut(path string, limit int64) doctor.Notice {
	return notice(doctor.NoticeLimitReached, path, true, doctor.NoticeDetail{Limit: "max_apply_to_bytes", Value: limit})
}

var _ = Describe("The run-wide bound on facts.apply_to (consensus panel round 11, Q22)", func() {
	It("defaults max_apply_to_bytes to 1 MiB and shows it in inputs.limits", func() {
		report := runOnce(doctor.Input{FS: treeOf("CLAUDE.md")})

		Expect(report.Inputs.Limits.MaxApplyToBytes).To(Equal(int64(1 << 20)))
	})

	It("refuses a negative max_apply_to_bytes as invalid input", func() {
		expectInvalidInput(doctor.Input{FS: treeOf("CLAUDE.md"), Limits: doctor.Limits{MaxApplyToBytes: -1}})
	})

	It("keeps every entry, and the run's completeness, when the total is exactly at the limit", func() {
		limit := 3 * entryBytes(fullFact("a"))

		report := runListing(doctor.Input{FS: threeInstructionFiles(), Limits: doctor.Limits{MaxApplyToBytes: limit}})

		Expect(report.Facts.ApplyTo).To(Equal([]doctor.PathPatterns{fullFact("a"), fullFact("b"), fullFact("c")}))
		Expect(report.IncompleteCauses).NotTo(ContainElement(HaveField("Code", doctor.NoticeLimitReached)))
	})

	It("leaves out the entry that would pass the limit and every one after it, with one limit-reached notice there", func() {
		limit := 2*entryBytes(fullFact("a")) - 1

		report := runListing(doctor.Input{FS: threeInstructionFiles(), Limits: doctor.Limits{MaxApplyToBytes: limit}})

		Expect(report.Facts.ApplyTo).To(Equal([]doctor.PathPatterns{fullFact("a"), leftOutFact("b"), leftOutFact("c")}))
		expectNotices(report,
			checkFailed(".github/instructions/a.instructions.md"),
			applyToCut(".github/instructions/b.instructions.md", limit), checkFailed(".github/instructions/b.instructions.md"),
			checkFailed(".github/instructions/c.instructions.md"))
		Expect(report.Complete).To(BeFalse())
	})

	It("charges entries in path order, which is not the order the walk meets them (review round 2, R2-L5)", func() {
		tree := fstest.MapFS{}
		for _, name := range []string{"a-c", "a/b"} {
			tree[".github/instructions/"+name+".instructions.md"] = &fstest.MapFile{Data: []byte("---\napplyTo: src\n---\n")}
		}
		first := doctor.PathPatterns{Path: ".github/instructions/a-c.instructions.md", Values: texts("src")}

		report := runListing(doctor.Input{FS: tree, Limits: doctor.Limits{MaxApplyToBytes: entryBytes(first)}})

		Expect(report.Facts.ApplyTo).To(Equal([]doctor.PathPatterns{first,
			{Path: ".github/instructions/a/b.instructions.md", Values: []doctor.RepositoryText{}, LeftOut: true}}))
	})

	It("leaves out an entry after the cut even when it would still fit (R2-L1)", func() {
		tree := threeInstructionFiles()
		tree[".github/instructions/b.instructions.md"] = &fstest.MapFile{Data: []byte("---\napplyTo: \"<src>/**/longer\"\n---\n")}
		limit := 2 * entryBytes(fullFact("a"))

		report := runListing(doctor.Input{FS: tree, Limits: doctor.Limits{MaxApplyToBytes: limit}})

		Expect(report.Facts.ApplyTo).To(Equal([]doctor.PathPatterns{fullFact("a"), leftOutFact("b"), leftOutFact("c")}))
	})

	It("counts no values left out in an entry it leaves out, however many the file gave past the 100th (R2-L1)", func() {
		content := "---\npaths: [" + strings.Repeat("x, ", 101) + "x]\n---\n"

		report := runListing(doctor.Input{FS: ruleTree(content), Limits: doctor.Limits{MaxRulePathsBytes: 1}})

		Expect(report.Facts.RulePaths).To(Equal([]doctor.PathPatterns{{Path: rulePath, Values: []doctor.RepositoryText{}, LeftOut: true}}))
	})

	It("bounds facts.rule_paths by max_rule_paths_bytes in the same way, apart from facts.apply_to", func() {
		tree := ruleTree("---\npaths: [" + strings.Repeat("x, ", 99) + "x]\n---\n")
		tree[".claude/rules/s.md"], tree[instructionPath] = file("---\npaths: y\n---\n"), file("---\napplyTo: src\n---\n")
		fact := doctor.PathPatterns{Path: rulePath, Values: texts(slices.Repeat([]string{"x"}, 100)...)}

		atLimit := runListing(doctor.Input{FS: tree, Limits: doctor.Limits{MaxRulePathsBytes: entryBytes(fact)}})
		overLimit := runListing(doctor.Input{FS: tree, Limits: doctor.Limits{MaxRulePathsBytes: entryBytes(fact) - 1}})

		Expect(atLimit.Facts.RulePaths[0]).To(Equal(fact))
		Expect(atLimit.Facts.RulePaths[1].LeftOut).To(BeTrue())
		Expect(overLimit.Facts.RulePaths[0]).To(Equal(doctor.PathPatterns{Path: rulePath, Values: []doctor.RepositoryText{}, LeftOut: true}))
		Expect(overLimit.Notices).To(ContainElement(notice(doctor.NoticeLimitReached, rulePath, true, doctor.NoticeDetail{Limit: "max_rule_paths_bytes", Value: entryBytes(fact) - 1})))
		Expect(overLimit.Facts.ApplyTo).To(Equal(patterns(instructionPath, "src")))
		Expect(runOnce(doctor.Input{FS: tree}).Inputs.Limits.MaxRulePathsBytes).To(Equal(int64(1 << 20)))
		expectInvalidInput(doctor.Input{FS: tree, Limits: doctor.Limits{MaxRulePathsBytes: -1}})
	})

	It("counts characters encoding/json escapes, such as <, & and a tab, at their escaped length", func() {
		tree := instructionTree("---\napplyTo: \"<a&b>\\t\\u2028\"\n---\n")
		fact := doctor.PathPatterns{Path: instructionPath, Values: texts("<a&b>\t\u2028")}

		atLimit := runListing(doctor.Input{FS: tree, Limits: doctor.Limits{MaxApplyToBytes: entryBytes(fact)}})
		overLimit := runListing(doctor.Input{FS: tree, Limits: doctor.Limits{MaxApplyToBytes: entryBytes(fact) - 1}})

		Expect(atLimit.Facts.ApplyTo).To(Equal([]doctor.PathPatterns{fact}))
		Expect(overLimit.Facts.ApplyTo[0].LeftOut).To(BeTrue())
	})

	When("one real file is reached by 4,000 links", func() {
		It("reads it once, yet writes its entry at each path until the limit cuts", func() {
			tree := fstest.MapFS{"shared/x.instructions.md": {Data: []byte("---\napplyTo: src\n---\n")}}
			for i := range 4000 {
				tree[fmt.Sprintf(".github/instructions/l%04d.instructions.md", i)] = link("../../shared/x.instructions.md")
			}
			recorded := &recordingFS{tree: tree}
			one := entryBytes(doctor.PathPatterns{Path: ".github/instructions/l0000.instructions.md", Values: texts("src")})

			report := runOnce(doctor.Input{FS: recorded, Limits: doctor.Limits{MaxApplyToBytes: 1000 * one}})

			Expect(recorded.opened()).To(Equal([]string{"shared/x.instructions.md"}))
			Expect(report.Facts.ApplyTo).To(HaveLen(4000))
			Expect(report.Facts.ApplyTo[999].LeftOut).To(BeFalse())
			Expect(report.Facts.ApplyTo[1000].LeftOut).To(BeTrue())
			Expect(report.Facts.ApplyTo[3999].LeftOut).To(BeTrue())
		})
	})
})

// allocatedBy returns the bytes run allocates.
func allocatedBy(run func()) uint64 {
	var before, after runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&before)
	run()
	runtime.ReadMemStats(&after)
	return after.TotalAlloc - before.TotalAlloc
}

var _ = Describe("The memory and time frontmatter costs (review round 1, H1, M3, M7)", Serial, func() {
	It("copies a long applyTo value cut, once for the file, however many links reach it (H1)", func() {
		tree := fstest.MapFS{"shared/x.instructions.md": {Data: []byte("---\napplyTo: \"" + strings.Repeat("\xff", 1<<20-32) + "\"\n---\n")}}
		for i := range 200 {
			tree[fmt.Sprintf(".github/instructions/l%03d.instructions.md", i)] = link("../../shared/x.instructions.md")
		}

		used := allocatedBy(func() { runOnce(doctor.Input{FS: tree}) })

		Expect(used).To(BeNumerically("<", 32<<20))
	})

	It("keeps nothing of a long flow list that VS Code does not read (M3)", func() {
		tree := fstest.MapFS{}
		list := "---\napplyTo: [" + strings.Repeat("a,", 1<<19-16) + "a]\n---\n"
		for i := range 20 {
			tree[fmt.Sprintf(".github/instructions/f%02d.instructions.md", i)] = &fstest.MapFile{Data: []byte(list)}
		}

		used := allocatedBy(func() { runOnce(doctor.Input{FS: tree}) })

		Expect(used).To(BeNumerically("<", 20*(6<<20)), "reading each 1 MiB file costs about twice its size; the values once cost 30 times it")
	})

	DescribeTable("looks at its context at least every longestCheckGap while parsing one 4 MiB agent file (M7)",
		func(frontmatter string) {
			tree := instructionTree(frontmatter)
			ctx := newGapContext()

			_, err := doctor.Run(ctx, doctor.Input{FS: tree, Limits: doctor.Limits{MaxFileBytes: 4 << 20}})

			Expect(err).NotTo(HaveOccurred())
			Expect(ctx.longestUntilNow()).To(BeNumerically("<", longestCheckGap))
		},
		Entry("a flow list of short items", "---\napplyTo: ["+strings.Repeat("a,", 1<<21-16)+"a]\n---\n"),
		Entry("a block list of short items", "---\napplyTo:\n"+strings.Repeat("- a\n", 1<<20-8)+"---\n"),
		Entry("a quoted value of escapes", "---\napplyTo: \""+strings.Repeat("\\n", 1<<21-16)+"\"\n---\n"),
		Entry("a quoted value of hex escapes (review round 2, R2-M1)", "---\napplyTo: \""+strings.Repeat("\\x41", 1<<20-8)+"\"\n---\n"),
		Entry("a single-quoted value of doubled quotes (R2-M1)", "---\napplyTo: '"+strings.Repeat("''", 1<<21-16)+"'\n---\n"),
		Entry("a plain value (R2-M1)", "---\napplyTo: "+strings.Repeat("a", 1<<22-32)+"\n---\n"),
		Entry("a plain value of digits, which is a number (R2-M1)", "---\napplyTo: "+strings.Repeat("1", 1<<22-32)+"\n---\n"),
		Entry("a flow list of one long plain item (R2-M1)", "---\napplyTo: ["+strings.Repeat("a", 1<<22-32)+"]\n---\n"),
		Entry("many keys the library does not read", "---\n"+keysOf(1<<18)+"applyTo: src\n---\n"),
	)
})

// keysOf returns n distinct "kN: v" lines.
func keysOf(n int) string {
	var b strings.Builder
	for i := range n {
		fmt.Fprintf(&b, "k%d: v\n", i)
	}
	return b.String()
}

// retainedBy returns how many more bytes of heap are live once run returns, with what it returned, and run and what it
// reads, still held.
func retainedBy(run func() any) uint64 {
	var before, after runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&before)
	kept := run()
	runtime.GC()
	runtime.ReadMemStats(&after)
	runtime.KeepAlive(kept)
	runtime.KeepAlive(run)
	return after.HeapAlloc - min(after.HeapAlloc, before.HeapAlloc)
}

// invalidValueFiles holds 40 instruction files whose applyTo is value, each with a name of its own.
func invalidValueFiles(value string) fstest.MapFS {
	tree := fstest.MapFS{}
	for i := range 40 {
		tree[fmt.Sprintf(".github/instructions/v%02d.instructions.md", i)] = &fstest.MapFile{Data: []byte("---\napplyTo: " + value + "\n---\n")}
	}
	return tree
}

var _ = Describe("The memory a long applyTo value costs, value by value (review round 2, R2-L2)", Serial, func() {
	DescribeTable("converts and copies no more of a long value than its cut copy needs",
		func(value string) {
			tree := invalidValueFiles(value)

			used := allocatedBy(func() { runOnce(doctor.Input{FS: tree}) })

			Expect(used).To(BeNumerically("<", 40*(9<<18)), "reading each 1 MiB file allocates about 1.6 MiB as its buffer grows toward the size its Stat gives (review round 5, R5-L3)")
		},
		Entry("a plain value of invalid UTF-8, converted only as far as the cut", strings.Repeat("\xff", 1<<20-32)),
		Entry("a quoted value of invalid UTF-8, decoded only as far as the cut", "\""+strings.Repeat("\xff", 1<<20-32)+"\""),
	)

	It("keeps each value's cut copy alone after the run, not the text it was cut from", func() {
		value := "[" + strings.Repeat(strings.Repeat("\xff", 1100)+", ", 99) + strings.Repeat("\xff", 1100) + "]"
		tree := invalidValueFiles(value)

		held := retainedBy(func() any { return runOnce(doctor.Input{FS: tree, Limits: doctor.Limits{MaxApplyToBytes: 64 << 20}}) })

		Expect(held).To(BeNumerically("<", 8<<20), "4,000 cut copies of 1,023 bytes; the uncut conversions would hold three times that")
	})
})
