package projectmodel

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("a TypeScript layer-bypass budget cause prints its own advice, not the Go build-cache advice (#1016)", func() {
	It("names the TypeScript search and the policy's roots, and no Go build-cache sentence", func() {
		diagnostics := tsLayerBypassDiagnostics(nil, BypassLayer{Name: "service", Prefixes: []string{"src/service"}}, false, false, true)

		Expect(diagnostics).To(HaveLen(1))
		message := diagnostics[0].Message
		Expect(message).To(ContainSubstring("the layer-bypass search did not run to completion"), "the cause is the TypeScript search's budget")
		Expect(message).To(ContainSubstring("narrow the policy's roots"))
		Expect(message).NotTo(ContainSubstring("Go build cache"), "a TypeScript scan does not compile Go packages")
		Expect(message).NotTo(ContainSubstring("go build ./..."))
	})
})
