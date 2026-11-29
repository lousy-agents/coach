package main

import (
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// Coach's own tree is held to the rule it ships: every non-test Go file, the detector's default scope, is analysed, so a
// race of a shape that rule matches fails here wherever it is written. It measures what that detector can see and no
// more: a race held in a form it does not match passes. Test files are left out because the race detector makes the
// pass over all of them cost minutes; `coach codesignal --scope all` covers them.
var _ = Describe("no non-test Go file of Coach's own tree holds a shape the missing-then-create detector reports (#932)", func() {
	It("reports no security.toctou_check_then_act finding in any non-test Go file", func() {
		paths, err := productionGoFilesOfTree(filepath.Join("..", ".."))
		Expect(err).NotTo(HaveOccurred())
		Expect(len(paths)).To(BeNumerically(">", 500), "sanity: the walk reached the tree's Go files")

		reported := toctouEvidenceIn(paths)

		Expect(reported).To(BeEmpty())
	})
})
