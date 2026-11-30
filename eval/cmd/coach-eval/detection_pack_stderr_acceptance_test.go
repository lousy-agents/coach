package main_test

import (
	"os"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// bannerCoach is detectionCoach with a line on its error output before each report, as a coach built with the eval
// override prints its banner (pkg/codesignal/rule_override_eval.go); its report is still the only thing on standard output.
func bannerCoach() string {
	path := filepath.Join(GinkgoT().TempDir(), "coach")
	script := "#!/bin/sh\nif [ \"$1\" = \"--version\" ]; then echo 'coach 9.9.9-canned'; exit 0; fi\n" +
		"echo 'coach: eval override active: {\"disable\":[]}' >&2\ncat report.json\nexit $(cat exit_code 2>/dev/null || echo 0)\n"
	Expect(os.WriteFile(path, []byte(script), 0o755)).To(Succeed())
	return path
}

var _ = Describe("coach-eval detection: a coach's error output is not part of its report (#785)", func() {
	It("scores a pack fixture from standard output alone when coach also writes to its error output", func() {
		pack := GinkgoT().TempDir()
		writeFixture(pack, "layer", layerExpect, variantFiles(reportOf(layerSignal), nil), variantFiles(reportOf(), nil))

		outcome := runDetectionPacks(bannerCoach(), pack)

		Expect(outcome.exitCode).To(Equal(0), outcome.stderr)
		table := decodeDetection(outcome.stdout)
		Expect(table.Fixtures[0].Variants).To(Equal(map[string]string{"bad": "pass", "good": "pass"}))
	})
})
