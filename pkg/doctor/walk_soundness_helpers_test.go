package doctor_test

import (
	"context"
	"encoding/json"
	"io/fs"
	"math"
	"slices"
	"strings"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// unlimited lets the reference walk every path a copy could take.
var unlimited = doctor.Limits{MaxDepth: math.MaxInt32, MaxEntries: math.MaxInt32, MaxLinkCopies: math.MaxInt32}

// soundTree is a tree the soundness specs run: the FS the library reads and the tree the reference reads.
type soundTree struct {
	fsys fs.FS
	ref  referenceTree
}

func plainSoundTree(tree fstest.MapFS) soundTree {
	return soundTree{fsys: tree, ref: newReferenceTree(tree)}
}

func brokenSoundTree(tree fstest.MapFS, seed uint64) soundTree {
	broken := withBrokenListings(tree, seed)
	ref := newReferenceTree(tree)
	ref.unreadable = broken.unreadable
	return soundTree{fsys: broken, ref: ref}
}

// expectSound runs tree through the library with limits and checks what the loud rule promises against a reference
// that follows a link only where an agent file lies on a path the copy could take (consensus panel Q18, rule 12):
// the library admits no agent file the reference does not, misses none unless it reports a cut, and never calls the
// run complete while it misses one; and no link it judged quiet leads to a deciding entry. Extra cycle notices and
// cuts from links it follows without need are allowed; it reports whether the run's cuts and cycles differ from
// those of a reference with the same limits, so a spec can count such runs.
func expectSound(tree soundTree, limits doctor.Limits) bool {
	report, quiet, err := doctor.RunHearingQuiet(context.Background(), doctor.Input{FS: tree.fsys, ListFiles: true, Limits: limits})
	Expect(err).NotTo(HaveOccurred())
	want := runReferenceOn(tree.ref, unlimited, true)

	Expect(want.agent).To(ContainElements(report.Facts.AgentFiles), "an agent file the reference does not admit")
	if !hasLimitReached(report) {
		Expect(report.Facts.AgentFiles).To(Equal(want.agent), "agent files with no cut")
	}
	if report.Complete {
		Expect(report.Facts.AgentFiles).To(ContainElements(want.agent), "complete, missing an agent file")
	}
	brute := newReferenceRun(tree.ref, appliedLimits(report), true)
	brute.walk(".", 0)
	for _, link := range quiet {
		Expect(brute.loudBelow(link.Path, link.Target)).To(BeFalse(), "a link judged quiet at %s", link.Path)
	}
	same := runReferenceOn(tree.ref, appliedLimits(report), true)
	return !slices.Equal(followLines(noticeLines(report.Notices)), followLines(same.notices))
}

func hasLimitReached(report doctor.Report) bool {
	return slices.ContainsFunc(report.Notices, func(n doctor.Notice) bool { return n.Code == doctor.NoticeLimitReached })
}

func appliedLimits(report doctor.Report) doctor.Limits {
	return doctor.Limits{
		MaxDepth: report.Inputs.Limits.MaxDepth, MaxEntries: report.Inputs.Limits.MaxEntries,
		MaxLinkCopies: report.Inputs.Limits.MaxLinkCopies,
	}
}

// expectNothingNested checks a tree with nothing a copy could report: the run is complete and no notice lies inside a
// copy through a link.
func expectNothingNested(tree fstest.MapFS) {
	report := runListing(doctor.Input{FS: tree})
	ref := newReferenceTree(tree)

	Expect(report.Complete).To(BeTrue())
	for _, n := range report.Notices {
		Expect(insideCopy(ref, n.Path)).To(BeFalse(), "a notice inside a copy at %s", n.Path)
	}
}

func insideCopy(ref referenceTree, at string) bool {
	parts := strings.Split(at, "/")
	for i := 1; i < len(parts); i++ {
		if _, isLink := ref.links[strings.Join(parts[:i], "/")]; isLink {
			return true
		}
	}
	return false
}

// expectSameReportEverywhere runs tree as a MapFS, with shuffled listings and from disk through osfs, and checks the
// reports marshal to the same bytes.
func expectSameReportEverywhere(tree fstest.MapFS, seed uint64, limits doctor.Limits) {
	dir := GinkgoT().TempDir()
	writeMapTree(dir, tree)
	in := doctor.Input{FS: tree, ListFiles: true, Limits: limits}
	want := marshalled(runListing(in))

	in.FS = shuffledListingFS{MapFS: tree, seed: seed}
	Expect(marshalled(runListing(in))).To(Equal(want), "shuffled listings")
	in.FS = osfsAt(dir)
	Expect(marshalled(runListing(in))).To(Equal(want), "osfs")
}

func marshalled(report doctor.Report) string {
	body, err := json.Marshal(report)
	Expect(err).NotTo(HaveOccurred())
	return string(body)
}

func libraryResult(report doctor.Report) referenceResult {
	return referenceResult{
		files: append([]string{}, report.Facts.Files...), agent: append([]string{}, report.Facts.AgentFiles...),
		notices: noticeLines(report.Notices),
	}
}

// followLines keeps the cuts and cycles among notice lines, which a link followed without need can add.
func followLines(lines []string) []string {
	kept := []string{}
	for _, line := range lines {
		if strings.HasPrefix(line, string(doctor.NoticeLimitReached)) || strings.HasPrefix(line, string(doctor.NoticeSymlinkCycle)) {
			kept = append(kept, line)
		}
	}
	return kept
}
