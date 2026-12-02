package projectmodel_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"maps"
	"slices"
	"strconv"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/pkg/domain"
)

// declaredDiagnosticCodes lists every string constant named Diag* that the non-test sources of the given package
// directories declare with a literal value: the codes a project coverage can carry.
func declaredDiagnosticCodes(directories ...string) map[string]string {
	GinkgoHelper()
	codes := map[string]string{}
	for _, directory := range directories {
		for _, file := range parsedSources(directory) {
			maps.Copy(codes, constantCodes(file))
		}
	}
	return codes
}

func parsedSources(directory string) []*ast.File {
	GinkgoHelper()
	packages, err := parser.ParseDir(token.NewFileSet(), directory, func(info fs.FileInfo) bool { return !strings.HasSuffix(info.Name(), "_test.go") }, 0)
	Expect(err).NotTo(HaveOccurred())
	var files []*ast.File
	for _, pkg := range packages {
		files = slices.AppendSeq(files, maps.Values(pkg.Files))
	}
	return files
}

func constantCodes(file *ast.File) map[string]string {
	codes := map[string]string{}
	for _, declaration := range file.Decls {
		maps.Copy(codes, declarationCodes(declaration))
	}
	return codes
}

func declarationCodes(declaration ast.Decl) map[string]string {
	codes := map[string]string{}
	general, ok := declaration.(*ast.GenDecl)
	if !ok || general.Tok != token.CONST {
		return codes
	}
	for _, spec := range general.Specs {
		maps.Copy(codes, specCodes(spec.(*ast.ValueSpec)))
	}
	return codes
}

func specCodes(spec *ast.ValueSpec) map[string]string {
	codes := map[string]string{}
	for i, name := range spec.Names {
		literal, isLiteral := spec.Values[min(i, len(spec.Values)-1)].(*ast.BasicLit)
		if strings.HasPrefix(name.Name, "Diag") && isLiteral && literal.Kind == token.STRING {
			codes[name.Name], _ = strconv.Unquote(literal.Value)
		}
	}
	return codes
}

var _ = Describe("every project diagnostic code carries a message (#894)", func() {
	It("finds the codes the two packages declare", func() {
		codes := declaredDiagnosticCodes(".", "../domain")

		Expect(codes).To(HaveKeyWithValue("DiagLayerBypassAmbiguousLayer", "project_layer_bypass_ambiguous_layer"))
		Expect(codes).To(HaveKeyWithValue("DiagLayerBypassBudgetExceeded", "project_layer_bypass_budget_exceeded"))
		Expect(len(codes)).To(BeNumerically(">=", 25))
	})

	It("gives every declared code a non-empty message when a coverage is canonicalised without one", func() {
		for name, code := range declaredDiagnosticCodes(".", "../domain") {
			coverage := domain.CanonicalCoverage(domain.Coverage{Diagnostics: []domain.Diagnostic{{Code: code}}})

			Expect(coverage.Diagnostics).To(HaveLen(1))
			Expect(coverage.Diagnostics[0].Message).NotTo(BeEmpty(), "%s (%s) has no message", name, code)
		}
	})

	It("keeps a message a diagnostic already carries", func() {
		coverage := domain.CanonicalCoverage(domain.Coverage{Diagnostics: []domain.Diagnostic{{Code: domain.DiagLayerBypassAmbiguousLayer, Message: "its own words"}}})

		Expect(coverage.Diagnostics[0].Message).To(Equal("its own words"))
	})

	DescribeTable("does not call analysing several tsconfigs a limit, because references are followed (#628)",
		func(code string) {
			coverage := domain.CanonicalCoverage(domain.Coverage{Diagnostics: []domain.Diagnostic{{Code: code}}})

			message := coverage.Diagnostics[0].Message
			Expect(message).NotTo(ContainSubstring("documented limit"))
			Expect(message).NotTo(ContainSubstring("#628"))
			Expect(message).To(ContainSubstring("reference"))
		},
		Entry("a root with unlisted sources", domain.DiagRootSourcesUnlisted),
		Entry("a layer with unlisted sources", domain.DiagLayerSourcesUnlisted),
	)
})
