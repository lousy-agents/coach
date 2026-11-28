package main

import (
	"context"
	"os"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/pkg/semantics"
)

// #922 made security.toctou_check_then_act report a not-exist check followed by a create. It found two real races in
// Coach's own source; #932 removed them. These rows hold Coach's own tree to the rule it ships, so a new one fails here.
var _ = Describe("Coach's own source holds no 'missing, then create' race (#932)", func() {
	DescribeTable("the toctou rule reports nothing in",
		func(relative string) {
			source, err := os.ReadFile(filepath.Join("..", "..", relative))
			Expect(err).NotTo(HaveOccurred())
			analyzer, err := semantics.NewAnalyzer(semantics.AnalyzerOptions{})
			Expect(err).NotTo(HaveOccurred())

			result, err := analyzer.AnalyzeBytes(context.Background(), semantics.FileInput{
				Path: relative, Language: semantics.LanguageGo, Content: source,
			})

			Expect(err).NotTo(HaveOccurred())
			for _, finding := range result.Findings {
				Expect(finding.Kind).NotTo(Equal("toctou_check_then_act"), "%s: %s", relative, finding.Evidence)
			}
		},
		Entry("the CI environment's cache root", "cmd/acceptance-ci-env/base_dir.go"),
		Entry("the default suggested-config directory", "internal/codesignalcli/configauthoring/output_path.go"),
	)
})
