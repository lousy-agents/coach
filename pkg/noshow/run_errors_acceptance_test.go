package noshow_test

import (
	"context"
	"errors"
	"io/fs"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/noshow"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// invalidRootFS calls its own root invalid, with an error whose text names a host path.
type invalidRootFS struct{ fstest.MapFS }

func (invalidRootFS) ReadDir(string) ([]fs.DirEntry, error) {
	return nil, &fs.PathError{Op: "readdir", Path: "/home/" + canary, Err: fs.ErrInvalid}
}

var _ = Describe("noshow.Run's errors hold only fixed reasons, with no host data (consensus panel Q18b)", func() {
	DescribeTable("returns ErrInvalidInput with one fixed reason for an Input it cannot run",
		func(in noshow.Input, want string) {
			report, err := noshow.Run(context.Background(), in)

			Expect(err).To(MatchError(noshow.ErrInvalidInput))
			Expect(err.Error()).To(Equal(want))
			Expect(report).To(Equal(noshow.Report{}))
		},
		Entry("a nil FS", noshow.Input{}, "noshow: invalid input: FS is nil"),
		Entry("a nil custom rule", noshow.Input{FS: fstest.MapFS{}, Rules: []noshow.Rule{nil}}, "noshow: invalid input: Input.Rules[0] is nil"),
		Entry("a custom rule id that is not namespace/name", noshow.Input{FS: fstest.MapFS{}, Rules: []noshow.Rule{namedRule("check")}}, "noshow: invalid input: Input.Rules[0]: its id is not namespace/name"),
		Entry("a custom rule id in the noshow namespace", noshow.Input{FS: fstest.MapFS{}, Rules: []noshow.Rule{namedRule("noshow/check")}}, "noshow: invalid input: Input.Rules[0]: its id is in the noshow namespace"),
		Entry("two custom rules with one id", noshow.Input{FS: fstest.MapFS{}, Rules: []noshow.Rule{namedRule("acme/check"), namedRule("acme/check")}}, "noshow: invalid input: Input.Rules[0] and Input.Rules[1] have one id"),
		Entry("a custom rule that panics", noshow.Input{FS: fstest.MapFS{}, Rules: []noshow.Rule{panickingIDRule{}}}, "noshow: invalid input: Input.Rules[0] panicked in ID"),
		Entry("a scoped run of nothing", noshow.Input{FS: fstest.MapFS{}, Paths: []string{}}, "noshow: invalid input: Paths is empty but not nil; leave it nil to check the whole tree"),
		Entry("ignore settings that contradict each other", noshow.Input{FS: fstest.MapFS{}, Ignore: noshow.IgnoreInput{Disable: true, InfoExclude: []byte{}}}, "noshow: invalid input: invalid ignore settings"),
		Entry("an ignore matcher that panics", noshow.Input{FS: fstest.MapFS{"a": {}}, Ignore: noshow.IgnoreInput{Matcher: panickingMatcher{}}}, "noshow: invalid input: ignore matcher panicked"),
		Entry("a negative limit", noshow.Input{FS: fstest.MapFS{}, Limits: noshow.Limits{MaxDepth: -1}}, "noshow: invalid input: a limit is negative"),
		Entry("an FS that calls its root invalid", noshow.Input{FS: invalidRootFS{}}, "noshow: invalid input: FS calls its root invalid"),
	)

	When("the caller's context ends", func() {
		It("returns the context's own error, never the cause the caller gave", func() {
			_, err := noshow.Run(cancelledWithCause(), noshow.Input{FS: fstest.MapFS{}})

			Expect(err).To(BeIdenticalTo(context.Canceled))
			Expect(errors.Is(err, noshow.ErrInvalidInput)).To(BeFalse())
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

var _ = Describe("noshow.Run over a context that breaks the Context contract (review round 7, R7-L2)", func() {
	DescribeTable("returns the context's own error with the report built so far, never panicking or calling it invalid input",
		func(ctx context.Context, want string) {
			report, err := noshow.Run(ctx, noshow.Input{FS: fstest.MapFS{"AGENTS.md": {}}})

			Expect(err).To(MatchError(want))
			Expect(errors.Is(err, noshow.ErrInvalidInput)).To(BeFalse())
			Expect(report.Complete).To(BeFalse())
		},
		Entry("an uncomparable error", uncomparableContext{context.Background()}, "ended: by the caller"),
		Entry("a new error each time", freshErrorContext{context.Background()}, "ended afresh"),
	)
})
