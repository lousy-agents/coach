package doctor_test

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("the library's Go version and platform support", func() {
	It("lives in coach's main module and carries no build constraint, so it builds wherever coach's go.mod does (AC-1.8, D-1, DR-16)", func() {
		Expect(buildViolations(libraryRoot)).To(BeEmpty())
	})

	When("a planted file or module would narrow where the library builds", func() {
		DescribeTable("reports it", func(rel, source, want string) {
			dir := GinkgoT().TempDir()
			plantFile(dir, rel, source)

			Expect(buildViolations(dir)).To(ContainElement(want))
		},
			Entry("a platform constraint", "planted.go", "//go:build windows\n\npackage doctor\n", "planted.go carries a build constraint"),
			Entry("a Go version newer than go.mod", "planted.go", "//go:build go1.27\n\npackage doctor\n", "planted.go carries a build constraint"),
			Entry("an old-style constraint", "planted.go", "// +build linux\n\npackage doctor\n", "planted.go carries a build constraint"),
			Entry("a Windows file name", "planted_windows.go", "package doctor\n", "planted_windows.go builds only on some platforms"),
			Entry("a Linux file name", "planted_linux.go", "package doctor\n", "planted_linux.go builds only on some platforms"),
			Entry("a macOS file name", "planted_darwin.go", "package doctor\n", "planted_darwin.go builds only on some platforms"),
			Entry("a js file name", "planted_js.go", "package doctor\n", "planted_js.go builds only on some platforms"),
			Entry("a nested module", "rules/go.mod", "module example.com/rules\n", "rules/go.mod makes a separate module"),
		)
	})

	When("a test file carries a build constraint", func() {
		It("does not report it, because tests do not ship", func() {
			dir := GinkgoT().TempDir()
			plantFile(dir, "planted_test.go", "//go:build linux\n\npackage doctor_test\n")

			Expect(buildViolations(dir)).To(BeEmpty())
		})
	})
})
