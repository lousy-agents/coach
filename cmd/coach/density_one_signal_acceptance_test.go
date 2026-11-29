package main

import (
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/pkg/codesignal"
)

const (
	constructorDensityRuleID   = "structure.constructor_density"
	pointerReturnDensityRuleID = "structure.pointer_return_density"
)

func densityFile(constructors ...string) string {
	var b strings.Builder
	b.WriteString("package shapes\n\ntype A struct{ N int }\n\n")
	for _, constructor := range constructors {
		b.WriteString(constructor + "\n")
	}
	return b.String()
}

var (
	pointerConstructors = func(n int) string {
		names := []string{"NewA", "NewB", "NewC", "NewD", "NewE", "NewF", "NewG"}
		var lines []string
		for _, name := range names[:n] {
			lines = append(lines, "func "+name+"(n int) *A { return &A{N: n} }")
		}
		return densityFile(lines...)
	}
	valueConstructors = densityFile(
		"func NewA(n int) A { return A{N: n} }",
		"func NewB(n int) A { return A{N: n} }",
		"func NewC(n int) A { return A{N: n} }",
	)
	pointerReturners = densityFile(
		"func GetA(n int) *A { return &A{N: n} }",
		"func GetB(n int) *A { return &A{N: n} }",
		"func GetC(n int) *A { return &A{N: n} }",
	)
)

func densitySiteRows(signal codesignal.Signal) []uint {
	rows := []uint{}
	for _, site := range signal.RelatedLocations {
		rows = append(rows, site.Location.StartRow)
	}
	return rows
}

func densitySignals(report *codesignal.Report, ruleID string) []codesignal.Signal {
	var found []codesignal.Signal
	for _, signal := range signalsForPath(report, "shapes.go") {
		if signal.RuleID == ruleID {
			found = append(found, signal)
		}
	}
	return found
}

func baselineDensitySignals(source, ruleID string) []codesignal.Signal {
	repo := newTempGitRepo()
	commitFile(repo, "shapes.go", source)
	report, _ := runCoachCodesignalBaseline(repo)
	return densitySignals(report, ruleID)
}

