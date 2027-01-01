package latency_test

import (
	"flag"
	"fmt"
	"path/filepath"
	"slices"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var baseTree = flag.String("base", "", "the folder with the files of the commit before; mise run noshow-latency-compare sets it")

var _ = Describe("a call, compared with the commit before on the same machine", Ordered, ContinueOnFailure, Label("base-comparison"), func() {
	var (
		made                 repositories
		accepted             []acceptedSlowdown
		before, head, slowed = newSamples(), newSamples(), newSamples()
	)

	BeforeAll(func() {
		if *baseTree == "" {
			Skip("mise run noshow-latency-compare compares the calls")
		}
		var err error
		accepted, err = acceptedOnlyIn(".", filepath.Join(*baseTree, filepath.FromSlash(latencyPackage)))
		Expect(err).NotTo(HaveOccurred())
		made = newRepositories()
		beforeSampler, headSampler := samplerOf(*baseTree), samplerOf(filepath.Join("..", "..", ".."))
		turns := []func() error{
			func() error { return before.add(beforeSampler, made, GinkgoT().TempDir()) },
			func() error { return head.add(headSampler, made, GinkgoT().TempDir()) },
			func() error { return slowed.add(headSampler, made, GinkgoT().TempDir(), "-times-over=3") },
		}
		// The turns run forwards and then backwards, so that a machine that slows down or speeds up weighs on all alike.
		for range timedRuns / runsInARow {
			for _, turn := range turns {
				Expect(turn()).To(Succeed())
			}
			slices.Reverse(turns)
		}
		Expect(before.Taken).NotTo(BeEmpty(), "the commit before made none of the calls: %v", before.Failed)
	})

	DescribeTable("is not much slower", func(c timedCall) {
		Expect(head.Taken[c.name]).To(HaveLen(timedRuns), "%s fails on this commit: %s", c.name, head.Failed[c.name])
		if len(before.Taken[c.name]) == 0 {
			Skip("there is nothing to compare, since the commit before cannot make this call: " + before.Failed[c.name])
		}
		compared := comparison{c.name, before.Taken[c.name], head.Taken[c.name]}
		GinkgoWriter.Printf("%s: %s on the commit before\n", c.name, compared)

		if compared.isTooSlow(accepted) {
			inFile, err := readAcceptedSlowdowns(acceptedSlowdownsFile)
			Expect(err).NotTo(HaveOccurred())
			Fail(fmt.Sprintf("%s: %s on the commit before, and %.1f is the most.%s\n%s", c.name, compared, compared.mayTake(accepted), profileOf(c.name, c.on(made)), compared.whatToDo(inFile)))
		}
	}, entriesOf(budgetedCalls()))

	// The whole call counts three times, opening the folder included. More work in Run alone would show less and less as
	// Run gets faster, and would fail a change for being a good one.
	DescribeTable("is seen to be slower when it is made three times over", func(c timedCall) {
		thrice := comparison{c.name, head.Taken[c.name], slowed.Taken[c.name]}
		GinkgoWriter.Printf("%s, made three times over: %s when it is made once\n", c.name, thrice)

		Expect(thrice.isTooSlow(nil)).To(BeTrue(), "%s is not seen to be slower: %s when it is made once", c.name, thrice)
	}, entriesOf(budgetedCalls()))
})

func samplerOf(tree string) sampler {
	GinkgoHelper()
	tree, err := filepath.Abs(tree)
	Expect(err).NotTo(HaveOccurred())
	own, err := filepath.Abs(".")
	Expect(err).NotTo(HaveOccurred())
	built, note, err := buildSampler(tree, own, GinkgoT().TempDir())
	Expect(err).NotTo(HaveOccurred())
	if note != "" {
		GinkgoWriter.Println(note)
	}
	return built
}
