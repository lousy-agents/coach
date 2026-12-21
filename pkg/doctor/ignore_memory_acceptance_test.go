package doctor_test

import (
	"context"
	"fmt"
	"runtime"
	"strings"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const (
	memoryIgnoreBytes = 1 << 20
	memoryPerByte     = 32
)

// allocatedOver returns the bytes the run allocates over a tree holding one file and a root .gitignore of content.
func allocatedOver(content string) uint64 {
	tree := ignoreTree(map[string]string{".gitignore": content}, "a/f.md")
	var before, after runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&before)

	_, err := doctor.Run(context.Background(), doctor.Input{FS: tree, Limits: doctor.Limits{MaxFileBytes: 4 << 20}})

	runtime.ReadMemStats(&after)
	Expect(err).NotTo(HaveOccurred())
	return after.TotalAlloc - before.TotalAlloc
}

func filledTo(piece string) string {
	return strings.Repeat(piece, memoryIgnoreBytes/len(piece))
}

var _ = Describe("The memory a .gitignore costs (review round 4, R4-H1)", Serial, func() {
	DescribeTable("allocates a bounded number of bytes for each byte of a hostile .gitignore",
		func(content string) {
			base := allocatedOver("x\n")

			total := allocatedOver(content)

			used := total - min(base, total)

			Expect(used).To(BeNumerically(">=", len(content)), "the run read the .gitignore")
			Expect(used).To(BeNumerically("<=", memoryPerByte*len(content)))
		},
		Entry("one long line of ?", filledTo("?")),
		Entry("one long line of a/", filledTo("a/")),
		Entry("one long line of *a", filledTo("*a")),
		Entry("one long line of escaped bytes", filledTo(`\a`)),
		Entry("one long line of bracket sets", filledTo("[a]")),
		Entry("short lines of ?", filledTo("?\n")),
		Entry("short lines of *a/", filledTo("*a/\n")),
		Entry("short lines of a bracket set", filledTo("[ab]\n")),
	)
})

var _ = Describe("A pattern longer than any host path (review round 4, R4-H1)", func() {
	It("still ignores a path as long as itself, since a tree the walk reads can hold one", func() {
		deep := strings.Repeat(strings.Repeat("d", 200)+"/", 25) + "f.md"
		pattern := deep[:100] + "?" + deep[101:4900] + "*"
		tree := ignoreTree(map[string]string{".gitignore": pattern + "\n"}, deep, "kept.md")

		report := runListing(doctor.Input{FS: tree, Limits: doctor.Limits{MaxDepth: 30}})

		Expect(report.Facts.Files).To(Equal([]string{".gitignore", "kept.md"}))
	})
})

// heldFiles is how many folders the held-memory specs give each a .gitignore of heldFileBytes.
const (
	heldFiles     = 4
	heldFileBytes = 1<<20 - 1
)

// heldOver returns the heap the run still holds at the walk's end over heldFiles folders, each holding content at
// name, with a limit on ignore bytes that lets them all apply.
func heldOver(name, content string) uint64 {
	tree := fstest.MapFS{}
	for i := range heldFiles {
		tree[fmt.Sprintf("d%d/%s", i, name)] = &fstest.MapFile{Data: []byte(content)}
	}

	_, held, err := doctor.RunMeasuringHeld(context.Background(), doctor.Input{FS: tree, Limits: doctor.Limits{MaxIgnoreBytes: 1 << 30}})

	Expect(err).NotTo(HaveOccurred())
	return held
}

func heldFilledTo(piece string) string {
	return strings.Repeat(piece, heldFileBytes/len(piece))
}

var _ = Describe("The memory a run keeps for its .gitignore files (review round 5, R5-M1)", Serial, func() {
	DescribeTable("holds no more than a few bytes for each byte of a .gitignore, measured at the walk's end",
		func(content string, perByte int) {
			base := heldOver("same-size.txt", content)

			held := heldOver(".gitignore", content)

			kept := held - min(base, held)
			Expect(kept).To(BeNumerically("<=", perByte*heldFiles*len(content)), "%d bytes held for each byte", kept/uint64(heldFiles*len(content)))
		},
		Entry("one long line of plain bytes", heldFilledTo("a"), 2),
		Entry("one long line of ?, which compiles to one token", heldFilledTo("?"), 2),
		Entry("blank lines", heldFilledTo("\n"), 2),
		Entry("comment lines", heldFilledTo("#c\n"), 2),
		Entry("short lines of ?", heldFilledTo("?\n"), 24),
		Entry("short lines of *a/", heldFilledTo("*a/\n"), 16),
	)
})
