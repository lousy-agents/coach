package projectmodel_test

import (
	"testing/fstest"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/pkg/projectmodel"
)

var _ = Describe("A Go file that a build constraint excludes from every build", func() {
	build := func(brokenSource string) projectmodel.Model {
		snapshot := fstest.MapFS{
			"go.mod":       &fstest.MapFile{Data: []byte("module example.com/ignored\n\ngo 1.25\n")},
			"pkg/a/a.go":   &fstest.MapFile{Data: []byte("package a\n\nfunc A() {}\n")},
			"tools/gen.go": &fstest.MapFile{Data: []byte(brokenSource)},
		}
		model, err := projectmodel.BuildGoModel(snapshot, testMeta(), projectmodel.GoBuildOptions{Roots: []string{"."}})
		Expect(err).NotTo(HaveOccurred())
		return model
	}

	When("it is tagged //go:build ignore and has a syntax error", func() {
		It("still names the syntax error but leaves coverage complete, because go build never reads the file", func() {
			model := build("//go:build ignore\n\npackage main\n\nfunc main( {\n")

			Expect(hasDiagnostic(model.Coverage.Diagnostics, projectmodel.DiagFileSyntaxError, "tools/gen.go")).To(BeTrue(), "%+v", model.Coverage.Diagnostics)
			Expect(model.Coverage.Complete).To(BeTrue())
		})
	})

	When("it is tagged with the legacy // +build ignore form and has a syntax error", func() {
		It("leaves coverage complete", func() {
			model := build("// +build ignore\n\npackage main\n\nfunc main( {\n")

			Expect(model.Coverage.Complete).To(BeTrue())
		})
	})

	When("its constraint is not exactly ignore and it has a syntax error", func() {
		It("keeps coverage incomplete, because the file can still be built for some target", func() {
			model := build("//go:build linux\n\npackage main\n\nfunc main( {\n")

			Expect(model.Coverage.Complete).To(BeFalse())
		})
	})

	When("the text //go:build ignore sits after the package clause", func() {
		It("keeps coverage incomplete, because a constraint only counts before the package clause", func() {
			model := build("package main\n\n//go:build ignore\n\nfunc main( {\n")

			Expect(model.Coverage.Complete).To(BeFalse())
		})
	})
})
