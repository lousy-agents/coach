package latency_test

import (
	"flag"
	"fmt"
	"runtime"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var (
	timeCalls = flag.Bool("wall-time", false, "time each call against its budget; mise run doctor-latency sets it")
	profiles  = flag.String("profiles", "", "the folder for a CPU profile of each call that is too slow")
)

const (
	wallTime = "wall-time"
	// enforced is on the wall-time specs that a slowed build must fail.
	enforced = "enforced"
)

// heldToBudget has the name of each call whose time this process held to its budget.
var heldToBudget = map[string]bool{}

// triedSlowedBuild is set by the check that a slowed build fails. That check runs this suite again, with a narrower filter.
var triedSlowedBuild bool

var _ = ReportAfterSuite("every call that has a budget was timed", func(report Report) {
	chosen := report.SuiteConfig
	if !*timeCalls || len(chosen.FocusStrings)+len(chosen.SkipStrings) > 0 {
		return
	}
	Expect(notTimed(budgetedCalls(), heldToBudget)).To(BeEmpty(), "nothing held these to their budgets")
	if chosen.LabelFilter == wallTime {
		Expect(triedSlowedBuild).To(BeTrue(), "nothing showed that a slowed build fails")
	}
})

func reportTimes(name, against string, call func() error) sample {
	GinkgoHelper()
	taken, err := timed(timedRuns, call)
	Expect(err).NotTo(HaveOccurred())
	GinkgoWriter.Printf("%s: %s; %s\n", name, taken, against)
	return taken
}

// timedAgainstBudget gives the times of 20 more runs when the first 20 miss a budget that has a second set.
func timedAgainstBudget(name string, allowed budget, call func() error) sample {
	GinkgoHelper()
	taken := reportTimes(name, allowed.String(), call)
	if taken.isWithin(allowed.limit()) || !allowed.secondSet {
		return taken
	}
	GinkgoWriter.Printf("That p95 is over the limit of %s, so 20 more runs decide.\n", allowed.limit())
	return reportTimes(name+", once more", allowed.String(), call)
}

func failOver(name string, allowed budget, taken sample, profile string) {
	GinkgoHelper()
	Fail(fmt.Sprintf("%s: %s, and its p95 may be %s at most.%s", name, taken, allowed.limit(), profile))
}

// Nothing is timed in the other test jobs: there the tests run under the race detector and beside packages that keep the
// processors busy.
var _ = Describe("how long a call takes", Ordered, ContinueOnFailure, Label(wallTime), func() {
	var made repositories

	BeforeAll(func() {
		if !*timeCalls {
			Skip("mise run doctor-latency times the calls")
		}
		GinkgoWriter.Printf("%d processors, GOMAXPROCS %d\n", runtime.NumCPU(), runtime.GOMAXPROCS(0))
		made = newRepositories()
	})

	keepsItsBudget := func(c timedCall) {
		call := c.on(made)
		heldToBudget[c.name] = true
		if taken := timedAgainstBudget(c.name, c.allowed, call); !taken.isWithin(c.allowed.limit()) {
			failOver(c.name, c.allowed, taken, profileOf(c.name, call))
		}
	}
	DescribeTable("keeps the budget of a check of one file before an edit", Label(enforced), keepsItsBudget, entriesOf(pendingEdits()))
	DescribeTable("keeps the budget of a check of one file after an edit", Label(enforced), keepsItsBudget, entriesOf(changedFiles()))
	DescribeTable("keeps the budget of a full scan of up to 5,000 entries", Label(enforced), keepsItsBudget, entriesOf(fullScans()))
	DescribeTable("stays below the ceiling of a budget that it misses (#1509)", Label(enforced), keepsItsBudget, entriesOf([]timedCall{largeFullScan()}))

	It("is no longer for the second of two runs in a row on the same Input", func() {
		memory, err := madeRepository(mediumRepository).inMemory()
		Expect(err).NotTo(HaveOccurred())
		firsts, seconds := timedPairs(call(fullScan).timedOn(memory))
		GinkgoWriter.Printf("the first of two runs: %s\nthe second: %s\n", firsts, seconds)

		Expect(seconds.percentile(50)).To(BeNumerically("<=", firsts.percentile(50)*3/2))
	})
})

func entriesOf(calls []timedCall) []TableEntry {
	var entries []TableEntry
	for _, c := range calls {
		entries = append(entries, Entry(c.name, c))
	}
	return entries
}
