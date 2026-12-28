package doctor_test

import (
	"context"
	"fmt"
	"io/fs"
	"maps"
	"math/rand/v2"
	"path"
	"slices"
	"strings"
	"testing/fstest"
	"time"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

type neverIgnores struct{}

func (neverIgnores) Ignored(string, bool) bool { return false }

var _ = Describe("doctor.Run with ParallelReads", func() {
	When("the repository has many folders", func() {
		// A reader can start on the folder that the walk waits for, and then three are under way and no more. So one run
		// need not come to four.
		DescribeTable("lists four of them at once, and never more", func(meeting, runs int) {
			most := 0
			for run := 0; run < runs && most < meeting; run++ {
				tree := newSharedFS(treeOf("a/x.ts", "b/x.ts", "c/x.ts", "d/x.ts", "e/x.ts", "f/x.ts", "g/x.ts", "h/x.ts"))
				tree.meeting = meeting

				runOnce(doctor.Input{FS: tree, ParallelReads: true})

				most = max(most, tree.mostAtOnce())
			}

			Expect(most).To(Equal(4))
		},
			Entry("where each waits for four", 4, 30),
			Entry("where each waits for a fifth", 5, 5),
		)
	})

	DescribeTable("lists one folder at a time where it may not do otherwise", func(in func(tree *sharedFS) doctor.Input) {
		tree := newSharedFS(treeOf("a/AGENTS.md", "b/x.ts", "c/x.ts", "d/x.ts"))
		tree.meeting = 2

		runOnce(in(tree))

		Expect(tree.mostAtOnce()).To(BeNumerically("<=", 1))
	},
		Entry("the caller does not say that it may", func(tree *sharedFS) doctor.Input { return doctor.Input{FS: tree} }),
		Entry("the caller's own matcher decides what is ignored", func(tree *sharedFS) doctor.Input {
			return doctor.Input{FS: tree, ParallelReads: true, Ignore: doctor.IgnoreInput{Matcher: neverIgnores{}}}
		}),
		Entry("the run is scoped", func(tree *sharedFS) doctor.Input {
			return doctor.Input{FS: tree, ParallelReads: true, Paths: []string{"a/AGENTS.md"}}
		}),
	)

	DescribeTable("gives the report of a run that lists one folder at a time, and lists the same folders and opens the same files once each",
		func(seeds uint64, treeOf func(seed uint64) (fstest.MapFS, doctor.IgnoreInput)) {
			for seed := range seeds {
				tree, ignore := treeOf(seed)
				one, several := newSharedFS(tree), newSharedFS(tree)
				one.failing = failingFolders(tree, seed)
				several.failing, several.everyTaking = one.failing, 100*time.Microsecond

				By(fmt.Sprintf("seed %d", seed))
				want := runListing(doctor.Input{FS: one, Ignore: ignore, Limits: doctor.Limits{MaxDepth: int(seed % 5)}})
				got := runListing(doctor.Input{FS: several, ParallelReads: true, Ignore: ignore, Limits: doctor.Limits{MaxDepth: int(seed % 5)}})

				Expect(got).To(Equal(want))
				Expect(sortedNames(several.listed())).To(Equal(sortedNames(one.listed())))
				Expect(sortedNames(several.opened())).To(Equal(sortedNames(one.opened())))
			}
		},
		Entry("300 trees with links", uint64(300), func(seed uint64) (fstest.MapFS, doctor.IgnoreInput) {
			return randomLinkedTree(seed, largeRandomTree), doctor.IgnoreInput{Disable: seed%7 == 0}
		}),
		Entry("300 trees with ignore files", uint64(300), func(seed uint64) (fstest.MapFS, doctor.IgnoreInput) {
			repo := randomIgnoreRepo(seed)
			return repo.tree, doctor.IgnoreInput{InfoExclude: []byte(repo.infoExclude), GlobalExcludes: []byte(repo.globalExcludes)}
		}),
	)

	It("gives the same report over the pending edits of an Overlay", func() {
		edits := map[string][]byte{"a/AGENTS.md": []byte("@gone.md\n"), "a/new/CLAUDE.md": []byte("@../AGENTS.md\n@gone.md\n")}

		serial, err := doctor.Overlay(nestedTree(), edits, nil)
		Expect(err).NotTo(HaveOccurred())
		parallel, err := doctor.Overlay(nestedTree(), edits, nil)
		Expect(err).NotTo(HaveOccurred())

		report := runListing(doctor.Input{FS: parallel, ParallelReads: true})
		Expect(report.Findings).NotTo(BeEmpty())
		Expect(report).To(Equal(runListing(doctor.Input{FS: serial})))
	})

	It("gives the same report when max_entries ends the walk", func() {
		for limit := range 30 {
			limits := doctor.Limits{MaxEntries: 1 + limit}

			Expect(runListing(doctor.Input{FS: newSharedFS(nestedTree()), ParallelReads: true, Limits: limits})).
				To(Equal(runListing(doctor.Input{FS: newSharedFS(nestedTree()), Limits: limits})), "max_entries %d", limits.MaxEntries)
		}
	})

	DescribeTable("never lists a folder that the walk leaves out", func(leftOut string, tree fstest.MapFS) {
		shared := aheadOfTheWalk(tree)

		report := runOnce(doctor.Input{FS: shared, ParallelReads: true})

		Expect(shared.listed()).NotTo(ContainElement(leftOut))
		Expect(report).To(Equal(runOnce(doctor.Input{FS: newSharedFS(tree)})))
	},
		Entry("one that the root's .gitignore names", "b/hidden", fstest.MapFS{
			"b/hidden/x.ts": {}, "b/y.ts": {}, ".gitignore": {Data: []byte("hidden/\n")},
		}),
		Entry("one that the .gitignore of a folder ahead of the walk names", "b/hidden", fstest.MapFS{
			"b/hidden/x.ts": {}, "b/.gitignore": {Data: []byte("hidden/\n")},
		}),
		Entry("one whose pattern comes after more of them than a reader tries", "b/hidden", fstest.MapFS{
			"b/hidden/x.ts": {}, ".gitignore": {Data: []byte("hidden/\n" + strings.Repeat("other/\n", 6_000))},
		}),
		Entry("one whose name is not UTF-8", "b/\xff", fstest.MapFS{"b/\xff/x.ts": {}}),
		Entry("one that the spec skips", "b/node_modules", fstest.MapFS{"b/node_modules/x.ts": {}}),
	)

	It("never lists a folder that a listing names twice, which the walk refuses", func() {
		tree := aheadOfTheWalk(treeOf("b/c/x.ts"))
		tree.repeating = map[string]bool{"b": true}

		runOnce(doctor.Input{FS: tree, ParallelReads: true})

		Expect(tree.listed()).NotTo(ContainElement("b/c"))
	})

	When("the FS panics while a reader lists a folder", func() {
		It("refuses the FS, once every other call has returned", func() {
			tree := aheadOfTheWalk(treeOf("b/x.ts", "c/x.ts"))
			tree.panicking = map[string]bool{"b": true}
			tree.taking["c"] = 100 * time.Millisecond

			report, err := doctor.Run(context.Background(), doctor.Input{FS: tree, ParallelReads: true})

			Expect(err).To(MatchError(doctor.ErrInvalidInput))
			Expect(err).To(MatchError(ContainSubstring("FS panicked")))
			Expect(report).To(Equal(doctor.Report{}))
			Expect(tree.listingsUnderWay()).To(BeZero())
		})
	})

	When("the caller cancels during the walk", func() {
		It("returns the cancelled report, and calls the FS no more", func() {
			for _, folder := range []string{"teams", "teams/c", "teams/h/app/tests/unit"} {
				ctx, cancel := context.WithCancel(context.Background())
				tree := cancellingShared{newSharedFS(nestedTree()), folder, cancel}

				report, err := doctor.Run(ctx, doctor.Input{FS: tree, ParallelReads: true})
				listed := len(tree.listed())

				Expect(err).To(MatchError(context.Canceled))
				Expect(report.Complete).To(BeFalse())
				Expect(tree.listingsUnderWay()).To(BeZero())
				Consistently(func() int { return len(tree.listed()) }, "5ms").Should(Equal(listed))
			}
		})
	})
})

type cancellingShared struct {
	*sharedFS
	at     string
	cancel context.CancelFunc
}

func (c cancellingShared) ReadDir(name string) ([]fs.DirEntry, error) {
	if name == c.at {
		c.cancel()
	}
	return c.sharedFS.ReadDir(name)
}

// failingFolders picks, from seed, folders of tree that cannot be listed.
func failingFolders(tree fstest.MapFS, seed uint64) map[string]error {
	random := rand.New(rand.NewPCG(seed, 0))
	failing := map[string]error{}
	for name := range tree {
		if dir := path.Dir(name); dir != "." {
			failing[dir] = nil
		}
	}
	for _, dir := range slices.Sorted(maps.Keys(failing)) {
		if random.IntN(6) == 0 {
			failing[dir] = fs.ErrPermission
		}
	}
	return failing
}