var _ = Describe("a file-level density rule reports one finding for the file (#261)", func() {
	DescribeTable("five constructors that each return a pointer are one finding for each rule",
		func(ruleID string) {
			signals := baselineDensitySignals(pointerConstructors(5), ruleID)

			Expect(signals).To(HaveLen(1))
			Expect(signals[0].Evidence).NotTo(BeEmpty(), "a reader arrives expecting evidence on every signal")
			Expect(densitySiteRows(signals[0])).To(Equal([]uint{4, 5, 6, 7, 8}), "every matching function, as positions a reader can jump to")
			Expect(signals[0].Location.StartRow).To(Equal(uint(4)), "the finding is anchored at the first matching function")
		},
		Entry("constructor density", constructorDensityRuleID),
		Entry("pointer-return density", pointerReturnDensityRuleID),
	)

	DescribeTable("names the count and the threshold in machine_evidence, and in the text report",
		func(ruleID string) {
			signals := baselineDensitySignals(pointerConstructors(5), ruleID)
			six := baselineDensitySignals(pointerConstructors(6), ruleID)

			Expect(signals).To(HaveLen(1))
			Expect(signals[0].MachineEvidence).To(Equal(map[string]string{"count": "5", "threshold": "2"}))
			Expect(six[0].MachineEvidence).To(HaveKeyWithValue("count", "6"))
			Expect(six[0].Evidence).To(Equal(signals[0].Evidence), "the evidence names neither a site nor the count, so adding a function leaves the identity as it was")
			Expect(six[0].Fingerprint).To(Equal(signals[0].Fingerprint))
		},
		Entry("constructor density", constructorDensityRuleID),
		Entry("pointer-return density", pointerReturnDensityRuleID),
	)

	It("prints the count and the threshold, and a line for each function, in the text report", func() {
		repo := newTempGitRepo()
		commitFile(repo, "shapes.go", pointerConstructors(5))

		stdout, stderr, exitCode := runCoachCodesignalBaselineRaw(repo)

		Expect(exitCode).To(Equal(0), string(stderr))
		text := string(stdout)
		Expect(strings.Count(text, "rule_id: "+constructorDensityRuleID)).To(Equal(1))
		Expect(strings.Count(text, "rule_id: "+pointerReturnDensityRuleID)).To(Equal(1))
		Expect(text).To(ContainSubstring("machine_evidence.count: 5\n"))
		Expect(text).To(ContainSubstring("machine_evidence.threshold: 2\n"))
		Expect(strings.Count(text, "related: shapes.go:5\n")).To(Equal(2), "the first function, once under each rule")
	})

	It("is at the threshold with two functions, and below it with one", func() {
		Expect(baselineDensitySignals(pointerConstructors(2), constructorDensityRuleID)).To(HaveLen(1))
		Expect(baselineDensitySignals(pointerConstructors(1), constructorDensityRuleID)).To(BeEmpty())
		Expect(baselineDensitySignals(pointerConstructors(1), pointerReturnDensityRuleID)).To(BeEmpty())
	})

	It("reports each rule on its own count", func() {
		Expect(baselineDensitySignals(valueConstructors, constructorDensityRuleID)).To(HaveLen(1))
		Expect(baselineDensitySignals(valueConstructors, pointerReturnDensityRuleID)).To(BeEmpty())
		Expect(baselineDensitySignals(pointerReturners, pointerReturnDensityRuleID)).To(HaveLen(1))
		Expect(baselineDensitySignals(pointerReturners, constructorDensityRuleID)).To(BeEmpty())
	})

	Describe("in a diff", func() {
		densityDiff := func(base, head, ruleID string) []codesignal.Signal {
			repo := newTempGitRepo()
			baseSHA := commitFile(repo, "shapes.go", base)
			commitFile(repo, "shapes.go", head)
			report, _ := runCoachCodesignal(repo, baseSHA)
			return densitySignals(report, ruleID)
		}

		DescribeTable("a sixth constructor leaves one existing finding, which is changed",
			func(ruleID string) {
				signals := densityDiff(pointerConstructors(5), pointerConstructors(6), ruleID)

				Expect(signals).To(HaveLen(1), "an added site is not a resolved finding plus an introduced one, nor five existing ones")
				Expect(signals[0].Lifecycle).To(Equal(codesignal.Lifecycle("existing")))
				Expect(signals[0].Changed).To(BeTrue(), "the new function is in the diff, though the first is not")
			},
			Entry("constructor density", constructorDensityRuleID),
			Entry("pointer-return density", pointerReturnDensityRuleID),
		)

		It("leaves it unchanged when only another part of the file is edited", func() {
			head := pointerConstructors(5) + "\nvar unrelated = 1\n"

			signals := densityDiff(pointerConstructors(5), head, constructorDensityRuleID)

			Expect(signals).To(HaveLen(1))
			Expect(signals[0].Lifecycle).To(Equal(codesignal.Lifecycle("existing")))
			Expect(signals[0].Changed).To(BeFalse())
		})

		It("introduces the finding when a file reaches the threshold", func() {
			signals := densityDiff(pointerConstructors(1), pointerConstructors(2), constructorDensityRuleID)

			Expect(signals).To(HaveLen(1))
			Expect(signals[0].Lifecycle).To(Equal(codesignal.Lifecycle("introduced")))
		})

		It("resolves the finding when a file falls below the threshold", func() {
			signals := densityDiff(pointerConstructors(2), pointerConstructors(1), constructorDensityRuleID)

			Expect(signals).To(HaveLen(1))
			Expect(signals[0].Lifecycle).To(Equal(codesignal.Lifecycle("resolved")))
		})
	})
})
