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

	It("names every exported identifier of pkg/doctor and pkg/doctor/osfs under its own package, so nothing is public by accident (AC-9.4, DR-19)", func() {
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

	When("a package that no other module can import exports a name", func() {
		It("asks for no listing", func() {
			dir := GinkgoT().TempDir()
			plantFile(dir, "internal/planted/planted.go", "package planted\nfunc Run() {}\n")

			Expect(unlistedExports(dir, plantedPolicy)).To(BeEmpty())
		})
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

	It("is final text, not a draft, and says the package is pre-1.0 until the maintainer declares otherwise (AC-9.4)", func() {
		Expect(strings.ToLower(policy)).NotTo(ContainSubstring("draft"))
		Expect(policy).To(ContainSubstring("pre-1.0 until the maintainer declares otherwise"))
	})

	It("holds no label of this project's own records, and links each issue it names", func() {
		Expect(policy).NotTo(MatchRegexp(internalLabel))
		Expect(policy).NotTo(MatchRegexp(`(^|[^\[])#[0-9]+`))
	})

	It("tells a reader which version the rule pages describe, and which schema a report needs", func() {
		Expect(policy).To(ContainSubstring(newestRulesLine[:strings.Index(newestRulesLine, "open this page")]))
		Expect(policy).To(ContainSubstring("Validate a report with the schema for its own `spec_version`; an older schema refuses newer reports by design."))
	})

	DescribeTable("says, for each surface, which versions it is stable across (AC-9.4)", func(surface, version string) {
		Expect(policyPromises(policy)).To(HaveKeyWithValue(surface, HavePrefix(version)))
	},
		Entry(nil, "Go API", "The module's major version"),
		Entry(nil, "Report fields", "`spec_version` major"),
		Entry(nil, "Notice codes, reasons and `complete`", "`spec_version` major"),
		Entry(nil, "Rule ids", "`spec_version` major"),
		Entry(nil, "Fingerprints and ids of findings", "`spec_version` major"),
		Entry(nil, "`severity` and `blocking`", "`spec_version` major"),
		Entry(nil, "The report's JSON Schema", "One `spec_version`"),
	)
})
