package latency_test

import (
	"encoding/json"
	"flag"
	"os"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var (
	sampledRepositories = flag.String("repositories", "", "the folder of the made repositories that a sampler reads")
	timesOver           = flag.Int("times-over", 1, "how many times the sampler makes each call for one time that it takes")
	samplesTo           = flag.String("samples-to", "", "the file for the times that a sampler takes; the comparison with the commit before sets it")
)

var _ = Describe("a sampler", Label(sampling), func() {
	It("times every budgeted call, and says why this build cannot make one", func() {
		if *samplesTo == "" {
			Skip("mise run noshow-latency-compare runs the sampler")
		}
		taken := newSamples()
		for _, c := range budgetedCalls() {
			times, err := timedOver(runsInARow, *timesOver, c.on(repositories(*sampledRepositories)))
			if err != nil {
				taken.Failed[c.name] = err.Error()
				continue
			}
			taken.Taken[c.name] = times
		}
		text, err := json.Marshal(taken)
		Expect(err).NotTo(HaveOccurred())
		Expect(os.WriteFile(*samplesTo, text, 0o644)).To(Succeed())
	})
})

var _ = Describe("building a sampler against another commit", func() {
	module := func(noshow, theirs string) string {
		tree := GinkgoT().TempDir()
		folder := filepath.Join(tree, "pkg", "noshow", "latency")
		Expect(os.MkdirAll(filepath.Dir(folder), 0o755)).To(Succeed())
		Expect(os.WriteFile(filepath.Join(tree, "go.mod"), []byte("module example.com/m\n\ngo 1.24\n"), 0o644)).To(Succeed())
		Expect(os.WriteFile(filepath.Join(tree, "pkg", "noshow", "noshow.go"), []byte(noshow), 0o644)).To(Succeed())
		if theirs != "" {
			Expect(os.Mkdir(folder, 0o755)).To(Succeed())
			Expect(os.WriteFile(filepath.Join(folder, "theirs_test.go"), []byte(theirs), 0o644)).To(Succeed())
		}
		return tree
	}
	const (
		withNew    = "package noshow\n\nfunc New() {}\n"
		withoutNew = "package noshow\n\nfunc Old() {}\n"
		usesNew    = "package latency_test\n\nimport \"example.com/m/pkg/noshow\"\n\nvar _ = noshow.New\n"
		usesOld    = "package latency_test\n\nimport \"example.com/m/pkg/noshow\"\n\nvar _ = noshow.Old\n"
	)
	own := func() string {
		dir := GinkgoT().TempDir()
		Expect(os.WriteFile(filepath.Join(dir, "own_test.go"), []byte(usesNew), 0o644)).To(Succeed())
		return dir
	}

	DescribeTable("takes this commit's checks where they build", func(theirs string) {
		built, note, err := buildSampler(module(withNew, theirs), own(), GinkgoT().TempDir())

		Expect(err).NotTo(HaveOccurred())
		Expect(note).To(BeEmpty())
		Expect(string(built)).To(BeARegularFile())
	},
		Entry("when that commit has none yet", ""),
		Entry("when that commit's own differ, even if they would not build", usesOld),
	)

	It("takes that commit's own checks where only they build, and says so", func() {
		built, note, err := buildSampler(module(withoutNew, usesOld), own(), GinkgoT().TempDir())

		Expect(err).NotTo(HaveOccurred())
		Expect(note).To(ContainSubstring("undefined: noshow.New"))
		Expect(string(built)).To(BeARegularFile())
	})

	It("fails when neither builds, since nothing would be compared", func() {
		_, _, err := buildSampler(module(withoutNew, usesNew), own(), GinkgoT().TempDir())

		Expect(err).To(MatchError(ContainSubstring("undefined: noshow.New")))
	})
})
