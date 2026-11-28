package codesignal_test

import (
	"context"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/pkg/codesignal"
	"github.com/lousy-agents/coach/pkg/semantics"
)

var _ = Describe("security.toctou_check_then_act for a missing-file check followed by a create (GitHub issue #922)", func() {
	When("a Go file checks that a path is missing and then creates it", func() {
		It("emits the signal carrying the atomic-create recommendation, not the exists-then-act one", func() {
			const source = `package files

import "os"

func Lock(path string) error {
	if _, err := os.Stat(path); os.IsNotExist(err) {
		f, err := os.Create(path)
		if err != nil {
			return err
		}
		return f.Close()
	}
	return os.ErrExist
}
`
			analyzer, err := semantics.NewAnalyzer(semantics.AnalyzerOptions{})
			Expect(err).NotTo(HaveOccurred())
			head, err := analyzer.AnalyzeBytes(context.Background(), semantics.FileInput{
				Path: "files/lock.go", Language: semantics.LanguageGo, Content: []byte(source),
			})
			Expect(err).NotTo(HaveOccurred())

			report := build(codesignal.Options{}, codesignal.Input{Files: []codesignal.FileChange{{
				Path: "files/lock.go", Status: "modified", Head: head,
			}}})

			signals := signalsByRule(report, "security.toctou_check_then_act")
			Expect(signals).To(HaveLen(1))
			Expect(signals[0].Subject).To(Equal("path"))
			Expect(signals[0].Recommendation).To(ContainSubstring("os.O_CREATE|os.O_EXCL|os.O_WRONLY"))
			Expect(signals[0].Recommendation).NotTo(ContainSubstring("ErrNotExist"))
		})
	})
})
