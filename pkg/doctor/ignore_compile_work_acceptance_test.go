package doctor_test

import (
	"strings"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("How much of a long .gitignore bracket compiles before its work is counted (review round 6, R6-M1)", func() {
	DescribeTable("counts a bracket's work as it reads each element, so the run can look at its context inside it",
		func(line string) {
			Expect(doctor.LongestUncountedCompile(line)).To(BeNumerically("<", 64), "counting a bracket only once it closes leaves all of it uncounted")
		},
		Entry("a bracket of two million [:", "x["+strings.Repeat("[:", 1<<21-8)+"x]"),
		Entry("a bracket of a million bytes", "["+strings.Repeat("a", 1<<20)+"]"),
		Entry("a bracket of ranges and escapes", "["+strings.Repeat(`a-z\]`, 1<<18)+"]"),
	)
})
