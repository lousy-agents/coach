package findingmatch_test

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/eval/internal/evalgrade/findingmatch"
)

const plantedFile = "one\ntwo\nfunc A {\n  a\n  b\n}\nthree\nfunc B {\n  c\n}\n"

var _ = Describe("carrying a site over to the tree that was reviewed", func() {
	functionA := findingmatch.Span{Start: 3, End: 6}

	DescribeTable("finds the function again after the author's edits (R19)",
		func(reviewed string, want findingmatch.Span) {
			located := findingmatch.AfterEdits(map[string][]byte{"a.go": []byte(plantedFile)}, map[string][]byte{"a.go": []byte(reviewed)})

			span, found := located("a.go", functionA)

			Expect(found).To(BeTrue())
			Expect(span).To(Equal(want))
		},
		Entry("nothing changed", plantedFile, findingmatch.Span{Start: 3, End: 6}),
		Entry("lines were added above it", "zero\n"+plantedFile, findingmatch.Span{Start: 4, End: 7}),
		Entry("lines were removed above it", "func A {\n  a\n  b\n}\nthree\n", findingmatch.Span{Start: 1, End: 4}),
		Entry("lines were added inside it", "one\ntwo\nfunc A {\n  a\n  new\n  b\n}\nthree\n", findingmatch.Span{Start: 3, End: 7}),
		Entry("its body was replaced", "one\ntwo\nfunc A {\n  x\n}\nthree\n", findingmatch.Span{Start: 3, End: 5}),
		Entry("its first line was changed", "one\ntwo\nfunc A(x) {\n  a\n  b\n}\nthree\n", findingmatch.Span{Start: 3, End: 6}),
		Entry("lines were added right above its changed first line", "one\ntwo\nnew\nfunc A {\n  a\n  b\n}\nthree\n", findingmatch.Span{Start: 4, End: 7}),
		Entry("lines were added below it", "one\ntwo\nfunc A {\n  a\n  b\n}\nnew\nthree\n", findingmatch.Span{Start: 3, End: 6}),
	)

	DescribeTable("reports it gone (R19)",
		func(reviewed map[string][]byte) {
			_, found := findingmatch.AfterEdits(map[string][]byte{"a.go": []byte(plantedFile)}, reviewed)("a.go", functionA)

			Expect(found).To(BeFalse())
		},
		Entry("when the function was deleted", map[string][]byte{"a.go": []byte("one\ntwo\nthree\nfunc B {\n  c\n}\n")}),
		Entry("when the file was deleted", map[string][]byte{}),
	)
})
