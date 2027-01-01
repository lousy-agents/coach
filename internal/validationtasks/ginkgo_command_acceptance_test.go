package validationtasks

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("reading the suite timeout out of one `go tool ginkgo` command line", func() {
	DescribeTable("names the timeout the ginkgo CLI itself receives",
		func(command string, minutes int) {
			got, named := ginkgoTimeoutMinutes(command)

			Expect(named).To(BeTrue())
			Expect(got).To(Equal(minutes))
		},
		Entry("as --timeout=value", "go tool ginkgo --race -p --timeout=35m ./cmd/coach/... -- -test.run=Acceptance", 35),
		Entry("as a separate argument", "go tool ginkgo --race -p --timeout 35m ./cmd/coach/...", 35),
		Entry("with one dash", "go tool ginkgo -p -timeout=30m ./cmd/coach/...", 30),
		Entry("with go test's timeout passed to the binary at the same value, which bounds the plain Test functions", "go tool ginkgo -p --timeout=25m ./cmd/coach -- -test.timeout=25m", 25),
		Entry("with go test's timeout passed to the binary at the same value, as a separate argument", "go tool ginkgo -p --timeout=25m ./cmd/coach -- -test.timeout 25m", 25),
	)

	DescribeTable("names no timeout",
		func(command string) {
			_, named := ginkgoTimeoutMinutes(command)

			Expect(named).To(BeFalse())
		},
		Entry("when the flag is absent, which leaves ginkgo's one-hour default", "go tool ginkgo --race -p ./cmd/coach/..."),
		Entry("when only go test's -timeout is passed to the binary, which the CLI's --test.timeout=0 does not bound", "go tool ginkgo --race -p ./cmd/coach/... -- -test.timeout=35m"),
		Entry("when a -ginkgo.timeout passed to the binary would replace the CLI's", "go tool ginkgo --race -p --timeout=35m ./cmd/coach/... -- -ginkgo.timeout=5m"),
		Entry("when a -test.timeout passed to the binary would bound it instead", "go tool ginkgo --race -p --timeout=35m ./cmd/coach/... -- -test.timeout 5m"),
		Entry("when a -test.timeout passed to the binary is longer than the CLI's", "go tool ginkgo --race -p --timeout=25m ./cmd/coach -- -test.timeout=45m"),
		Entry("when the binary gets -test.timeout twice, of which go test takes the last", "go tool ginkgo -p --timeout=25m ./cmd/coach -- -test.timeout=25m -test.timeout=5m"),
		Entry("when the flag is spelled twice", "go tool ginkgo --timeout=35m -p --timeout=5m ./cmd/coach/..."),
		Entry("when the value is not in minutes", "go tool ginkgo --timeout=1h ./cmd/coach/..."),
		Entry("when the flag has no value", "go tool ginkgo ./cmd/coach/... --timeout"),
		Entry("when the command is not the ginkgo tool", "go test -race -timeout 35m ./cmd/coach/..."),
		Entry("when a comment follows", "go tool ginkgo -p ./cmd/coach/... # --timeout=35m"),
		Entry("when a second command follows", "go tool ginkgo -p ./cmd/coach/...; echo --timeout=35m"),
	)

	It("reads the CLI's own --name=value flags and not the ones passed to the binary", func() {
		command := "go tool ginkgo --label-filter=ts-project-backend --focus-file=a_ --focus-file=b_ ./cmd/coach/... -- -test.run=Acceptance --focus-file=c_"

		Expect(ginkgoFlagValues(command, "focus-file")).To(Equal([]string{"a_", "b_"}))
		Expect(ginkgoFlagValues(command, "label-filter")).To(Equal([]string{"ts-project-backend"}))
	})
})
