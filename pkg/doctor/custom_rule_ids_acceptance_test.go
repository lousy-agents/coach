package doctor_test

import (
	"context"
	"strings"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Custom rule ids (AC-7.2, DR-12)", func() {
	expectRefused := func(rules []doctor.Rule, want string) {
		report, err := doctor.Run(context.Background(), doctor.Input{FS: fstest.MapFS{}, Rules: rules})

		Expect(err).To(MatchError(doctor.ErrInvalidInput))
		Expect(err.Error()).To(Equal(want))
		Expect(report).To(Equal(doctor.Report{}))
	}

	When("a rule's id is namespace/name outside doctor/", func() {
		DescribeTable("runs the rule",
			func(id string) {
				report := runOnce(doctor.Input{FS: fstest.MapFS{}, Rules: []doctor.Rule{fakeRule{id: id}}})

				Expect(report.Complete).To(BeTrue())
			},
			Entry("lower-case segments", "acme/check"),
			Entry("more than two segments, as an ESLint plugin's rules have", "acme/style/no-var"),
			Entry("digits, dots, dashes and underscores, and a camelCase name as Biome uses", "acme2/v1.no_bad-thing.camelCase"),
			Entry("a namespace that only starts like doctor", "doctors/check"),
			Entry("doctor as a later segment", "acme/doctor"),
			Entry("128 bytes", "acme/"+strings.Repeat("a", 123)),
		)
	})

	When("a rule's id is in the doctor/ namespace", func() {
		DescribeTable("returns an invalid-input error naming the rule by its index, and no report, so a custom finding can never pass for a built-in one",
			func(id string) {
				expectRefused([]doctor.Rule{fakeRule{id: "acme/check"}, fakeRule{id: id}}, "doctor: invalid input: Input.Rules[1]: its id is in the doctor namespace")
			},
			Entry("a built-in rule's own id", "doctor/missing-claude-md"),
			Entry("a new name under doctor/", "doctor/check"),
			Entry("doctor/ in another case, which reads as the built-in namespace", "Doctor/check"),
			Entry("doctor/ in capitals", "DOCTOR/check"),
		)
	})

	When("a rule's id is not namespace/name", func() {
		DescribeTable("returns an invalid-input error naming the rule by its index, and no report (consensus panel round 17, Q4)",
			func(id string) {
				expectRefused([]doctor.Rule{fakeRule{id: id}}, "doctor: invalid input: Input.Rules[0]: its id is not namespace/name")
			},
			Entry("empty", ""),
			Entry("no namespace", "check"),
			Entry("an empty name", "acme/"),
			Entry("an empty namespace", "/check"),
			Entry("an empty segment between two", "acme//check"),
			Entry("a space", "acme/no check"),
			Entry("a colon, which separates a finding id's parts", "acme/a:b"),
			Entry("a segment that starts with a dot", "acme/.check"),
			Entry("a segment that starts with a dash", "acme/-check"),
			Entry("a letter outside ASCII", "acme/chéck"),
			Entry("invalid UTF-8", "acme/\xff"),
			Entry("more than 128 bytes", "acme/"+strings.Repeat("a", 124)),
		)
	})

	When("two rules have one id", func() {
		It("returns an invalid-input error naming both rules by their index, and no report, since findings and notices name a rule by its id", func() {
			expectRefused([]doctor.Rule{fakeRule{id: "acme/check"}, fakeRule{id: "acme/other"}, fakeRule{id: "acme/check"}},
				"doctor: invalid input: Input.Rules[0] and Input.Rules[2] have one id")
		})

		It("runs rules whose ids differ only in case, since ids are compared as bytes (DR-5)", func() {
			report := runOnce(doctor.Input{FS: fstest.MapFS{}, Rules: []doctor.Rule{fakeRule{id: "acme/check"}, fakeRule{id: "acme/Check"}}})

			Expect(report.Complete).To(BeTrue())
		})
	})

	When("a rule is nil", func() {
		It("returns an invalid-input error naming the rule by its index, and no report", func() {
			expectRefused([]doctor.Rule{fakeRule{id: "acme/check"}, nil}, "doctor: invalid input: Input.Rules[1] is nil")
		})
	})

	When("a rule panics when asked its id", func() {
		It("returns an invalid-input error naming the rule by its index and no report, holding nothing of the panic", func() {
			expectRefused([]doctor.Rule{panickingIDRule{}}, "doctor: invalid input: Input.Rules[0] panicked in ID")
		})
	})

	When("the context was cancelled and a rule's id is invalid", func() {
		It("refuses the input before it looks at the context, as for any other invalid input", func() {
			_, err := doctor.Run(cancelledContext(), doctor.Input{FS: fstest.MapFS{}, Rules: []doctor.Rule{fakeRule{id: "doctor/x"}}})

			Expect(err).To(MatchError(doctor.ErrInvalidInput))
		})
	})

	When("a rule's id changes between calls", func() {
		It("asks the id once, so its findings and notices all carry the id the run validated", func() {
			rule := &changingIDRule{}
			report := runOnce(doctor.Input{FS: fstest.MapFS{"a.md": file("")}, Rules: []doctor.Rule{rule}})

			Expect(rule.calls).To(Equal(1))
			Expect(report.Findings).To(HaveLen(1))
			Expect(report.Findings[0].RuleID).To(Equal("acme/first"))
		})
	})
})

// changingIDRule gives a different id each time it is asked, against the Rule contract.
type changingIDRule struct{ calls int }

func (r *changingIDRule) ID() string {
	r.calls++
	if r.calls == 1 {
		return "acme/first"
	}
	return "doctor/later"
}

func (r *changingIDRule) Check(context.Context, doctor.RuleInput) ([]doctor.Finding, error) {
	return []doctor.Finding{customFinding("a.md")}, nil
}
