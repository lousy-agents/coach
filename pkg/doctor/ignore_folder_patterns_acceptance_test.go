package doctor_test

import (
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// folderPatternPieces are what the segments of a random pattern with ** in several places are made of, and
// folderPathNames the names of the paths they are matched against. The names hold each other's starts and ends, so that a
// look for part of a pattern in the wrong place would find it.
var (
	folderPatternPieces = []string{
		"**", "**", "**", "**", "*", "x", "gen", "gen-1", "*.tmp", "*gen*", "gen-*", "?en", "[g]en", "g[!x]n", "x*y", "x.tmp", "**x", "gen**",
		"\\x", "ge\\n", "x\\*", "*.t?p", "***", "tmp", "*x", "?", "[[:alpha:]]*", "x-1.tmp", "*.*", "g*n-1", "[x", "x\\",
	}
	folderPathNames = []string{
		"x", "gen", "gen-1", "gen-10", "a.tmp", "x.tmp", "xgen", "genx", "tmp", "y", "xy", "x.y", "x*", "gen.tmp", "x-1.tmp", ".tmp", "agen-1b", "xx",
	}
)

func randomFolderPattern(random *rand.Rand) string {
	pieces := make([]string, 1+random.IntN(5))
	for i := range pieces {
		pieces[i] = folderPatternPieces[random.IntN(len(folderPatternPieces))]
	}
	line := strings.Join(pieces, "/")
	if random.IntN(6) == 0 {
		line = "/" + line
	}
	if random.IntN(6) == 0 {
		line = "!" + line
	}
	if random.IntN(6) == 0 {
		line += "/"
	}
	return line
}

func randomFolderPath(random *rand.Rand) string {
	names := make([]string, 1+random.IntN(5))
	for i := range names {
		names[i] = folderPathNames[random.IntN(len(folderPathNames))]
	}
	return strings.Join(names, "/")
}

// folderPatternTree holds a random choice of paths over folderPathNames, the same for a seed.
func folderPatternTree(seed uint64) fstest.MapFS {
	random := rand.New(rand.NewPCG(seed, seed^0x6a09e667f3bcc909))
	tree := fstest.MapFS{}
	for range 150 {
		tree[randomFolderPath(random)] = &fstest.MapFile{}
	}
	return withoutFileFolderClashes(tree)
}

var _ = Describe("Ignore patterns with ** beside a name, such as **/gen/**/*.tmp (#1510)", func() {
	It("ignore exactly what git ignores, over random patterns and paths", func() {
		staged := stageIgnoreRepo(ignoreRepo{tree: folderPatternTree(1)})
		tree := folderPatternTree(1)
		paths := append(repoPaths(tree), ".gitignore")
		random := rand.New(rand.NewPCG(1510, 39))
		ignoredSome := 0
		for round := range 250 {
			lines := make([]string, 1+random.IntN(3))
			for i := range lines {
				lines[i] = randomFolderPattern(random)
			}
			content := strings.Join(lines, "\n") + "\n"
			if startsLiteralStars(lines) {
				continue
			}
			tree[".gitignore"] = gitignore(content)
			Expect(os.WriteFile(filepath.Join(staged.dir, ".gitignore"), []byte(content), 0o644)).To(Succeed())

			gitSays := staged.gitIgnored(paths)

			Expect(runListing(doctor.Input{FS: tree}).Facts.Files).To(Equal(admittedFiles(tree, gitSays)), "round %d: %q", round, lines)
			if len(gitSays) > 0 && len(gitSays) < len(paths) {
				ignoredSome++
			}
		}
		Expect(ignoredSome).To(BeNumerically(">", 80), "rounds where git ignored some paths and kept others")
	})

	It("never lose a match to the look that comes before it, over random patterns and paths", func() {
		random := rand.New(rand.NewPCG(39, 1510))
		matched, refused := 0, 0
		for range 200_000 {
			line, path := randomFolderPattern(random), randomFolderPath(random)

			got := doctor.MatchIgnoreLine(line, path)

			if got.Matches && !got.MayMatch {
				Fail(fmt.Sprintf("%q matches %q, and the look refuses it", line, path))
			}
			if got.IsWild && got.Matches {
				matched++
			}
			if got.IsWild && !got.MayMatch {
				refused++
			}
		}
		Expect(matched).To(BeNumerically(">", 10_000))
		Expect(refused).To(BeNumerically(">", 50_000))
	})

	DescribeTable("take one step for each path that lacks a name they hold or the end they have", func(pattern string) {
		const patterns, files = 50, 200
		lines := strings.Builder{}
		for i := range patterns {
			fmt.Fprintf(&lines, pattern+"\n", i)
		}
		tree := ignoreTree(map[string]string{".gitignore": lines.String()})
		for i := range files {
			tree[fmt.Sprintf("services/shop/src/modules/cart/part-%03d.ts", i)] = &fstest.MapFile{}
		}
		entries := files + 1 + strings.Count("services/shop/src/modules/cart", "/") + 1

		Expect(ignoreStepsOf(doctor.Input{FS: tree})).To(Equal(patterns * entries))
	},
		Entry("a name between folders, and an end", "**/gen-%d/**/*.tmp"),
		Entry("a name between folders", "**/gen-%d/**"),
		Entry("a name between folders, and an end that the files have", "**/gen-%d/**/*.ts"),
		Entry("part of a name", "**/*gen-%d*/**"),
		Entry("an end alone", "**/src/**/*.tmp%d"),
		Entry("part of a file's name", "*gen-%d*"),
	)

	It("never reuse a result that another path left, however many paths a run matches", func() {
		first, second := doctor.MatchesAfterMemoWraps("**/a*/**/[yz]", "a/b/x", "a/b/z")

		Expect(first).To(BeFalse())
		Expect(second).To(BeTrue())
	})

	It("match the same, in as many steps, where the match is too large for the cells that all matches share (review of PR 1514, M7)", func() {
		long := "**/" + strings.Repeat("a*", 120) + "/**/*.tmp"
		folders := strings.Repeat(strings.Repeat("a", 250)+"/", 9)
		large := ignoreTree(map[string]string{".gitignore": long + "\n"}, folders+"b.tmp", folders+"b.ts")
		_, fits, _ := doctor.MatchCountingSteps(long, folders+"b.tmp", false)

		Expect(fits).To(BeFalse())
		Expect(runListing(doctor.Input{FS: large}).Facts.Files).To(Equal([]string{".gitignore", folders + "b.ts"}))
		random, matched := rand.New(rand.NewPCG(7, 1514)), 0
		for range 20_000 {
			line, path := "**/"+randomFolderPattern(random)+"/**/*", randomFolderPath(random)
			inCells, _, steps := doctor.MatchCountingSteps(line, path, false)
			inMap, _, mapSteps := doctor.MatchCountingSteps(line, path, true)

			if inMap != inCells || mapSteps != steps {
				Fail(fmt.Sprintf("%q against %q: %t in %d steps, and %t in %d with the map", line, path, inCells, steps, inMap, mapSteps))
			}
			if inMap {
				matched++
			}
		}
		Expect(matched).To(BeNumerically(">", 1_000))
	})

	It("still match a path that holds the name and the end", func() {
		tree := ignoreTree(map[string]string{".gitignore": "**/gen-1/**/*.tmp\n"}, "gen-1/a.tmp", "a/gen-1/b/c/d.tmp", "gen-10/a.tmp", "gen-1/a.ts", "a.tmp/gen-1")

		Expect(runListing(doctor.Input{FS: tree}).Facts.Files).To(Equal([]string{".gitignore", "a.tmp/gen-1", "gen-1/a.ts", "gen-10/a.tmp"}))
	})
})

// startsLiteralStars reports a line with a "/" whose literal start runs straight into **, where git before 2.52 differs
// (ignore_git_versions_acceptance_test.go).
func startsLiteralStars(lines []string) bool {
	return slices.ContainsFunc(lines, func(line string) bool {
		literal, _, found := strings.Cut(strings.TrimPrefix(line, "!"), "**")
		return found && strings.Trim(literal, "/") != "" && !strings.HasSuffix(literal, "/") && !strings.ContainsAny(literal, `*?[\`) &&
			strings.Contains(line, "/")
	})
}
