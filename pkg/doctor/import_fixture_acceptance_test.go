package doctor_test

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Claude Code imports in a repository where most @ signs are something else (consensus panel round 22)", func() {
	var said labels
	var checkout string

	BeforeEach(func() {
		isolateHome()
		tree, read := treeLabelledFor(harborside, importLinePattern)
		said = read
		checkout = newScriptedRepo().commit(tree).checkout(false, "first", "harborside")
	})

	DescribeTable("blocks on exactly the imports labelled broken, and gives a notice for each one that may load a file outside the repository alone",
		func(crlf bool, run func(dir string) doctor.Report) {
			tree, _ := treeLabelledFor(harborside, importLinePattern)
			checkout = newScriptedRepo().commit(tree).checkout(crlf, "second", "harborside")

			report := run(checkout)

			Expect(blockingImports(report)).To(ConsistOf(said.broken))
			Expect(subjectsOf(report, externalImport)).To(ConsistOf(harborsideOutside))
			Expect(quietImports(report)).To(ConsistOf(harborsideMaybe))
			Expect(report.Findings).To(HaveLen(len(said.broken) + len(harborsideOutside) + len(harborsideMaybe)))
			Expect(loadedImports(report)).To(ContainElements(said.fine[fineLoaded]))
			Expect(report.Notices).To(HaveLen(len(harborsideOutside)))
			Expect(report.IncompleteCauses).To(Equal([]doctor.IncompleteCause{{Code: doctor.NoticeImportOutsideRoot, Count: len(harborsideOutside)}}))
		},
		Entry("through osfs", false, func(dir string) doctor.Report { return runOnce(doctor.Input{FS: osfsAt(dir)}) }),
		Entry("through fstest.MapFS", false, func(dir string) doctor.Report { return runOnce(doctor.Input{FS: copyCheckout(dir, refuseUnlisted)}) }),
		Entry("with CRLF line ends", true, func(dir string) doctor.Report { return runOnce(doctor.Input{FS: osfsAt(dir)}) }),
	)

	It("holds a label on every line with an @, and at least one import for each reason", func() {
		Expect(said.unlabelled).To(BeEmpty())
		Expect(said.broken).NotTo(BeEmpty())
		for _, why := range append([]string{fineLoaded, fineEscaped, fineEmail, fineQuoted, fineNotLoaded}, naiveImportAlarms...) {
			Expect(said.fine).To(HaveKey(why))
		}
		Expect(said.fine).To(HaveLen(len(naiveImportAlarms) + 5))
	})

	It("would give a checker that only asks whether the path exists a false alarm for each reason", func() {
		flagged := naiveImportChecker(checkout, "CLAUDE.md")

		for _, why := range naiveImportAlarms {
			Expect(flagged).To(ContainElement(BeElementOf(said.fine[why])), why)
		}
	})
})

// quietImports returns the target of each finding of report that says a missing file may be no file at all.
func quietImports(report doctor.Report) []string {
	targets := []string{}
	for _, finding := range findingsOf(report, malformedImport) {
		if verdictOf(finding) == mayBeAnother {
			targets = append(targets, finding.Subject.Text)
		}
	}
	return targets
}

// loadedImports places each import of report that loads its file, by its line.
func loadedImports(report doctor.Report) []placedReference {
	placed := []placedReference{}
	for _, edge := range report.Facts.Edges {
		if edge.Status == doctor.EdgeOK {
			placed = append(placed, placedReference{path: edge.From, line: edge.Range.StartLine})
		}
	}
	return placed
}

// blockingImports places each blocking finding of report.
func blockingImports(report doctor.Report) []placedReference {
	placed := []placedReference{}
	for _, finding := range report.Findings {
		if finding.Blocking {
			placed = append(placed, placedReference{path: finding.Path, line: finding.Range.StartLine, target: finding.Subject.Text})
		}
	}
	return placed
}

var naiveImport = regexp.MustCompile(`(?:^|\s)@(\S+)`)

// naiveImportChecker reports each line of name, a file in dir, with an @ after white space and no file by the name that
// follows it.
func naiveImportChecker(dir, name string) []placedReference {
	data, err := os.ReadFile(filepath.Join(dir, name))
	Expect(err).NotTo(HaveOccurred())
	flagged := []placedReference{}
	for i, line := range strings.Split(string(data), "\n") {
		if slices.ContainsFunc(naiveImport.FindAllStringSubmatch(line, -1), func(found []string) bool {
			_, err := os.Stat(filepath.Join(dir, found[1]))
			return err != nil
		}) {
			flagged = append(flagged, placedReference{path: name, line: i + 1})
		}
	}
	return flagged
}
