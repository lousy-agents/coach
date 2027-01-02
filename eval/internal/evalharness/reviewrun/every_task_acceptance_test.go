package reviewrun_test

import (
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// A record that does not fit the schema is never stored, and its block fails however often it runs. So every task of
// the study goes through a block here, and not one sample.
var _ = Describe("Every task of the study", func() {
	files, err := filepath.Glob(filepath.Join("..", "..", "..", "fixtures", "review", "*", "*", "task.json"))

	It("is among the tasks that are tried here (R61)", func() {
		Expect(err).NotTo(HaveOccurred())
		Expect(len(files)).To(BeNumerically(">=", 26))
	})

	for _, file := range files {
		dir := filepath.Dir(file)
		It("gives records that fit the schema in every step, also "+filepath.Base(dir)+" (R61)", func() {
			b := newBlock(newDiligent().work).runTask(dir)
			Expect(b.err).NotTo(HaveOccurred())
			Expect(b.records).To(HaveKey("author"))
			for _, record := range b.records {
				Expect(record.Task.Source).NotTo(BeEmpty())
			}
		})
	}
})
