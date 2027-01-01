package reviewlabels_test

import (
	"fmt"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewlabels"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrecords"
)

// graded is a blind record with the planted problems p1 to p4 and one finding per mark: a problem's ID, or "" for a
// finding that matched none.
func graded(marks ...string) (reviewrecords.Record, reviewrecords.Grades) {
	reviewer := "study_prompt"
	record := reviewrecords.Record{BlockID: "b", Step: "blind", Reviewer: &reviewer, Repeat: 1, Attempt: 1}
	grades := reviewrecords.Grades{Record: record.Name(), Grading: 1}
	for _, id := range []string{"p1", "p2", "p3", "p4"} {
		grades.Problems = append(grades.Problems, reviewrecords.Problem{ID: id})
	}
	for i, problem := range marks {
		mark := reviewrecords.FindingMark{Position: i + 1, Mark: "unconfirmed"}
		if problem != "" {
			mark.Mark, mark.Problem = "matched", &problem
		}
		grades.Findings = append(grades.Findings, mark)
	}
	return record, grades
}

// answer writes the labels as a labeller does, in the order of the drawn findings.
func answer(problems ...string) string {
	lines := []string{}
	for i, problem := range problems {
		value := "null"
		if problem != "" {
			value = `"` + problem + `"`
		}
		lines = append(lines, fmt.Sprintf(`{"finding": "f%02d", "problem": %s}`, i+1, value))
	}
	return strings.Join(lines, "\n")
}

func keyOf(record reviewrecords.Record, positions ...int) reviewlabels.SampleKey {
	key := reviewlabels.SampleKey{SchemaVersion: "1", Seed: "seed"}
	for i, position := range positions {
		key.Findings = append(key.Findings, reviewlabels.Drawn{ID: fmt.Sprintf("f%02d", i+1), Record: record.Name(), Position: position})
	}
	return key
}

var _ = Describe("the matcher's error on labelled findings", func() {
	compare := func(key reviewlabels.SampleKey, record reviewrecords.Record, grades reviewrecords.Grades, first, second string) reviewlabels.MatcherErrors {
		GinkgoHelper()
		got, err := reviewlabels.Compare(key, []reviewrecords.Record{record}, []reviewrecords.Grades{grades}, [2]string{first, second})
		Expect(err).NotTo(HaveOccurred())
		return got
	}

	It("counts a match that names no problem or another one as wrong (R43)", func() {
		record, grades := graded("p1", "p1", "p2", "p2", "")
		labels := answer("p1", "", "p3", "p2", "")

		got := compare(keyOf(record, 1, 2, 3, 4, 5), record, grades, labels, labels)

		Expect(got).To(Equal(reviewlabels.MatcherErrors{Labelled: 5, Arms: map[string]reviewlabels.ArmError{"blind": {WrongMatch: 0.5}}}))
	})

	It("scales the missed matches up from the labelled findings to all unmatched ones (R43)", func() {
		record, grades := graded("p1", "", "", "", "", "", "")
		labels := answer("p1", "p3", "", "")

		got := compare(keyOf(record, 1, 2, 3, 4), record, grades, labels, labels)

		Expect(got.Arms["blind"].MissedMatch).To(BeNumerically("~", 1*(6.0/3)/3, 1e-9), "1 of 3 labelled, 6 unmatched, 3 problems missed")
	})

	It("does not count a missed match for a problem that another finding matched (R43)", func() {
		record, grades := graded("p1", "")
		labels := answer("p1", "p1")

		Expect(compare(keyOf(record, 1, 2), record, grades, labels, labels).Arms["blind"].MissedMatch).To(BeZero())
	})

	It("is at most 1 (R43)", func() {
		record, grades := graded("p1", "", "", "", "", "", "", "")
		labels := answer("p1", "p3")

		Expect(compare(keyOf(record, 1, 2), record, grades, labels, labels).Arms["blind"].MissedMatch).To(Equal(1.0))
	})

	It("uses only findings on which both labellers agree, and counts the others (R43)", func() {
		record, grades := graded("p1", "p2", "")

		got := compare(keyOf(record, 1, 2, 3), record, grades, answer("p1", "p2", ""), answer("p1", "", ""))

		Expect(got).To(Equal(reviewlabels.MatcherErrors{Labelled: 3, Disagreed: 1, Arms: map[string]reviewlabels.ArmError{"blind": {}}}))
	})

	It("does not count a finding that a labeller left out or answered with an unknown problem (R43)", func() {
		record, grades := graded("p1", "p2", "")

		got := compare(keyOf(record, 1, 2, 3), record, grades, "Here are my answers:\n"+answer("p1", "p9", ""), answer("p1", "p2"))

		Expect(got.Labelled).To(Equal(1))
	})

	It("leaves out an arm with nothing to divide by (R43)", func() {
		record, grades := graded("p1", "p2")
		labels := answer("p1", "p2")

		Expect(compare(keyOf(record, 1, 2), record, grades, labels, labels).Arms).To(BeEmpty())
	})

	It("refuses a drawn finding without grades (R43)", func() {
		record, _ := graded("p1")

		_, err := reviewlabels.Compare(keyOf(record, 1), []reviewrecords.Record{record}, nil, [2]string{answer("p1"), answer("p1")})

		Expect(err).To(MatchError(ContainSubstring(record.Name())))
	})
})
