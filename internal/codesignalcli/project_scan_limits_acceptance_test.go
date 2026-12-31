package codesignalcli

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("the production limits of project analysis (#1498)", func() {
	It("bounds Go module discovery apart from Go source (SCAN-3)", func() {
		Expect(goProjectBudgets.MaxManifestFiles).To(Equal(5000))
		Expect(goProjectBudgets.MaxManifestBytes).To(Equal(int64(50 << 20)))
		Expect(goProjectBudgets.MaxWalkEntries).To(Equal(500000))
		Expect(goProjectBudgets.MaxInputFiles).To(Equal(5000))
		Expect(goProjectBudgets.MaxInputBytes).To(Equal(int64(50 << 20)))
	})

	It("does not advertise a working-set limit, which nothing enforces", func() {
		Expect(goProjectBudgets.MaxWorkingSetBytes).To(BeZero())
	})

	It("keeps TypeScript's limits when Go's change", func() {
		original := goProjectBudgets
		DeferCleanup(func() { goProjectBudgets = original })
		goProjectBudgets.MaxInputFiles = 1

		Expect(tsProjectBudgets.MaxInputFiles).To(Equal(5000))
		Expect(tsProjectBudgets.MaxInputBytes).To(Equal(int64(50 << 20)))
	})
})
