package noshow_test

import (
	"context"
	"io/fs"
	"runtime"
	"strings"

	"github.com/lousy-agents/coach/pkg/noshow"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("what bounds noshow.Run with ParallelReads", func() {
	DescribeTable("never goes longer than longestCheckGap between two looks at the context, in a folder with 100,000 folders",
		Serial, func(limits noshow.Limits) {
			many := madeEntries(append([]string{".gitignore"}, namesWith("f", 100_000, "/")...)...)
			tree := &madeFS{ignore: strings.Repeat("other-name/\n", 1_000), entries: func(folder string) []fs.DirEntry {
				if folder == "." {
					return many
				}
				return nil
			}}

			gap := longestGap(func(ctx context.Context) {
				_, err := noshow.Run(ctx, noshow.Input{FS: tree, ParallelReads: true, Limits: limits})
				Expect(err).NotTo(HaveOccurred())
			})

			Expect(gap).To(BeNumerically("<", longestCheckGap))
		},
		Entry("with the default limits", noshow.Limits{}),
		Entry("when max_ignore_steps ends the walk early", noshow.Limits{MaxIgnoreSteps: 100_000}),
		Entry("when max_entries ends the walk early", noshow.Limits{MaxEntries: 1_000}),
	)

	DescribeTable("lists little more than a limit lets the walk examine", func(folders map[string][]string, ignore string, limits noshow.Limits, most int) {
		if ignore != "" {
			folders["."] = append(folders["."], ".gitignore")
		}
		tree := madeOf(folders)
		tree.ignore, tree.held = ignore, firstFolder(folders)
		tree.enough = func(listed []string) bool { return len(listed) > 2*most }

		runOnce(noshow.Input{FS: tree, ParallelReads: true, Limits: limits})

		Expect(len(tree.listed)).To(BeNumerically("<=", most))
	},
		Entry("max_entries, where folders hold files", foldersOfFiles(200, 10), "", noshow.Limits{MaxEntries: 250}, 50),
		Entry("max_entries, where folders are empty", foldersOfFiles(4_000, 0), "", noshow.Limits{MaxEntries: 250}, 260),
		Entry("max_entries, where folders hold very many files", foldersOfFiles(40, 3_000), "", noshow.Limits{MaxEntries: 15_000}, 12),
		Entry("max_ignore_steps", groupsOfFolders(40, 100), strings.Repeat("other-name/\n", 500), noshow.Limits{MaxIgnoreSteps: 50_000}, 220),
	)

	DescribeTable("holds a bounded number of entries that the walk has not reached", func(folders map[string][]string, most int) {
		tree := madeOf(folders)
		tree.held = firstFolder(folders)
		tree.enough = func(listed []string) bool { return len(listed) > most+100 }

		runOnce(noshow.Input{FS: tree, ParallelReads: true})

		Expect(len(tree.meanwhile)).To(BeNumerically("<=", most))
	},
		Entry("files", foldersOfFiles(400, 100), 90),
		Entry("folders that are empty", emptyThenFull(8_000, 150, 100), 8_010),
		Entry("folders with very many files", foldersOfFiles(40, 5_000), 12),
	)

	It("spends a bounded number of steps on the ignore patterns of one listing", func() {
		tree := madeOf(map[string][]string{".": append([]string{".gitignore", "a/"}, namesWith("f", 2_000, "/")...)})
		tree.ignore, tree.held = strings.Repeat("other-name/\n", 1_000), "a"
		tree.enough = func(listed []string) bool { return len(listed) > 1_000 }

		runOnce(noshow.Input{FS: tree, ParallelReads: true})

		Expect(len(tree.before) + len(tree.meanwhile)).To(And(BeNumerically(">=", 450), BeNumerically("<=", 550)))
	})

	It("allocates little for the folders of a listing that the walk never reaches", Serial, func() {
		many := madeEntries(namesWith("f", 100_000, "/")...)
		allocated := func(parallel bool) uint64 {
			var before, after runtime.MemStats
			tree := &madeFS{entries: func(folder string) []fs.DirEntry {
				if folder == "." {
					return many
				}
				return nil
			}}
			runtime.ReadMemStats(&before)
			runOnce(noshow.Input{FS: tree, ParallelReads: parallel, Limits: noshow.Limits{MaxEntries: 1_000}})
			runtime.ReadMemStats(&after)
			return after.TotalAlloc - before.TotalAlloc
		}

		Expect(allocated(true)).To(BeNumerically("<", allocated(false)+10<<20))
	})
})

// emptyThenFull has empty folders in its root, and behind them full ones with files in each.
func emptyThenFull(empty, full, files int) map[string][]string {
	made := foldersOfFiles(empty, 0)
	made["."] = append(made["."], namesWith("full", full, "/")...)
	for _, folder := range namesWith("full", full, "") {
		made[folder] = namesWith("x", files, ".ts")
	}
	return made
}

// firstFolder is the folder in the root of made that comes first.
func firstFolder(made map[string][]string) string { return strings.TrimSuffix(made["."][0], "/") }
