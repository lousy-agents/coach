package validationtasks

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("doctor-windows-vet wiring (consensus panel Q17)", func() {
	When("osfs translates Windows link text that no Linux run exercises", func() {
		It("has a task that compiles and vets pkg/doctor and its tests for Windows, and the required verify job runs it", func() {
			body := taskBody(readRepoText("mise.toml"), "doctor-windows-vet")
			Expect(body).To(ContainSubstring("GOOS=windows go vet ./pkg/doctor/..."),
				"vet compiles the tests too, so a Windows-only break in osfs or its specs fails here")
			Expect(jobBody(readRepoText(".github/workflows/ci.yml"), "verify")).To(ContainSubstring("mise run doctor-windows-vet"),
				"a task no job runs never gates a merge")
		})
	})
})
