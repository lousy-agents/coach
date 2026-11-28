package main

import (
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// #922 made security.toctou_check_then_act report a not-exist check followed by a create, and found two real races in
// Coach's own source; #932 removed them. This row analyses every non-test Go file of the tree, the detector's default
// scope, with the rule Coach ships, so a race of a shape that rule matches fails here wherever it is written, including
// in a file that did not exist when #932 landed. It measures what that detector can see and no more: a race held in a
// form it does not match passes. Test files are left out because the race detector makes the pass over all of them cost
// minutes; `coach codesignal --scope all` covers them.
var _ = Describe("no non-test Go file of Coach's own tree holds a shape the missing-then-create detector reports (#932)", func() {
	It("reports no security.toctou_check_then_act finding in any non-test Go file", func() {
		paths := productionGoFilesOfTree(filepath.Join("..", ".."))
		Expect(len(paths)).To(BeNumerically(">", 500), "sanity: the walk reached the tree's Go files")

		reported := toctouEvidenceIn(paths)

		Expect(reported).To(BeEmpty())
	})
})
