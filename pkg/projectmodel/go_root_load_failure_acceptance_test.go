package projectmodel_test

import (
	"testing/fstest"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/pkg/projectmodel"
)

var _ = Describe("BuildGoModel with a module root that does not parse beside one that loads (#1266)", func() {
	DescribeTable("reports its coverage incomplete and keeps project_root_invalid, since nothing under the root was analysed",
		func(broken fstest.MapFS) {
			snapshot := fstest.MapFS{
				"a/go.mod": {Data: []byte("module example.com/a\n\ngo 1.25\n")},
				"a/a.go":   {Data: []byte("package a\n")},
				"b/b.go":   {Data: []byte("package b\n")},
			}
			for path, file := range broken {
				snapshot[path] = file
			}

			model, err := projectmodel.BuildGoModel(snapshot, testMeta(), projectmodel.GoBuildOptions{})

			Expect(err).NotTo(HaveOccurred())
			Expect(model.Coverage.Complete).To(BeFalse(), "got %+v", model.Coverage)
			Expect(model.Coverage.Diagnostics).To(ContainElement(HaveField("Code", projectmodel.DiagRootInvalid)))
		},
		Entry("a go.mod", fstest.MapFS{"b/go.mod": {Data: []byte("garbage\n")}}),
		Entry("a go.work", fstest.MapFS{"b/go.mod": {Data: []byte("module example.com/b\n\ngo 1.25\n")}, "b/go.work": {Data: []byte("garbage\n")}}),
	)

	It("reports its coverage complete when the module root that does not parse lies outside every declared root", func() {
		model, err := projectmodel.BuildGoModel(fstest.MapFS{
			"a/go.mod": {Data: []byte("module example.com/a\n\ngo 1.25\n")},
			"a/a.go":   {Data: []byte("package a\n")},
			"c/go.mod": {Data: []byte("garbage\n")},
			"c/c.go":   {Data: []byte("package c\n")},
		}, testMeta(), projectmodel.GoBuildOptions{Roots: []string{"a"}})

		Expect(err).NotTo(HaveOccurred())
		Expect(model.Coverage.Complete).To(BeTrue(), "got %+v", model.Coverage)
		Expect(model.Coverage.Diagnostics).To(ContainElement(HaveField("Code", projectmodel.DiagRootInvalid)), "still listed, as on main")
	})

	It("reports its coverage complete when every module root parses (the control)", func() {
		model, err := projectmodel.BuildGoModel(fstest.MapFS{
			"a/go.mod": {Data: []byte("module example.com/a\n\ngo 1.25\n")},
			"a/a.go":   {Data: []byte("package a\n")},
			"b/go.mod": {Data: []byte("module example.com/b\n\ngo 1.25\n")},
			"b/b.go":   {Data: []byte("package b\n")},
		}, testMeta(), projectmodel.GoBuildOptions{})

		Expect(err).NotTo(HaveOccurred())
		Expect(model.Coverage.Complete).To(BeTrue(), "got %+v", model.Coverage)
	})
})
