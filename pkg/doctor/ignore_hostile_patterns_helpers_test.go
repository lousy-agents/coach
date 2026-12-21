package doctor_test

import (
	"context"
	"math/rand/v2"
	"strings"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/gomega"
)

// hostilePieces are what a random hostile pattern is built from: brackets, nested and unclosed, "[:" that may or
// may not name a class, ranges, escapes, star runs and "**/" chains, mixed with plain bytes and slashes.
var hostilePieces = []string{
	"[", "]", "[:", ":]", "[:alpha:]", "[:nope:]", "[!", "[^", "a-z", "-", "\\", "\\]", "*", "**", "***", "**/",
	"/**/", "?", "a", "x", "/", ".", "[[:", "[]", "[a-", "]]",
}

// hostileLine builds, from seed, one pattern line of about size bytes.
func hostileLine(seed uint64, size int) string {
	random := rand.New(rand.NewPCG(seed, seed^0x5851f42d4c957f2d))
	return hostileBytes(random, size)
}

func hostileBytes(random *rand.Rand, size int) string {
	var b strings.Builder
	for b.Len() < size {
		piece := hostilePieces[random.IntN(len(hostilePieces))]
		b.WriteString(strings.Repeat(piece, 1+random.IntN(64)))
	}
	return b.String()
}

// chainedHostileLine builds, from seed, a chain of "**/a/" or "*a*/" that a deep path of a/ folders matches up to its
// end, which makes every split of the folders worth trying without the memo, then a bracket of many "[:" that name no
// class, which costs the square of its length if each is scanned again, then hostile bytes.
func chainedHostileLine(seed uint64, size int) string {
	random := rand.New(rand.NewPCG(seed, seed^0x2545f4914f6cdd1d))
	link := []string{"**/a/", "*a*/", "**/*/"}[random.IntN(3)]
	classes := "?[x" + strings.Repeat("[:", 500+random.IntN(1500)) + "x]"
	return strings.Repeat(link, 8+random.IntN(8)) + classes + hostileBytes(random, size)
}

// deepIgnorePath is a file 40 folders deep, for runs with max_depth raised to 64.
var deepIgnorePath = strings.Repeat("a/", 40) + "f.md"

// deepWork returns the walk's steps over a tree holding deepIgnorePath and a root .gitignore of the one line.
func deepWork(line string) int {
	tree := ignoreTree(map[string]string{".gitignore": line + "\n"}, deepIgnorePath)
	_, steps, err := doctor.RunCountingWork(context.Background(), doctor.Input{FS: tree, Limits: doctor.Limits{MaxDepth: 64}})
	Expect(err).NotTo(HaveOccurred())
	return steps
}
