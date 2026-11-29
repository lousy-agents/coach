package main

import (
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/pkg/codesignal"
)

const (
	goThreeFieldWrites = `package config

type Config struct {
	Name    string
	Retries int
	Verbose bool
}

func Reset(c *Config) {
	c.Name = ""
	c.Retries = 0
	c.Verbose = false
}
`
	goOneFieldWrite = `package config

type Config struct {
	Name    string
	Retries int
	Verbose bool
}

func Reset(c *Config) {
	c.Name = ""
}
`
	goTwoReceivers = `package config

type A struct{}
type B struct{}
type X struct{ N int }

func (a *A) Apply(x *X) {
	x.N = 1
}

func (b *B) Apply(x *X) {
	x.N = 2
}
`
	goTwoParameters = `package config

func Both(items []int, tags map[string]string) {
	items[0] = 1
	tags["k"] = "v"
}
`
	tsOneFunctionTwoWrites = `export function reset(row: Row) {
  row.seen = true;
  row.count = 0;
}
`
	tsTwoAnonymousCallbacks = `export function markBoth(rows: Row[], more: Row[]) {
  rows.forEach((row) => {
    row.seen = true;
  });
  more.forEach((row) => {
    row.seen = true;
  });
}
`
)

func hiddenInputSignals(report *codesignal.Report, path string) []codesignal.Signal {
	var found []codesignal.Signal
	for _, signal := range signalsForPath(report, path) {
		if signal.RuleID == hiddenInputMutationRuleID {
			found = append(found, signal)
		}
	}
	return found
}

func baselineHiddenInputSignals(path, source string) []codesignal.Signal {
	repo := newTempGitRepo()
	commitFile(repo, path, source)
	report, _ := runCoachCodesignalBaseline(repo)
	return hiddenInputSignals(report, path)
}

func siteRows(signal codesignal.Signal) []uint {
	rows := []uint{}
	for _, site := range signal.RelatedLocations {
		rows = append(rows, site.Location.StartRow)
	}
	return rows
}

var _ = Describe("state.hidden_input_mutation reports one finding for each function and parameter it writes through", func() {
	It("reports one finding for a function that writes three fields through one parameter, naming every write", func() {
		signals := baselineHiddenInputSignals("config.go", goThreeFieldWrites)

		Expect(signals).To(HaveLen(1))
		Expect(signals[0].Subject).To(Equal("Reset:c"))
		Expect(siteRows(signals[0])).To(Equal([]uint{9, 10, 11}), "the three writes, as positions a reader can jump to")
		Expect(signals[0].Location.StartRow).To(Equal(uint(9)), "the finding is anchored at the first write")
		for _, site := range signals[0].RelatedLocations {
			Expect(site.Path).To(Equal("config.go"))
		}
	})

	It("reports one finding for each of two same-named methods on different receivers", func() {
		signals := baselineHiddenInputSignals("config.go", goTwoReceivers)

		Expect(signals).To(HaveLen(2), "both methods are named Apply, and each is its own declaration")
		Expect(signals[0].Subject).To(Equal("Apply:x"))
		Expect(signals[1].Subject).To(Equal("Apply:x"))
		Expect(signals[0].Location).NotTo(Equal(signals[1].Location))
		Expect(signals[0].Fingerprint).NotTo(Equal(signals[1].Fingerprint))
	})

	It("reports one finding for each parameter a function writes through", func() {
		signals := baselineHiddenInputSignals("config.go", goTwoParameters)

		var subjects []string
		for _, signal := range signals {
			subjects = append(subjects, signal.Subject)
		}
		Expect(subjects).To(ConsistOf("Both:items", "Both:tags"))
	})

	It("reports one finding for a TypeScript function that writes two fields of one parameter", func() {
		signals := baselineHiddenInputSignals("reset.ts", tsOneFunctionTwoWrites)

		Expect(signals).To(HaveLen(1))
		Expect(siteRows(signals[0])).To(Equal([]uint{1, 2}))
	})

	It("reports one finding for each of two anonymous callbacks that share a name", func() {
		signals := baselineHiddenInputSignals("mark.ts", tsTwoAnonymousCallbacks)

		Expect(signals).To(HaveLen(2), "both callbacks are named markBoth/<func lit> with the parameter row")
		Expect(signals[0].Subject).To(Equal(signals[1].Subject))
		Expect(signals[0].Location).NotTo(Equal(signals[1].Location))
	})

	It("prints one finding in the text report, with a line for each write", func() {
		repo := newTempGitRepo()
		commitFile(repo, "config.go", goThreeFieldWrites)

		stdout, stderr, exitCode := runCoachCodesignalBaselineRaw(repo)

		Expect(exitCode).To(Equal(0), string(stderr))
		text := string(stdout)
		Expect(strings.Count(text, "rule_id: "+hiddenInputMutationRuleID)).To(Equal(1))
		Expect(text).To(ContainSubstring("evidence: writes through parameter c\n"))
		for _, line := range []string{"related: config.go:10", "related: config.go:11", "related: config.go:12"} {
			Expect(text).To(ContainSubstring(line + "\n"))
		}
	})

	Describe("in a diff", func() {
		diffHiddenInputSignals := func(base, head string) []codesignal.Signal {
			repo := newTempGitRepo()
			baseSHA := commitFile(repo, "config.go", base)
			commitFile(repo, "config.go", head)
			report, _ := runCoachCodesignal(repo, baseSHA)
			return hiddenInputSignals(report, "config.go")
		}

		It("keeps a flagged function existing, and marks it changed, when a second field write is added", func() {
			signals := diffHiddenInputSignals(goOneFieldWrite, goThreeFieldWrites)

			Expect(signals).To(HaveLen(1), "an added write is not a resolved finding plus an introduced one")
			Expect(signals[0].Lifecycle).To(Equal(codesignal.Lifecycle("existing")))
			Expect(signals[0].Changed).To(BeTrue(), "the new writes are in the diff, though the first write is not")
		})

		It("keeps the finding existing and unchanged when only another function in the file is edited", func() {
			head := goThreeFieldWrites + "\nfunc Other() int { return 1 }\n"
			signals := diffHiddenInputSignals(goThreeFieldWrites, head)

			Expect(signals).To(HaveLen(1))
			Expect(signals[0].Lifecycle).To(Equal(codesignal.Lifecycle("existing")))
			Expect(signals[0].Changed).To(BeFalse())
		})
	})
})
