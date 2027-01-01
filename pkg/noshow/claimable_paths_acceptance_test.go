package noshow_test

import (
	"math/rand/v2"
	"slices"
	"strings"

	"github.com/lousy-agents/coach/pkg/noshow"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("telling the files that no harness claims from their names", func() {
	It("agrees with the whole catalog on every path of the spec, below, above and beside each, in any folder", func() {
		for _, file := range pathsAroundTheSpec() {
			Expect(noshow.IsAgentFile(file)).To(Equal(noshow.CatalogClaims(file)), file)
			Expect(noshow.HarnessOf(file)).To(Equal(noshow.CatalogOwner(file)), file)
		}
	})

	It("agrees with it on 200,000 paths made of the spec's names", func() {
		random := rand.New(rand.NewPCG(1509, 1))
		names := namesInTheSpec()
		for range 200_000 {
			segments := make([]string, 1+random.IntN(6))
			for i := range segments {
				segments[i] = pick(names, random)
			}
			file := strings.Join(segments, "/")
			if noshow.IsAgentFile(file) != noshow.CatalogClaims(file) || noshow.HarnessOf(file) != noshow.CatalogOwner(file) {
				Fail("the names decide otherwise than the catalog for " + file)
			}
		}
	})
})

func pathsAroundTheSpec() []string {
	var paths []string
	for _, anchor := range noshow.SpecPaths() {
		for _, in := range []string{"", "pkg/", "a/b/", ".claude/", "pkg/.claude/"} {
			for _, below := range []string{"", "/x.md", "/a/x.md", "/a/SKILL.md", "/x.instructions.md", "x"} {
				paths = append(paths, in+anchor+below)
			}
		}
	}
	return paths
}

// namesInTheSpec are the names in the spec's paths, and a few that it does not hold.
func namesInTheSpec() []string {
	names := []string{"src", "a.ts", "x.md", "SKILL.md", "README.md", "x.instructions.md", "rules", "skills", "commands", ".claude"}
	for _, path := range noshow.SpecPaths() {
		names = append(names, strings.Split(path, "/")...)
	}
	slices.Sort(names)
	return slices.Compact(names)
}
