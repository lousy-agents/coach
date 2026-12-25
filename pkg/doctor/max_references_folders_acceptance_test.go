package doctor_test

import (
	"fmt"
	"io/fs"
	"strings"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("max_references counts a reference once for each folder it is looked for from (panel round 20, Q1)", Serial, func() {
	// shared/x.md is read at a/AGENTS.md and b/AGENTS.md, so its links are looked for from shared, a and b.
	shared := func(links string) fstest.MapFS {
		return fstest.MapFS{
			"shared/x.md": file(links), "a/AGENTS.md": link("../shared/x.md"), "b/AGENTS.md": link("../shared/x.md"),
			"shared/here.md": file(""), "a/in-a.md": file(""), "b/in-b.md": file(""), ".gitignore": file("/a/ignored.md\n"),
		}
	}

	DescribeTable("costs as many as the folders it takes to decide a reference",
		func(target string, cost int) {
			tree := shared("[a](" + target + ") [last](here.md)\n")

			within := runOnce(doctor.Input{FS: tree, Limits: doctor.Limits{MaxReferences: cost + 1}})
			past := runOnce(doctor.Input{FS: tree, Limits: doctor.Limits{MaxReferences: cost}})

			Expect(within.Notices).NotTo(ContainElement(HaveField("Code", doctor.NoticeLimitReached)))
			Expect(past.Notices).To(ContainElement(limitReached("a/AGENTS.md", "max_references", int64(cost))))
			Expect(past.Complete).To(BeFalse())
			Expect(subjectsOf(past, brokenReference)).To(Equal(subjectsOf(within, brokenReference)))
		},
		Entry("one beside the file itself", "here.md", 1),
		Entry("one beside it, by a later reading", "here.md:12", 1),
		Entry("one in the first folder a link is in", "in-a.md", 2),
		Entry("one in the last", "in-b.md", 3),
		Entry("one that is ignored in the first, which needs no look at the last", "ignored.md", 2),
		Entry("one in none", "gone.md", 3),
		Entry("one in none, however many ways it can be read", "gone%2Emd:12#x", 3),
		Entry("a web address", "https://x.y/z", 1),
		Entry("a placeholder", "${X}/a.md", 1),
		Entry("an absolute path", "/a.md", 1),
		Entry("a fragment", "#x", 1),
	)

	DescribeTable("gives no finding for a reference the limit cuts before it is decided",
		func(limit int, want ...string) {
			report := runOnce(doctor.Input{FS: shared("[a](one.md) [b](two.md)\n"), Limits: doctor.Limits{MaxReferences: limit}})

			Expect(subjectsOf(report, brokenReference)).To(HaveLen(len(want)))
			Expect(subjectsOf(report, brokenReference)).To(ConsistOf(want))
			Expect(report.Notices).To(ContainElement(limitReached("a/AGENTS.md", "max_references", int64(limit))))
			Expect(report.Complete).To(BeFalse())
		},
		Entry("in its first folder", 1),
		Entry("in its second", 2),
		Entry("before the next reference", 3, "one.md"),
		Entry("in the next one's first folder", 4, "one.md"),
		Entry("in the next one's second", 5, "one.md"),
	)

	It("gives one notice, and no other for what the cut reference could not look at", func() {
		fsys := failingPathsFS{tree: shared("[a](locked.md) [b](two.md)\n"), failing: map[string]error{"lstat:shared/locked.md": fs.ErrPermission}}

		report := runOnce(doctor.Input{FS: fsys, Limits: doctor.Limits{MaxReferences: 2}})

		expectNoFindings(report)
		Expect(report.Notices).To(ConsistOf(checkFailed("a/AGENTS.md"), checkFailed("b/AGENTS.md"), limitReached("a/AGENTS.md", "max_references", 2)))
	})

	It("stops a file of long links that hundreds of links lead to, and remembers a bounded number of bytes of what is missing (review round 3, R3-M2)", func() {
		tree := fstest.MapFS{"shared.md": file(longLinks(250, 3_800))}
		for i := range 800 {
			tree[fmt.Sprintf("f%d/AGENTS.md", i)] = link("../shared.md")
		}

		report, kept := doctor.RunKeepingMissing(doctor.Input{FS: tree})

		Expect(report.Complete).To(BeFalse())
		Expect(report.Notices).To(ContainElement(limitReached("f0/AGENTS.md", "max_references", 100_000)))
		Expect(kept.FateBytes).To(And(BeNumerically(">", 0), BeNumerically("<=", 16<<20)))
	})

	// 6,000 paths of 3.8 KB are 22 MiB, so a run with a larger budget would still hold them all when its checks end.
	DescribeTable("remembers at most 16 MiB of missing paths, and gives every finding all the same (review round 4, R4-L5)",
		func(tree fstest.MapFS, findings int, bytesOf func(doctor.KeptMissing) int, atLeast int) {
			report, kept := doctor.RunKeepingMissing(doctor.Input{FS: tree, Limits: doctor.Limits{MaxFileBytes: 64 << 20, MaxFindingsPerRule: 100_000}})

			Expect(bytesOf(kept)).To(And(BeNumerically(">=", atLeast), BeNumerically("<=", 16<<20)))
			Expect(findingsOf(report, brokenReference)).To(HaveLen(findings))
		},
		Entry("why each is missing, which it drops when full and works out again",
			agentsTree(strings.Repeat(longLinks(6_000, 3_800), 2), fstest.MapFS{".gitignore": file("0*\n")}), 2*6_000*9/10,
			func(kept doctor.KeptMissing) int { return kept.FateBytes }, 1),
		Entry("that nothing is there, which it stops remembering when full",
			agentsTree(linksInto(longFolder, 6_000), fstest.MapFS{longFolder + "there.md": file("")}), 6_000,
			func(kept doctor.KeptMissing) int { return kept.KnownBytes }, 16<<20-4<<10),
	)
})

// longLinks returns n links, one to a line, whose targets are about length bytes long and name nothing. One in ten starts
// with a 0.
func longLinks(n, length int) string {
	var links strings.Builder
	for i := range n {
		name := fmt.Sprintf("%d-%d/", i%10, i)
		fmt.Fprintf(&links, "[a](%s%s)\n", name, strings.Repeat(strings.Repeat("x", 199)+"/", length/200))
	}
	return links.String()
}

// longFolder is the path of a folder, about 3.8 KB long.
var longFolder = strings.Repeat(strings.Repeat("x", 199)+"/", 19)

// linksInto returns n links, one to a line, to files that are not in folder.
func linksInto(folder string, n int) string {
	var links strings.Builder
	for i := range n {
		fmt.Fprintf(&links, "[a](%s%d.md)\n", folder, i)
	}
	return links.String()
}
