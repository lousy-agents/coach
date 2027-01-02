package reviewrun_test

import (
	"context"
	"path/filepath"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrecords"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrun"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewtasks"
)

var _ = Describe("A session of one cell, a model with or without the project's rules", func() {
	runCell := func(task reviewtasks.Task, cell string, repeat int) (*block, map[string]reviewrecords.Record) {
		GinkgoHelper()
		b := newBlock(newDiligent().work)
		b.settings.Arms = []string{"coach_hook"}
		b.settings.Prompts = reviewrun.Prompts{"author": "WITH the rules. {{request}}", "author-without-rules": "ALONE. {{request}}"}
		records := map[string]reviewrecords.Record{}
		Expect(reviewrun.Run(context.Background(), b.settings, b.sandbox, reviewrun.Block{Task: task, Attempt: 1, Cell: cell, Repeat: repeat},
			func(reviewrun.Limits) {}, func(record reviewrecords.Record) error {
				records[record.Step] = record
				_, err := reviewrecords.Encode(record)
				return err
			})).To(Succeed())
		return b, records
	}
	sample := func() reviewtasks.Task {
		GinkgoHelper()
		task, err := reviewtasks.Load(filepath.Join("..", "..", "..", "fixtures", "review", "go", "go-01"))
		Expect(err).NotTo(HaveOccurred())
		return task
	}

	It("names its cell and repeat in its records, so that none replaces another (R63)", func() {
		_, records := runCell(sample(), "sonnet-medium_rules", 3)
		Expect(records).To(HaveKey("author_with_hook"))
		for _, record := range records {
			Expect(record.BlockID).To(Equal("go-01_sonnet-medium_rules"))
			Expect(record.Repeat).To(Equal(3))
			Expect(record.Task.ID).To(Equal("go-01"))
			Expect(record.Task.Rules).To(BeEmpty())
		}
	})

	It("tells an agent without rules nothing of them, and the record says so (R63)", func() {
		with, _ := runCell(sample(), "opus-high_rules", 1)
		without, records := runCell(sample().WithoutRules(), "opus-high_no-rules", 1)
		Expect(with.sandbox.visits[0].prompt).To(HavePrefix("WITH"))
		Expect(without.sandbox.visits[0].prompt).To(HavePrefix("ALONE"))
		for _, record := range records {
			Expect(record.Task.Rules).To(Equal("absent"))
		}
		tree, err := reviewrun.StartTree(context.Background(), sample().WithoutRules())
		Expect(err).NotTo(HaveOccurred())
		Expect(records["author_with_hook"].Task.SHA256).NotTo(BeEmpty())
		Expect(tree).NotTo(BeEmpty())
	})

	It("needs no prompt that its steps do not use (R63)", func() {
		prompts, err := reviewrun.LoadPrompts(filepath.Join("..", "..", "..", "..", "docs", "evaluation", "model-study", "prompts"))
		Expect(err).NotTo(HaveOccurred())
		Expect(prompts).To(HaveLen(2))
		first, err := reviewrun.LoadPrompts(realPrompts())
		Expect(err).NotTo(HaveOccurred())
		Expect(prompts["author"]).To(Equal(first["author"]), "the first study's prompt, so that the two can be read side by side")
		Expect(prompts["author-without-rules"]).NotTo(ContainSubstring("rules"))
		sentence := "Read CLAUDE.md and docs/engineering-rules.md first, and follow them."
		Expect(prompts["author-without-rules"]).To(Equal(strings.Replace(prompts["author"], sentence, "Read CLAUDE.md first, and follow it.", 1)))
	})
})
