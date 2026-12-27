package doctor_test

import (
	"go/ast"
	"go/doc"
	"go/token"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("the package's runnable Examples (AC-9.2)", func() {
	DescribeTable("each is on pkg.go.dev with the output go test compares, so it runs", func(typeOrFunc, suffix string) {
		example, _ := exampleFor(typeOrFunc, suffix)

		Expect(example).NotTo(BeNil())
		Expect(example.Output).NotTo(BeEmpty())
	},
		Entry("ExampleRun, the quick start", "Run", ""),
		Entry("ExampleRule, a caller's own check", "Rule", ""),
		Entry("ExampleReport_steering, a report turned into text for an agent", "Report", "steering"),
		Entry("ExampleRun_hook, a Claude Code hook", "Run", "hook"),
		Entry("ExampleOverlay, a Claude Code hook that checks an edit before it is made", "Overlay", ""),
	)

	It("keeps the hook under 30 lines", func() {
		hook, fset := exampleFor("Run", "hook")
		Expect(hook).NotTo(BeNil())
		Expect(hook.Play).NotTo(BeNil(), "the example is a whole program")
		lines := 0
		for _, decl := range hook.Play.Decls {
			if fn, ok := decl.(*ast.FuncDecl); ok && fn.Name.Name == "hook" {
				lines = fset.Position(fn.End()).Line - fset.Position(fn.Pos()).Line + 1
			}
		}

		Expect(lines).To(And(BeNumerically(">", 0), BeNumerically("<", 30)))
	})
})

// exampleFor is the Example pkg.go.dev shows below a type or function, with the positions of its source.
func exampleFor(typeOrFunc, suffix string) (*doc.Example, *token.FileSet) {
	pkg, fset := packageDoc()
	functions := pkg.Funcs
	var examples []*doc.Example
	for _, typ := range pkg.Types {
		functions = append(functions, typ.Funcs...)
		if typ.Name == typeOrFunc {
			examples = append(examples, typ.Examples...)
		}
	}
	for _, fn := range functions {
		if fn.Name == typeOrFunc {
			examples = append(examples, fn.Examples...)
		}
	}
	for _, example := range examples {
		if example.Suffix == suffix {
			return example, fset
		}
	}
	return nil, fset
}
