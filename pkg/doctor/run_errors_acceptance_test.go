package doctor_test

import (
	"context"
	"errors"
	"io/fs"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// invalidRootFS calls its own root invalid, with an error whose text names a host path.
type invalidRootFS struct{ fstest.MapFS }

func (invalidRootFS) ReadDir(string) ([]fs.DirEntry, error) {
	return nil, &fs.PathError{Op: "readdir", Path: "/home/" + canary, Err: fs.ErrInvalid}
}

var _ = Describe("doctor.Run's errors hold only fixed reasons, with no host data (consensus panel Q18b)", func() {
	DescribeTable("returns ErrInvalidInput with one fixed reason for an Input it cannot run",
		func(in doctor.Input, want string) {
			report, err := doctor.Run(context.Background(), in)

			Expect(err).To(MatchError(doctor.ErrInvalidInput))
			Expect(err.Error()).To(Equal(want))
			Expect(report).To(Equal(doctor.Report{}))
		},
		Entry("a nil FS", doctor.Input{}, "doctor: invalid input: FS is nil"),
		Entry("a nil custom rule", doctor.Input{FS: fstest.MapFS{}, Rules: []doctor.Rule{nil}}, "doctor: invalid input: Input.Rules[0] is nil"),
		Entry("a custom rule id that is not namespace/name", doctor.Input{FS: fstest.MapFS{}, Rules: []doctor.Rule{namedRule("check")}}, "doctor: invalid input: Input.Rules[0]: its id is not namespace/name"),
		Entry("a custom rule id in the doctor namespace", doctor.Input{FS: fstest.MapFS{}, Rules: []doctor.Rule{namedRule("doctor/check")}}, "doctor: invalid input: Input.Rules[0]: its id is in the doctor namespace"),
		Entry("two custom rules with one id", doctor.Input{FS: fstest.MapFS{}, Rules: []doctor.Rule{namedRule("acme/check"), namedRule("acme/check")}}, "doctor: invalid input: Input.Rules[0] and Input.Rules[1] have one id"),
		Entry("a custom rule that panics", doctor.Input{FS: fstest.MapFS{}, Rules: []doctor.Rule{panickingIDRule{}}}, "doctor: invalid input: Input.Rules[0] panicked in ID"),
		Entry("a scoped run of nothing", doctor.Input{FS: fstest.MapFS{}, Paths: []string{}}, "doctor: invalid input: Paths is empty but not nil; leave it nil to check the whole tree"),
		Entry("ignore settings that contradict each other", doctor.Input{FS: fstest.MapFS{}, Ignore: doctor.IgnoreInput{Disable: true, InfoExclude: []byte{}}}, "doctor: invalid input: invalid ignore settings"),
		Entry("an ignore matcher that panics", doctor.Input{FS: fstest.MapFS{"a": {}}, Ignore: doctor.IgnoreInput{Matcher: panickingMatcher{}}}, "doctor: invalid input: ignore matcher panicked"),
		Entry("a negative limit", doctor.Input{FS: fstest.MapFS{}, Limits: doctor.Limits{MaxDepth: -1}}, "doctor: invalid input: a limit is negative"),
		Entry("an FS that calls its root invalid", doctor.Input{FS: invalidRootFS{}}, "doctor: invalid input: FS calls its root invalid"),
	)

	When("the caller's context ends", func() {
		It("returns the context's own error, never the cause the caller gave", func() {
			_, err := doctor.Run(cancelledWithCause(), doctor.Input{FS: fstest.MapFS{}})

			Expect(err).To(BeIdenticalTo(context.Canceled))
			Expect(errors.Is(err, doctor.ErrInvalidInput)).To(BeFalse())
		})
	})
})

// uncomparableError is an error type that == cannot compare, which a caller's context may return.
type uncomparableError []string

func (e uncomparableError) Error() string { return "ended: " + e[0] }

// uncomparableContext has ended with an uncomparable error.
type uncomparableContext struct{ context.Context }

func (uncomparableContext) Err() error { return uncomparableError{"by the caller"} }

// freshErrorContext has ended with a new error value each time it is asked, against the Context contract.
type freshErrorContext struct{ context.Context }

func (freshErrorContext) Err() error { return errors.New("ended afresh") }

var _ = Describe("doctor.Run over a context that breaks the Context contract (review round 7, R7-L2)", func() {
	DescribeTable("returns the context's own error with the report built so far, never panicking or calling it invalid input",
		func(ctx context.Context, want string) {
			report, err := doctor.Run(ctx, doctor.Input{FS: fstest.MapFS{"AGENTS.md": {}}})

			Expect(err).To(MatchError(want))
			Expect(errors.Is(err, doctor.ErrInvalidInput)).To(BeFalse())
			Expect(report.Complete).To(BeFalse())
		},
		Entry("an uncomparable error", uncomparableContext{context.Background()}, "ended: by the caller"),
		Entry("a new error each time", freshErrorContext{context.Background()}, "ended afresh"),
	)
})
