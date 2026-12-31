package reviewrecords_test

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrecords"
)

var _ = Describe("the grades of a raw record", func() {
	It("mark a finding as matched, pre-existing or unconfirmed, and read back unchanged (R16)", func() {
		data, err := reviewrecords.EncodeGrades(gradesFor())
		Expect(err).NotTo(HaveOccurred())

		Expect(reviewrecords.DecodeGrades(data)).To(Equal(gradesFor()))
	})

	DescribeTable("that break the format are refused, naming the place (R16)", func(edit func(document), place string) {
		_, err := reviewrecords.DecodeGrades(editedJSON(reviewrecords.EncodeGrades(gradesFor()))(edit))

		Expect(err).To(MatchError(ContainSubstring(place)))
	},
		Entry("a mark the study does not have", func(d document) { at(d, "findings", 2)["mark"] = "false_alarm" }, "mark"),
		Entry("a match without its problem", func(d document) { at(d, "findings", 0)["problem"] = nil }, "findings/0/problem"),
		Entry("a match with a problem that was not planted", func(d document) { at(d, "findings", 0)["problem"] = "p9" }, "findings[0].problem"),
		Entry("a pre-existing finding credited with a planted problem", func(d document) {
			at(d, "findings", 1)["problem"] = "p1"
		}, "findings/1/problem"),
		Entry("one problem listed twice", func(d document) {
			d["problems"] = append(d["problems"].([]any), at(d, "problems", 0))
		}, "problems[1]"),
		Entry("a problem not judged at the end", func(d document) { delete(at(d, "problems", 0, "present"), "end") }, "end"),
		Entry("no hash of the record they grade", func(d document) { delete(d, "record_sha256") }, "record_sha256"),
	)

	It("are written beside the record, and a new grading beside the old one (R16)", func() {
		store := newStore()
		first, second := gradesFor(), gradesFor()
		second.Grading = 2

		one, err := store.WriteGrades(first)
		Expect(err).NotTo(HaveOccurred())
		two, err := store.WriteGrades(second)
		Expect(err).NotTo(HaveOccurred())

		Expect(one.Path).To(HaveSuffix("committed/go-007.blind.study_prompt.1.1.grades.1.json"))
		Expect(two.Path).To(HaveSuffix("committed/go-007.blind.study_prompt.1.1.grades.2.json"))
	})

	It("are held back like a record (R17)", func() {
		grades := gradesFor()
		grades.IntegrityFlags = []string{"read /home/sample/key"}

		receipt, err := newStore().WriteGrades(grades)

		Expect(err).NotTo(HaveOccurred())
		Expect(receipt.HeldBack).To(ConsistOf(reviewrecords.Hit{Kind: "home_path", Path: "/integrity_flags/0"}))
	})
})
