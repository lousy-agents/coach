package doctor_test

import (
	"os"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const compatibilityPolicyPath = "../../docs/doctor/compatibility.md"

const plantedPolicy = "### `pkg/doctor`\n\n| Identifier | Kind |\n| --- | --- |\n| `Run`, `Report` | func, type |\n\n" +
	"Prose may mention `Paths` without listing it.\n\n" +
	"### `pkg/doctor/osfs`\n\n| Identifier | Kind |\n| --- | --- |\n| `Open`, `FS` | func, type |\n"

var _ = Describe("the compatibility policy", func() {
	var policy string

	BeforeEach(func() {
		body, err := os.ReadFile(compatibilityPolicyPath)
		Expect(err).NotTo(HaveOccurred())
		policy = string(body)
	})

	It("names every exported identifier of pkg/doctor and pkg/doctor/osfs under its own package, so nothing is public by accident (AC-9.4 draft, DR-19)", func() {
		Expect(unlistedExports(libraryRoot, policy)).To(BeEmpty())
	})

	When("a package exports a name its own section does not list", func() {
		DescribeTable("reports it, even when another package's section lists the name", func(rel, source, want string) {
			dir := GinkgoT().TempDir()
			plantFile(dir, rel, source)

			Expect(unlistedExports(dir, plantedPolicy)).To(ConsistOf(want))
		},
			Entry("a function listed only for pkg/doctor", "osfs/planted.go", "package osfs\nfunc Run() {}\n", "pkg/doctor/osfs Run"),
			Entry("a type listed only for osfs", "planted.go", "package doctor\ntype FS struct{}\n", "pkg/doctor FS"),
			Entry("a method", "osfs/planted.go", "package osfs\ntype FS struct{}\nfunc (FS) Walk() {}\n", "pkg/doctor/osfs Walk"),
			Entry("a constant", "planted.go", "package doctor\nconst Limit = 1\n", "pkg/doctor Limit"),
			Entry("a name only the section's prose mentions", "planted.go", "package doctor\nvar Paths = 1\n", "pkg/doctor Paths"),
		)
	})

	It("lists no name that its package does not export (DR-19)", func() {
		Expect(staleListings(libraryRoot, policy)).To(BeEmpty())
	})

	When("a section lists a name its package does not export", func() {
		It("reports it", func() {
			dir := GinkgoT().TempDir()
			plantFile(dir, "planted.go", "package doctor\nfunc Run() {}\ntype Report struct{}\n")
			plantFile(dir, "osfs/planted.go", "package osfs\ntype FS struct{}\n")

			Expect(staleListings(dir, plantedPolicy)).To(ConsistOf("pkg/doctor/osfs lists Open, which it does not export"))
		})
	})

	It("states that the package is pre-1.0 until the maintainer declares otherwise (AC-9.4 draft)", func() {
		Expect(policy).To(ContainSubstring("pre-1.0"))
	})

	It("names each surface it promises to keep stable (AC-9.4 draft)", func() {
		for _, surface := range []string{"Go API", "report fields", "rule ids", "fingerprints", "`blocking`", "`spec_version`"} {
			Expect(strings.ToLower(policy)).To(ContainSubstring(strings.ToLower(surface)))
		}
	})
})
