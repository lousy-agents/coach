package main

import (
	"os"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/pkg/semantics"
)

// The tree-wide toctou spec is only as strong as its per-file step: a file it cannot read or analyse has to fail the
// spec, and a file it can analyse has to report exactly the findings the detector makes. The live tree takes none of the
// failing branches, so these rows feed the step files that do.
var _ = Describe("the per-file step of the tree-wide toctou spec", func() {
	var analyzer *semantics.Analyzer

	BeforeEach(func() {
		var err error
		analyzer, err = semantics.NewAnalyzer(semantics.AnalyzerOptions{})
		Expect(err).NotTo(HaveOccurred())
	})

	writeGo := func(source string) string {
		path := filepath.Join(GinkgoT().TempDir(), "file.go")
		Expect(os.WriteFile(path, []byte(source), 0o600)).To(Succeed())
		return path
	}

	It("reports a file whose syntax the analyser rejects, so it cannot hide a race", func() {
		path := writeGo("package broken\n\nfunc (\n")

		Expect(toctouEvidenceOf(analyzer, path)).To(ConsistOf(ContainSubstring(path + ": not analysed: ")))
	})

	It("reports a path that cannot be read, so it cannot hide a race", func() {
		path := filepath.Join(GinkgoT().TempDir(), "missing.go")

		Expect(toctouEvidenceOf(analyzer, path)).To(ConsistOf(ContainSubstring(path + ": not analysed: ")))
	})

	It("reports the evidence of a missing-then-create race", func() {
		path := writeGo("package racy\n\nimport \"os\"\n\nfunc F(p string) error {\n\tif _, err := os.Stat(p); os.IsNotExist(err) {\n\t\t_, err = os.Create(p)\n\t\treturn err\n\t}\n\treturn nil\n}\n")

		Expect(toctouEvidenceOf(analyzer, path)).To(ConsistOf(path + ": os.Stat(p) ... os.Create(p)"))
	})

	It("reports nothing for a file with no such race", func() {
		path := writeGo("package clean\n\nimport \"os\"\n\nfunc F(p string) error {\n\t_, err := os.OpenFile(p, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)\n\treturn err\n}\n")

		Expect(toctouEvidenceOf(analyzer, path)).To(BeEmpty())
	})
})
