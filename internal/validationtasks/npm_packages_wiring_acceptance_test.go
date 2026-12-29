package validationtasks

import (
	"os"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("npm package validation", func() {
	var toml string

	BeforeEach(func() {
		raw, err := os.ReadFile(filepath.Join("..", "..", "mise.toml"))
		Expect(err).NotTo(HaveOccurred())
		toml = string(raw)
	})

	When("the npm launcher or packing script changes", func() {
		It("has a task that turns the package specs on, because a plain go test skips them", func() {
			body := taskBody(toml, "npm-packages-acceptance")

			Expect(body).To(ContainSubstring(`run = "go test -count=1 ./internal/npmpackages -run '^TestNpmPackagesAcceptance$' -ginkgo.fail-on-empty"`),
				"without -count=1, Go replays an old pass after an edit to the JavaScript, which it does not track")
			Expect(body).To(ContainSubstring(`COACH_NPM_PACKAGES_ACCEPTANCE = "1"`))
		})

		It("runs in the JS job, which has both Go and Node", func() {
			Expect(taskBody(toml, "js-ci")).To(ContainSubstring("npm-packages-acceptance"))
		})
	})
})
