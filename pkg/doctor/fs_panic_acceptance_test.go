package doctor_test

import (
	"context"
	"io/fs"
	"os"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// panickingFS panics with value in Open, as a caller's FS with a bug does.
type panickingFS struct{ value any }

func (p panickingFS) Open(string) (fs.File, error) { panic(p.value) }

// panickingReadDirFS lists through a ReadDir method that panics, so fs.ReadDir never falls back to Open.
type panickingReadDirFS struct{ fstest.MapFS }

func (panickingReadDirFS) ReadDir(string) ([]fs.DirEntry, error) {
	panic("index out of range [3] with length 3")
}

// setGODEBUG sets GODEBUG for the rest of the spec; the runtime rereads it when it changes.
func setGODEBUG(value string) {
	previous, had := os.LookupEnv("GODEBUG")
	Expect(os.Setenv("GODEBUG", value)).To(Succeed())
	DeferCleanup(restoreVariable, "GODEBUG", previous, had)
}

// expectPanicRefused checks that Run refuses the FS with the constant reason "FS panicked" and no report: the panic
// value is the caller's own data and may name a host path, so it never reaches the error (consensus panel Q18b).
func expectPanicRefused(in doctor.Input) {
	report, err := doctor.Run(context.Background(), in)

	Expect(err).To(MatchError(doctor.ErrInvalidInput))
	Expect(err.Error()).To(Equal("doctor: invalid input: FS panicked"))
	Expect(report).To(Equal(doctor.Report{}))
}

var _ = Describe("doctor.Run over an FS that panics while listing its root", Serial, func() {
	DescribeTable("returns an invalid-input error with a constant reason, and no report, never an all-clear (AC-1.4, DR-8)",
		expectPanicRefused,
		Entry("an ordinary panic in Open", doctor.Input{FS: panickingFS{value: "index out of range [3] with length 3"}}),
		Entry("a panic in ReadDir", doctor.Input{FS: panickingReadDirFS{fstest.MapFS{}}}),
		Entry("panic(nil)", doctor.Input{FS: panickingFS{value: nil}}),
	)

	When("the process sets GODEBUG=panicnil=1, so recover() returns nil for panic(nil)", func() {
		It("still refuses the FS instead of reading an empty root (DR-1, DR-8)", func() {
			setGODEBUG("panicnil=1")

			expectPanicRefused(doctor.Input{FS: panickingFS{value: nil}})
		})
	})
})
