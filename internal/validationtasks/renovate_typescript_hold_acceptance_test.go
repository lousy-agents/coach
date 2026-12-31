package validationtasks

import (
	"slices"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Renovate never automerges TypeScript (TSV-1)", func() {
	When("a new TypeScript version is released", func() {
		It("holds every update of typescript for a person, whatever its update type", func() {
			config := readRenovateConfigForNodeHold()

			var holding int
			for _, rule := range config.PackageRules {
				if !slices.Contains(rule.MatchPackageNames, "typescript") {
					continue
				}
				holding++
				Expect(rule.Automerge).NotTo(BeNil(), "the rule must set automerge, because the top-level default is true")
				Expect(*rule.Automerge).To(BeFalse())
				Expect(rule.MatchPackageNames).To(Equal([]string{"typescript"}), "a hold shared with other packages would hold them too")
				Expect(rule.MatchUpdateTypes).To(BeEmpty(), "patch and minor releases change the compiler coach loads")
				Expect(rule.MatchManagers).To(BeEmpty())
			}
			Expect(holding).To(Equal(1), "exactly one rule should hold typescript")
		})
	})
})
