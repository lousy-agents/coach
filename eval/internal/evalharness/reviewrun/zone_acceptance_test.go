package reviewrun_test

import (
	"context"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrun"
)

var _ = Describe("On a computer whose clock is not in UTC", func() {
	inCentralTime := func(b *block) *block {
		now := b.settings.Now
		b.settings.Now = func() time.Time { return now().In(time.FixedZone("CST", -6*60*60)) }
		return b
	}

	It("every step's record fits the schema, with its times in UTC (R59)", func() {
		b := inCentralTime(newBlock(newDiligent().work)).run()
		Expect(b.err).NotTo(HaveOccurred())
		Expect(b.records).NotTo(BeEmpty())
		for _, record := range b.records {
			Expect(record.StartedAt.Location()).To(Equal(time.UTC))
			Expect(record.EndedAt.Location()).To(Equal(time.UTC))
		}
	})

	It("a labelling answer has its times in UTC (R59)", func() {
		b := inCentralTime(newBlock(nil))
		box := &labelBox{events: `{"type":"result","subtype":"success","is_error":false,"result":"f01"}` + "\n"}
		answer, err := reviewrun.Label(context.Background(), b.settings, box, "WHICH PROBLEM", func(reviewrun.Limits) {})
		Expect(err).NotTo(HaveOccurred())
		Expect(answer.StartedAt.Location()).To(Equal(time.UTC))
		Expect(answer.EndedAt.Location()).To(Equal(time.UTC))
	})
})
