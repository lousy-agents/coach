package policyproposal_test

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/internal/policyproposal"
)

// prefixesFor is the layer prefixes proposed when a file in dir imports a unit named "zz".
func prefixesFor(dirs ...string) []string {
	files := []policyproposal.File{source("zz")}
	for _, dir := range dirs {
		files = append(files, source(dir, "zz"))
	}
	var prefixes []string
	for _, layer := range policyproposal.Derive(files).Layers {
		for _, prefix := range layer.Prefixes {
			if prefix != "zz" {
				prefixes = append(prefixes, prefix)
			}
		}
	}
	return prefixes
}

var _ = Describe("Grouping directories into units", func() {
	DescribeTable("AC-1.3: the unit a directory belongs to",
		func(dir, unit string) {
			Expect(prefixesFor(dir)).To(Equal([]string{unit}))
		},
		Entry("first segment", "store/sql/queries", "store"),
		Entry("two under internal", "internal/store/sql", "internal/store"),
		Entry("two under src", "src/routes/admin", "src/routes"),
		Entry("two under pkg", "pkg/auth/token", "pkg/auth"),
		Entry("two under web", "web/admin", "web/admin"),
		Entry("two under frontend", "frontend/admin", "frontend/admin"),
		Entry("three under web/x", "web/admin/pages/list", "web/admin/pages"),
		Entry("three under frontend/x", "frontend/src/routes/list", "frontend/src/routes"),
		Entry("one more under modules", "modules/billing/api", "modules/billing"),
		Entry("one more under src/modules", "src/modules/user/domain", "src/modules/user"),
	)

	DescribeTable("AC-1.3: directories that are no unit",
		func(dir string) {
			Expect(prefixesFor(dir, "kept")).To(Equal([]string{"kept"}))
		},
		Entry("the root", "."),
		Entry("internal", "internal"),
		Entry("src", "src"),
		Entry("pkg", "pkg"),
		Entry("web", "web"),
		Entry("frontend", "frontend"),
		Entry("web/src", "web/src"),
		Entry("frontend/src", "frontend/src"),
		Entry("modules", "modules"),
		Entry("src/modules", "src/modules"),
	)

	DescribeTable("AC-1.3: directories left out of derivation",
		func(dir string) {
			Expect(prefixesFor(dir, "kept")).To(Equal([]string{"kept"}))
		},
		Entry("tests", "api/tests"),
		Entry("test", "api/test"),
		Entry("__tests__", "api/__tests__"),
		Entry("mock", "api/mock"),
		Entry("mocks", "api/mocks"),
		Entry("testutil", "api/testutil"),
		Entry("testutils", "api/testutils"),
		Entry("test-utils", "api/test-utils"),
		Entry("below a left-out directory", "api/mocks/store"),
		Entry("first segment proto", "proto/v1"),
		Entry("first segment docs", "docs/examples"),
		Entry("first segment gen", "gen/client"),
	)

	DescribeTable("AC-1.3: names that only resemble a left-out directory stay",
		func(dir, unit string) {
			Expect(prefixesFor(dir)).To(Equal([]string{unit}))
		},
		Entry("gen below the first segment", "internal/gen", "internal/gen"),
		Entry("a longer first segment", "generator/x", "generator"),
		Entry("a longer segment", "internal/mockery", "internal/mockery"),
	)

	It("AC-1.3: keeps the shorter of two nested units", func() {
		Expect(prefixesFor("web/admin", "web/admin/pages")).To(Equal([]string{"web/admin"}))
	})

	It("AC-1.3: ignores what a left-out directory imports", func() {
		proposal := policyproposal.Derive([]policyproposal.File{
			source("a", "b"),
			source("b/testutil", "a"),
			source("b"),
		})

		Expect(forbidden(proposal)).To(Equal([]string{"b -> a"}))
	})

	It("AC-1.3: counts an import of a left-out directory as an import of the unit around it", func() {
		proposal := policyproposal.Derive([]policyproposal.File{
			source("a", "b/mocks"),
			source("b"),
		})

		Expect(forbidden(proposal)).To(Equal([]string{"b -> a"}))
	})

	It("AC-1.3: gives two units that would share a name different names", func() {
		proposal := policyproposal.Derive([]policyproposal.File{
			source("pkg/a", "pkg-a"),
			source("pkg-a"),
		})

		Expect(forbidden(proposal)).To(Equal([]string{"pkg-a -> pkg-a-2"}))
		Expect(proposal.Layers[0].Prefixes).To(Equal([]string{"pkg-a"}))
		Expect(proposal.Layers[1].Prefixes).To(Equal([]string{"pkg/a"}))
	})
})
