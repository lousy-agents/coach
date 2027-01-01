package reviewlabels_test

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewlabels"
)

var _ = Describe("coach-eval review-matcher-errors", func() {
	var records, labels string
	write := func(dir, name string, content any) {
		GinkgoHelper()
		data, err := json.Marshal(content)
		Expect(err).NotTo(HaveOccurred())
		Expect(os.WriteFile(filepath.Join(dir, name), data, 0o644)).To(Succeed())
	}
	run := func() (int, string, string) {
		var stdout, stderr bytes.Buffer
		code := reviewlabels.Command([]string{"--records", records, "--held", GinkgoT().TempDir(), "--labels", labels}, &stdout, &stderr)
		return code, stdout.String(), stderr.String()
	}
	answered := func(labeller string, batch int, text string) map[string]any {
		return map[string]any{"schema_version": "1", "labeller": labeller, "batch": batch, "answer": text}
	}
	BeforeEach(func() {
		records, labels = GinkgoT().TempDir(), GinkgoT().TempDir()
		Expect(os.CopyFS(records, os.DirFS("testdata/records"))).To(Succeed())
		write(labels, "sample.json", map[string]any{"schema_version": "1", "seed": "s", "findings": []reviewlabels.Drawn{
			{ID: "f01", Record: "block-1.blind.study_prompt.1.1", Position: 1}, {ID: "f02", Record: "block-1.blind.study_prompt.1.1", Position: 2},
		}})
	})

	It("prints the errors from the stored records, grades and answers (R43)", func() {
		write(labels, "one.1.json", answered("one", 1, `{"finding": "f01", "problem": "p3"}`))
		write(labels, "one.2.json", answered("one", 2, `{"finding": "f02", "problem": null}`))
		write(labels, "two.1.json", answered("two", 1, answer("p3", "")))

		code, stdout, stderr := run()

		Expect(stderr).To(BeEmpty())
		Expect(code).To(Equal(reviewlabels.CommandOK))
		Expect(stdout).To(MatchJSON(`{"labelled": 2, "disagreed": 0, "arms": {"blind": {"wrong_match": 0, "missed_match": 0}}}`))
	})

	It("refuses anything but two labellers (R43)", func() {
		write(labels, "one.1.json", answered("one", 1, answer("p3", "")))

		code, _, stderr := run()

		Expect(code).To(Equal(reviewlabels.CommandInput))
		Expect(stderr).To(ContainSubstring("two labellers"))
	})

	It("refuses a directory without a sample (R43)", func() {
		Expect(os.Remove(filepath.Join(labels, "sample.json"))).To(Succeed())

		code, _, stderr := run()

		Expect(code).To(Equal(reviewlabels.CommandInput))
		Expect(stderr).To(ContainSubstring("sample.json"))
	})
})
