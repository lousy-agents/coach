package main_test

import (
	"os"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("coach-eval detection-selftest against a real coach (#785)", func() {
	var pack string

	BeforeEach(func() {
		pack = GinkgoT().TempDir()
		source := filepath.Join(repositoryRoot(), "eval", "fixtures", "antipatterns", "god-file")
		Expect(os.CopyFS(filepath.Join(pack, "god-file"), os.DirFS(source))).To(Succeed())
	})

	It("kills the disable and the lowered threshold of the branch-density rule on a coach built with the override tag", func() {
		outcome := runSelftest(nil, coachOverrideBinary(), pack)

		Expect(outcome.exitCode).To(Equal(0), outcome.stderr)
		Expect(outcomes(decodeSelftest(outcome.stdout))).To(Equal(map[string]string{
			"disable " + selftestBranchRule:         "killed",
			"lower " + selftestBranchRule + " to 3": "killed",
		}))
	})

	It("exits 2 on the coach built without the tag, which ignores the override: the release build cannot pass for the detector", func() {
		outcome := runSelftest(nil, coachBinary(), pack)

		Expect(outcome.exitCode).To(Equal(2), outcome.stdout)
		Expect(outcome.stderr).To(ContainSubstring("override is absent"))
	})
})
