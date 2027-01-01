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
	answered := func(labeller, batch int, text string) map[string]any {
		return map[string]any{"schema_version": "1", "labeller": labeller, "batch": batch, "answer": text}
	}
	BeforeEach(func() {
		records, labels = GinkgoT().TempDir(), GinkgoT().TempDir()
		Expect(os.CopyFS(records, os.DirFS("testdata/records"))).To(Succeed())
		write(labels, "sample.json", map[string]any{"schema_version": "1", "seed": "s", "records": []string{"block-1.blind.study_prompt.1.1"}, "findings": []reviewlabels.Drawn{
			{ID: "f01", Record: "block-1.blind.study_prompt.1.1", Position: 1}, {ID: "f02", Record: "block-1.blind.study_prompt.1.1", Position: 2},
		}})
	})

	It("prints the errors from the stored records, grades and answers (R43)", func() {
		write(labels, "1.1.json", answered(1, 1, `{"finding": "f01", "problem": "p3"}`))
		write(labels, "1.2.json", answered(1, 2, `{"finding": "f02", "problem": null}`))
		write(labels, "2.1.json", answered(2, 1, answer("p3", "")))

		code, stdout, stderr := run()

		Expect(stderr).To(BeEmpty())
		Expect(code).To(Equal(reviewlabels.CommandOK))
		Expect(stdout).To(MatchJSON(`{"labelled": 2, "disagreed": 0, "arms": {"blind": {"wrong_match": 0, "missed_match": 0}}}`))
	})

	It("refuses anything but two labellers (R43)", func() {
		write(labels, "1.1.json", answered(1, 1, answer("p3", "")))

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

	DescribeTable("refuses records that are not all there (R43)",
		func(spoil func(), named string) {
			write(labels, "1.1.json", answered(1, 1, answer("p3", "")))
			write(labels, "2.1.json", answered(2, 1, answer("p3", "")))
			spoil()

			code, _, stderr := run()

			Expect(code).To(Equal(reviewlabels.CommandInput))
			Expect(stderr).To(ContainSubstring(named))
		},
		Entry("a record that was held back elsewhere", func() { write(records, "block-2.blind.study_prompt.1.1.held.json", map[string]any{}) }, "block-2.blind.study_prompt.1.1"),
		Entry("an answer that was held back elsewhere", func() { write(labels, "2.2.held.json", map[string]any{}) }, "2.2"),
		Entry("grades of another version of the record", func() {
			path := filepath.Join(records, "block-1.blind.study_prompt.1.1.json")
			data, err := os.ReadFile(path)
			Expect(err).NotTo(HaveOccurred())
			Expect(os.WriteFile(path, append(data, '\n'), 0o644)).To(Succeed())
		}, "another version"),
	)

	It("needs every directory (R43)", func() {
		var stdout, stderr bytes.Buffer
		Expect(reviewlabels.Command([]string{"--records", records, "--labels", labels}, &stdout, &stderr)).To(Equal(reviewlabels.CommandInput))
		Expect(stderr.String()).To(ContainSubstring("--held"))
	})
})
